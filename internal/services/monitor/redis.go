// Package monitor 提供运行信息、Redis 缓存、MySQL 慢查询与系统日志运维接口。
package monitor

import (
	"context"
	"sort"
	"strings"

	goredis "github.com/redis/go-redis/v9"

	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/shared"
)

// RedisKeys 扫描缓存键。
func (s *Service) RedisKeys(ctx context.Context, identity *support.Identity, pattern string, limit int) (*RedisKeyList, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return nil, shared.BadRequest("请输入 pattern")
	}
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	client := s.app.Redis()
	if client == nil {
		return nil, shared.BadRequest("Redis 未启用")
	}
	logical := strings.TrimPrefix(pattern, redisCachePrefix)
	fullPattern := redisCachePrefix + logical
	keys, _, err := scanKeys(ctx, client, fullPattern, limit)
	if err != nil {
		return nil, shared.Internal(err)
	}
	sort.Strings(keys)
	items := make([]RedisKeyItem, 0, len(keys))
	for _, fullKey := range keys {
		typ, terr := client.Type(ctx, fullKey).Result()
		if terr != nil {
			continue
		}
		ttl, terr := client.TTL(ctx, fullKey).Result()
		if terr != nil {
			continue
		}
		ttlSec := int64(ttl.Seconds())
		if ttl < 0 {
			ttlSec = -1
		}
		items = append(items, RedisKeyItem{Key: strings.TrimPrefix(fullKey, redisCachePrefix), Type: typ, TTLSeconds: ttlSec})
	}
	return &RedisKeyList{Items: items}, nil
}

// RedisOverview 返回缓存总览与业务前缀分布。
func (s *Service) RedisOverview(ctx context.Context, identity *support.Identity) (*RedisOverview, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	client := s.app.Redis()
	if client == nil {
		return nil, shared.BadRequest("Redis 未启用")
	}
	total, err := countKeys(ctx, client, redisCachePrefix+"*", 100000)
	if err != nil {
		return nil, shared.Internal(err)
	}
	patterns := []string{
		"sysconfig:*", "attachment:url:*", "upload:rate:*", "upload:bytes:*", "upload:merged:*",
		"admin:online:*", "login:fail_count:*", "login:locked:*",
		"attachment:rate:*", "attachment:chunk:*", "admin:login:fail:*", "admin:login:lock:*", "admin:single:*", "notify:idem:*",
	}
	presets := make([]RedisPreset, 0, len(patterns))
	for _, p := range patterns {
		keys, capped, serr := scanKeys(ctx, client, redisCachePrefix+p, 500)
		cnt := int64(len(keys))
		if serr != nil {
			cnt = 0
		}
		if capped {
			cnt = 500
		}
		presets = append(presets, RedisPreset{Pattern: p, Count: cnt, Capped: capped})
	}
	return &RedisOverview{TotalKeys: total, Presets: presets}, nil
}

// DeleteRedisKey 删除缓存键(逻辑键,自动带框架缓存前缀)。
func (s *Service) DeleteRedisKey(ctx context.Context, identity *support.Identity, key string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return shared.BadRequest("缺少缓存键")
	}
	key = strings.TrimPrefix(key, redisCachePrefix)
	if s.app.Cache() == nil {
		return shared.BadRequest("缓存未启用")
	}
	if err := s.app.Cache().Delete(ctx, key); err != nil {
		return shared.Internal(err)
	}
	return nil
}

func scanKeys(ctx context.Context, client *goredis.Client, match string, limit int) ([]string, bool, error) {
	keys := make([]string, 0)
	var cursor uint64
	capped := false
	for {
		batch, next, err := client.Scan(ctx, cursor, match, 200).Result()
		if err != nil {
			return nil, false, err
		}
		for _, k := range batch {
			if len(keys) >= limit {
				capped = true
				return keys, capped, nil
			}
			keys = append(keys, k)
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return keys, capped, nil
}

func countKeys(ctx context.Context, client *goredis.Client, match string, limit int64) (int64, error) {
	var count int64
	var cursor uint64
	for {
		batch, next, err := client.Scan(ctx, cursor, match, 500).Result()
		if err != nil {
			return 0, err
		}
		count += int64(len(batch))
		if count >= limit {
			return limit, nil
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return count, nil
}
