package folder

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// SelfWrites tracks recent writes initiated by Violet so the external file
// watcher does not trigger redundant reloads on our own autosaves.
type SelfWrites struct {
	mu      sync.Mutex
	entries map[string]selfWrite
}

type selfWrite struct {
	sum [32]byte
	at  time.Time
}

// Record marks path as having just been written with content.
func (s *SelfWrites) Record(path string, content []byte) {
	if s == nil {
		return
	}
	clean := filepath.Clean(path)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.entries == nil {
		s.entries = map[string]selfWrite{}
	}
	s.entries[clean] = selfWrite{
		sum: sha256.Sum256(content),
		at:  time.Now(),
	}
}

// MatchesDisk reports whether the current bytes on disk match our recent write.
func (s *SelfWrites) MatchesDisk(path string, data []byte) bool {
	if s == nil {
		return false
	}
	clean := filepath.Clean(path)
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.entries[clean]
	if !ok {
		return false
	}
	if time.Since(rec.at) > 5*time.Second {
		delete(s.entries, clean)
		return false
	}
	return rec.sum == sha256.Sum256(data)
}

// ReadMarkdown reads a Markdown file from disk as UTF-8 text.
func ReadMarkdown(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// WriteMarkdownAtomic writes content to path via a synced sibling temp file
// and atomic rename, preserving existing permissions where possible.
func WriteMarkdownAtomic(path, content string, self *SelfWrites) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	perm := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		perm = info.Mode().Perm()
	}
	data := []byte(content)
	if self != nil {
		self.Record(path, data)
	}
	tmp, err := os.CreateTemp(dir, ".violet-save-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = tmp.Close()
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}
