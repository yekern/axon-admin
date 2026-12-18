// Package monitor 提供运行信息、Redis 缓存、MySQL 慢查询与系统日志运维接口。
package monitor

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/shared"
)

// SlowQueries 返回 MySQL 当前进程列表中的非 Sleep 查询(按耗时倒序)。
func (s *Service) SlowQueries(ctx context.Context, identity *support.Identity, limit int) ([]SlowQuery, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	rows, err := s.app.DB().WithContext(ctx).Raw("SHOW FULL PROCESSLIST").Rows()
	if err != nil {
		return nil, shared.Internal(err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, shared.Internal(err)
	}
	out := make([]SlowQuery, 0)
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			continue
		}
		q := SlowQuery{}
		for i, col := range cols {
			v := vals[i]
			switch strings.ToLower(col) {
			case "id":
				q.ID = toInt64(v)
			case "user":
				q.User = toString(v)
			case "host":
				q.Host = toString(v)
			case "db":
				q.DB = toString(v)
			case "command":
				q.Command = toString(v)
			case "time":
				q.Time = toFloat(v)
			case "state":
				q.State = toString(v)
			case "info":
				q.Info = toString(v)
			}
		}
		if strings.EqualFold(q.Command, "Sleep") {
			continue
		}
		out = append(out, q)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time > out[j].Time })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func toString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case []byte:
		return string(t)
	case string:
		return t
	default:
		return fmt.Sprint(t)
	}
}

func toInt64(v any) int64 {
	switch t := v.(type) {
	case int64:
		return t
	case int32:
		return int64(t)
	case int:
		return int64(t)
	case uint64:
		return int64(t)
	case []byte:
		n, _ := strconv.ParseInt(string(t), 10, 64)
		return n
	case string:
		n, _ := strconv.ParseInt(t, 10, 64)
		return n
	default:
		n, _ := strconv.ParseInt(fmt.Sprint(t), 10, 64)
		return n
	}
}

func toFloat(v any) float64 {
	switch t := v.(type) {
	case float64:
		return t
	case int64:
		return float64(t)
	case []byte:
		f, _ := strconv.ParseFloat(string(t), 64)
		return f
	case string:
		f, _ := strconv.ParseFloat(t, 64)
		return f
	default:
		f, _ := strconv.ParseFloat(fmt.Sprint(t), 64)
		return f
	}
}
