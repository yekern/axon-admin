// Package cleanup provides shared temporary-directory cleanup helpers.
package cleanup

import (
	"os"
	"path/filepath"
	"time"
)

// TempDir removes files and directories under dir older than olderThan.
func TempDir(dir string, olderThan time.Duration) error {
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !info.IsDir() {
		return nil
	}
	cutoff := time.Now().Add(-olderThan)
	return filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if path == dir {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		if fi.ModTime().Before(cutoff) {
			if d.IsDir() {
				_ = os.RemoveAll(path)
				return filepath.SkipDir
			}
			_ = os.Remove(path)
		}
		return nil
	})
}
