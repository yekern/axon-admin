package attachment

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/shared"
)

type chunkSession struct {
	Total int    `json:"total"`
	Owner uint64 `json:"owner"`
}

func chunkCacheKey(uploadID string) string { return "attachment:chunk:" + uploadID }
func chunkDir(uploadID string) string      { return filepath.Join("storage", "tmp", "chunks", uploadID) }

func (s *Service) getChunkSession(ctx context.Context, uploadID string) (*chunkSession, error) {
	c := s.app.Cache()
	if c == nil {
		return nil, errors.New("attachment: cache unavailable")
	}
	v, ok := c.Get(ctx, chunkCacheKey(uploadID))
	if !ok {
		return nil, errNoChunk
	}
	var raw string
	switch t := v.(type) {
	case string:
		raw = t
	case []byte:
		raw = string(t)
	default:
		b, _ := json.Marshal(t)
		raw = string(b)
	}
	var sess chunkSession
	if err := json.Unmarshal([]byte(raw), &sess); err != nil {
		return nil, errNoChunk
	}
	if sess.Total < 1 {
		return nil, errNoChunk
	}
	return &sess, nil
}

func (s *Service) saveChunkSession(ctx context.Context, uploadID string, total int, owner uint64) error {
	c := s.app.Cache()
	if c == nil {
		return errors.New("attachment: cache unavailable")
	}
	b, _ := json.Marshal(chunkSession{Total: total, Owner: owner})
	return c.Set(ctx, chunkCacheKey(uploadID), string(b), chunkSessionTTL)
}

func (s *Service) clearChunk(ctx context.Context, uploadID string) {
	if c := s.app.Cache(); c != nil {
		_ = c.Delete(ctx, chunkCacheKey(uploadID))
	}
	_ = os.RemoveAll(chunkDir(uploadID))
}

// UploadChunk 接收单个分片,写入本地临时目录并维护分片会话。
func (s *Service) UploadChunk(ctx context.Context, identity *support.Identity, uploadID string, index, total int, size int64, r io.Reader) (*ChunkResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	if !uploadIDRe.MatchString(uploadID) || total < 1 || index < 0 || index >= total {
		return nil, ErrChunkParams
	}
	p, aerr := s.currentPolicy(ctx)
	if aerr != nil {
		return nil, aerr
	}
	if total > p.maxChunks || size < 0 || size > p.chunkSize {
		return nil, ErrChunkParams
	}
	if aerr := s.checkRateLimit(ctx, identity, p); aerr != nil {
		return nil, aerr
	}
	sess, err := s.getChunkSession(ctx, uploadID)
	if err != nil && !errors.Is(err, errNoChunk) {
		return nil, shared.Internal(err)
	}
	uid := currentUID(identity)
	if sess != nil {
		if sess.Owner != 0 && sess.Owner != uid {
			return nil, ErrChunkParams
		}
		if sess.Total != total {
			return nil, ErrChunkParams
		}
	}
	dir := chunkDir(uploadID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, shared.Internal(err)
	}
	partPath := filepath.Join(dir, strconv.Itoa(index))
	f, err := os.OpenFile(partPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, shared.Internal(err)
	}
	written, copyErr := io.Copy(f, r)
	closeErr := f.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(partPath)
		return nil, shared.Internal(errors.Join(copyErr, closeErr))
	}
	if written != size {
		_ = os.Remove(partPath)
		return nil, ErrChunkMismatch
	}
	if err := s.saveChunkSession(ctx, uploadID, total, uid); err != nil {
		return nil, shared.Internal(err)
	}
	return &ChunkResult{Received: index + 1, Total: total}, nil
}

// MergeChunks 校验并合并全部分片为正式附件。
func (s *Service) MergeChunks(ctx context.Context, identity *support.Identity, uploadID string, total int, filename, module string) (*Item, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	if !uploadIDRe.MatchString(uploadID) || total < 1 {
		return nil, ErrChunkParams
	}
	module = strings.TrimSpace(module)
	if aerr := validateModule(module); aerr != nil {
		return nil, aerr
	}
	p, aerr := s.currentPolicy(ctx)
	if aerr != nil {
		return nil, aerr
	}
	if total > p.maxChunks {
		return nil, ErrChunkParams
	}
	sess, err := s.getChunkSession(ctx, uploadID)
	if err != nil {
		if errors.Is(err, errNoChunk) {
			return nil, ErrChunkNotFound
		}
		return nil, shared.Internal(err)
	}
	if sess.Owner != 0 && sess.Owner != currentUID(identity) {
		return nil, ErrChunkParams
	}
	if sess.Total != total {
		return nil, ErrChunkMismatch
	}
	dir := chunkDir(uploadID)
	totalSize := int64(0)
	for i := 0; i < total; i++ {
		info, serr := os.Stat(filepath.Join(dir, strconv.Itoa(i)))
		if serr != nil || info.IsDir() {
			return nil, ErrChunkMismatch
		}
		totalSize += info.Size()
	}
	if totalSize > p.maxSize {
		return nil, ErrSizeTooLarge
	}
	cleanName, ext, aerr := validatePolicyMeta(p, filename, totalSize)
	if aerr != nil {
		return nil, aerr
	}
	tmp, err := createUploadTemp()
	if err != nil {
		return nil, shared.Internal(err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	shaH := sha256.New()
	md5H := md5.New()
	writer := io.MultiWriter(tmp, shaH, md5H)
	for i := 0; i < total; i++ {
		part, oerr := os.Open(filepath.Join(dir, strconv.Itoa(i)))
		if oerr != nil {
			_ = tmp.Close()
			return nil, shared.Internal(oerr)
		}
		_, cerr := io.Copy(writer, part)
		_ = part.Close()
		if cerr != nil {
			_ = tmp.Close()
			return nil, shared.Internal(cerr)
		}
	}
	info, serr := tmp.Stat()
	closeErr := tmp.Close()
	if serr != nil || closeErr != nil {
		return nil, shared.Internal(errors.Join(serr, closeErr))
	}
	if info.Size() != totalSize {
		return nil, ErrChunkMismatch
	}
	head, err := readHead(tmpPath)
	if err != nil {
		return nil, shared.Internal(err)
	}
	if aerr := validateContent(ext, head); aerr != nil {
		return nil, aerr
	}
	hash := hex.EncodeToString(shaH.Sum(nil))
	if existing, err := s.findExisting(ctx, hash, module, currentUID(identity)); err != nil {
		return nil, shared.Internal(err)
	} else if existing != nil {
		s.clearChunk(ctx, uploadID)
		it := s.itemFromModel(ctx, existing, time.Now())
		return &it, nil
	}
	if aerr := s.checkDailyQuota(ctx, identity, totalSize, p); aerr != nil {
		return nil, aerr
	}
	item, aerr := s.saveAttachment(ctx, identity, tmpPath, cleanName, module, totalSize, ext, hash, hex.EncodeToString(md5H.Sum(nil)), p)
	if aerr != nil {
		return nil, aerr
	}
	s.clearChunk(ctx, uploadID)
	return item, nil
}

// AbortChunk 中止分片会话(幂等)。
func (s *Service) AbortChunk(ctx context.Context, identity *support.Identity, uploadID string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	if !uploadIDRe.MatchString(uploadID) {
		return ErrChunkParams
	}
	if sess, err := s.getChunkSession(ctx, uploadID); err == nil && sess.Owner != 0 && sess.Owner != currentUID(identity) {
		return nil
	}
	s.clearChunk(ctx, uploadID)
	return nil
}
