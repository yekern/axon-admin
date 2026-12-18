// Package monitor 提供运行信息、Redis 缓存、MySQL 慢查询与系统日志运维接口。
package monitor

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/shared"
)

// LogFiles 返回日志目录文件列表。
func (s *Service) LogFiles(ctx context.Context, identity *support.Identity) ([]LogFile, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	dir := s.logDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []LogFile{}, nil
		}
		return nil, shared.Internal(err)
	}
	files := make([]LogFile, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, ierr := e.Info()
		if ierr != nil {
			continue
		}
		name := e.Name()
		if !strings.Contains(name, ".log") && !strings.HasSuffix(name, ".gz") {
			continue
		}
		files = append(files, LogFile{Name: name, Size: info.Size(), ModTime: info.ModTime().Unix(), Compressed: strings.HasSuffix(strings.ToLower(name), ".gz")})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].ModTime > files[j].ModTime })
	return files, nil
}

func (s *Service) logDir() string {
	path := "./storage/logs"
	if s.app != nil && s.app.Config() != nil && strings.TrimSpace(s.app.Config().Log.File.Path) != "" {
		path = s.app.Config().Log.File.Path
	}
	return filepath.Dir(path)
}

func safeLogPath(dir, name string) (string, bool) {
	if name == "" || name != filepath.Base(name) || strings.ContainsAny(name, `/\`) {
		return "", false
	}
	return filepath.Join(dir, name), true
}

// LogTail 读取日志文件尾部。
func (s *Service) LogTail(ctx context.Context, identity *support.Identity, name string, lines int) (*LogTail, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	full, ok := safeLogPath(s.logDir(), strings.TrimSpace(name))
	if !ok {
		return nil, shared.BadRequest("日志文件名非法")
	}
	if strings.HasSuffix(strings.ToLower(full), ".gz") {
		return nil, shared.BadRequest("压缩日志仅支持下载")
	}
	if lines <= 0 {
		lines = 200
	}
	if lines > 2000 {
		lines = 2000
	}
	f, err := os.Open(full)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, shared.Internal(err)
	}
	const maxRead = 2 * 1024 * 1024
	size := st.Size()
	readSize := size
	truncated := false
	if readSize > maxRead {
		readSize = maxRead
		truncated = true
	}
	buf := make([]byte, readSize)
	if readSize > 0 {
		if _, err := f.ReadAt(buf, size-readSize); err != nil && !errors.Is(err, io.EOF) {
			return nil, shared.Internal(err)
		}
	}
	allLines := strings.Split(strings.TrimRight(string(buf), "\n"), "\n")
	if len(allLines) > lines {
		allLines = allLines[len(allLines)-lines:]
		truncated = true
	}
	content := strings.Join(allLines, "\n")
	return &LogTail{Name: filepath.Base(full), Lines: len(allLines), Truncated: truncated, Content: content}, nil
}

// DownloadLog 读取日志文件内容(供下载)。
func (s *Service) DownloadLog(ctx context.Context, identity *support.Identity, name string) ([]byte, string, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, "", aerr
	}
	full, ok := safeLogPath(s.logDir(), strings.TrimSpace(name))
	if !ok {
		return nil, "", shared.BadRequest("日志文件名非法")
	}
	data, err := os.ReadFile(full)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, "", axonhttp.ErrNotFound
		}
		return nil, "", shared.Internal(err)
	}
	return data, filepath.Base(full), nil
}
