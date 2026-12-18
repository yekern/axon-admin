// Package cron 实现管理后台动态定时任务:表达式校验、到期调度、HTTP/内置动作执行与执行日志。
package cron

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/logger"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
)

// Run 手动执行一次任务(同步执行并写日志,始终返回执行结果)。
func (s *Service) Run(ctx context.Context, identity *support.Identity, rawID string) (*RunResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	id, aerr := parseID(rawID)
	if aerr != nil {
		return nil, aerr
	}
	var task models.AdminCronTask
	if err := s.tasks.FirstByID(ctx, id, &task); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	logRow := s.executeTask(context.Background(), &task, "manual")
	return &RunResult{
		Status: logRow.Status,
		Error:  logRow.Error,
		CostMs: logRow.CostMs,
		LogId:  strconv.FormatUint(logRow.ID, 10),
	}, nil
}

// RunDue 由框架调度器每秒调用:认领并执行到期任务。
func (s *Service) RunDue(ctx context.Context) error {
	if s == nil || s.app == nil || s.app.DB() == nil {
		return nil
	}
	now := time.Now()
	var due []models.AdminCronTask
	if err := s.tasks.DB().WithContext(ctx).Model(&models.AdminCronTask{}).
		Where("status = ? AND next_run_at > 0 AND next_run_at <= ?", models.AdminStatusEnabled, now.Unix()).
		Order("next_run_at ASC").Limit(20).Find(&due).Error; err != nil {
		logger.WithContext(ctx).Warn("cron dispatcher: load due tasks failed: " + err.Error())
		return nil
	}
	for i := range due {
		task := due[i]
		next, err := s.nextRun(task.Expression, now)
		if err != nil {
			next = now.Add(time.Minute)
		}
		res := s.tasks.DB().WithContext(ctx).Model(&models.AdminCronTask{}).
			Where("id = ? AND status = ? AND next_run_at = ?", task.ID, models.AdminStatusEnabled, task.NextRunAt).
			Update("next_run_at", next.Unix())
		if res.Error != nil || res.RowsAffected != 1 {
			continue
		}
		task.NextRunAt = next.Unix()
		go s.executeTask(context.Background(), &task, "schedule")
	}
	return nil
}

func (s *Service) executeTask(parent context.Context, task *models.AdminCronTask, trigger string) *models.AdminCronLog {
	start := time.Now()
	timeout := task.Timeout
	if timeout <= 0 {
		timeout = 30
	}
	ctx, cancel := context.WithTimeout(parent, time.Duration(timeout)*time.Second)
	defer cancel()
	traceID := newTraceID()
	status := "success"
	errMsg := ""
	httpCode := 0

	switch task.Executor {
	case "internal":
		action, ok := s.actions[task.Action]
		if !ok {
			status = "fail"
			errMsg = "内置动作不存在: " + task.Action
		} else if err := action.Run(ctx, s.app); err != nil {
			status = "fail"
			errMsg = err.Error()
		}
	default:
		code, err := s.runHTTP(ctx, task)
		httpCode = code
		if err != nil {
			status = "fail"
			errMsg = err.Error()
		}
	}
	finished := time.Now()
	if utf8.RuneCountInString(errMsg) > 500 {
		errMsg = string([]rune(errMsg)[:500])
	}
	row := models.AdminCronLog{
		TaskId:      task.ID,
		TaskName:    task.Name,
		TraceId:     traceID,
		TriggerType: trigger,
		Status:      status,
		HttpCode:    httpCode,
		Error:       errMsg,
		CostMs:      finished.Sub(start).Milliseconds(),
		StartedAt:   start.Unix(),
		FinishedAt:  finished.Unix(),
	}
	writeCtx, wcancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer wcancel()
	if s.logs != nil && s.logs.DB() != nil {
		if err := s.logs.DB().WithContext(writeCtx).Create(&row).Error; err != nil {
			logger.WithContext(writeCtx).Warn("cron: write log failed: " + err.Error())
		}
		if err := s.tasks.DB().WithContext(writeCtx).Model(&models.AdminCronTask{}).Where("id = ?", task.ID).
			Updates(map[string]any{
				"last_run_at": finished.Unix(),
				"last_result": status,
				"last_error":  errMsg,
			}).Error; err != nil {
			logger.WithContext(writeCtx).Warn("cron: update task last result failed: " + err.Error())
		}
	}
	return &row
}

func (s *Service) runHTTP(ctx context.Context, task *models.AdminCronTask) (int, error) {
	method := strings.ToUpper(strings.TrimSpace(task.Method))
	if method == "" {
		method = http.MethodGet
	}
	var body io.Reader
	if strings.TrimSpace(task.Body) != "" {
		body = strings.NewReader(task.Body)
	}
	req, err := http.NewRequestWithContext(ctx, method, task.TargetUrl, body)
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(task.Headers) != "" {
		var hdr map[string]string
		if err := json.Unmarshal([]byte(task.Headers), &hdr); err != nil {
			return 0, fmt.Errorf("请求头不是合法 JSON 对象: %w", err)
		}
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
	}
	if s == nil || s.app == nil || s.app.HTTPClient() == nil {
		return 0, errors.New("outbound http client unavailable")
	}
	client := s.app.HTTPClient().HTTPClient()
	if client == nil {
		return 0, errors.New("outbound http client unavailable")
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64*1024))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("HTTP 状态码 %d", resp.StatusCode)
	}
	return resp.StatusCode, nil
}

func newTraceID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(buf)
}
