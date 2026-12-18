// Package cron 实现管理后台动态定时任务:表达式校验、到期调度、HTTP/内置动作执行与执行日志。
package cron

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	axonhttp "github.com/yekern/axon/http"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
)

func (s *Service) normalizeTask(ctx context.Context, in TaskInput, _ *models.AdminCronTask) (models.AdminCronTask, *axonhttp.Error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > 64 {
		return models.AdminCronTask{}, shared.BadRequest("任务名称必填且不超过 64 个字符")
	}
	expr, aerr := normalizeExpression(in.Expression)
	if aerr != nil {
		return models.AdminCronTask{}, aerr
	}
	executor := strings.ToLower(strings.TrimSpace(in.Executor))
	if executor == "" {
		executor = "http"
	}
	if executor != "http" && executor != "internal" {
		return models.AdminCronTask{}, shared.BadRequest("执行方式只能是 http 或 internal")
	}
	method := strings.ToUpper(strings.TrimSpace(in.Method))
	if method == "" {
		method = http.MethodGet
	}
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch:
	default:
		return models.AdminCronTask{}, shared.BadRequest("请求方法无效")
	}
	action := strings.TrimSpace(in.Action)
	targetURL := strings.TrimSpace(in.TargetUrl)
	headers := strings.TrimSpace(in.Headers)
	body := in.Body
	if executor == "http" {
		if targetURL == "" || utf8.RuneCountInString(targetURL) > 500 {
			return models.AdminCronTask{}, shared.BadRequest("请求地址必填且不超过 500 个字符")
		}
		u, err := url.ParseRequestURI(targetURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return models.AdminCronTask{}, shared.BadRequest("请求地址必须是合法的 http/https URL")
		}
		if headers != "" {
			var hdr map[string]any
			if err := json.Unmarshal([]byte(headers), &hdr); err != nil || hdr == nil {
				return models.AdminCronTask{}, shared.BadRequest("请求头必须是 JSON 对象")
			}
		}
		action = ""
	} else {
		if action == "" {
			return models.AdminCronTask{}, shared.BadRequest("请选择内置动作")
		}
		if _, ok := s.actions[action]; !ok {
			return models.AdminCronTask{}, shared.BadRequest("内置动作不存在")
		}
		targetURL = ""
		method = http.MethodGet
		headers = ""
		body = ""
	}
	timeout := in.Timeout
	if timeout == 0 {
		timeout = 30
	}
	if timeout < 1 || timeout > 600 {
		return models.AdminCronTask{}, shared.BadRequest("超时时间范围为 1-600 秒")
	}
	status := strings.ToUpper(strings.TrimSpace(in.Status))
	if status == "" {
		status = models.AdminStatusEnabled
	}
	if status != models.AdminStatusEnabled && status != models.AdminStatusDisabled {
		return models.AdminCronTask{}, shared.BadRequest("状态取值无效")
	}
	remark := strings.TrimSpace(in.Remark)
	if utf8.RuneCountInString(remark) > 255 {
		return models.AdminCronTask{}, shared.BadRequest("备注不能超过 255 个字符")
	}
	nextAt := int64(0)
	if status == models.AdminStatusEnabled {
		next, err := s.nextRun(expr, time.Now())
		if err != nil {
			return models.AdminCronTask{}, shared.BadRequest("cron 表达式无效: " + err.Error())
		}
		nextAt = next.Unix()
	}
	return models.AdminCronTask{
		Name:       name,
		Expression: expr,
		Executor:   executor,
		Action:     action,
		TargetUrl:  targetURL,
		Method:     method,
		Headers:    headers,
		Body:       body,
		Timeout:    timeout,
		Status:     status,
		Remark:     remark,
		NextRunAt:  nextAt,
	}, nil
}

func normalizeExpression(raw string) (string, *axonhttp.Error) {
	expr := strings.TrimSpace(raw)
	if expr == "" {
		return "", shared.BadRequest("请填写 cron 表达式")
	}
	if !strings.HasPrefix(expr, "@") {
		fields := strings.Fields(expr)
		if len(fields) == 5 {
			expr = "0 " + expr
		} else if len(fields) != 6 {
			return "", shared.BadRequest("cron 表达式需为 5 段或 6 段(秒)")
		}
	}
	if _, err := cronParser.Parse(expr); err != nil {
		return "", shared.BadRequest("cron 表达式无效: " + err.Error())
	}
	return expr, nil
}

func (s *Service) nextRun(expression string, from time.Time) (time.Time, error) {
	loc := time.Local
	if s.app != nil {
		if l := s.app.Location(); l != nil {
			loc = l
		}
	}
	sched, err := cronParser.Parse(expression)
	if err != nil {
		return time.Time{}, err
	}
	next := sched.Next(from.In(loc))
	if next.IsZero() {
		return time.Time{}, errors.New("无法计算下次执行时间")
	}
	return next, nil
}

func (s *Service) ensureNameUnique(ctx context.Context, name string, excludeID uint64) *axonhttp.Error {
	q := s.tasks.DB().WithContext(ctx).Model(&models.AdminCronTask{}).Where("name = ?", name)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return shared.Internal(err)
	}
	if count > 0 {
		return shared.BadRequest("任务名称已存在")
	}
	return nil
}
