package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type MemoryItem struct {
	Kind      string
	Text      string
	Timestamp time.Time
}

type MemoryStore struct {
	workspace string
	memoryDir string
	mu        sync.RWMutex
}

func NewMemoryStore(workspace string) *MemoryStore {
	ms := &MemoryStore{
		workspace: workspace,
		memoryDir: filepath.Join(workspace, "memory"),
	}
	_ = os.MkdirAll(ms.memoryDir, 0o755)
	return ms
}

func (s *MemoryStore) AppendToday(text string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(s.memoryDir, 0o755); err != nil {
		return err
	}
	name := time.Now().UTC().Format("2006-01-02") + ".md"
	path := filepath.Join(s.memoryDir, name)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "[%s] %s\n", time.Now().UTC().Format("15:04:05"), text)
	return err
}

func (s *MemoryStore) ReadToday() (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	name := time.Now().UTC().Format("2006-01-02") + ".md"
	path := filepath.Join(s.memoryDir, name)
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return string(b), nil
}

func (s *MemoryStore) ReadLongTerm() (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	path := filepath.Join(s.memoryDir, "MEMORY.md")
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return string(b), nil
}

func (s *MemoryStore) WriteLongTerm(content string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(s.memoryDir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(s.memoryDir, "MEMORY.md")
	return os.WriteFile(path, []byte(content), 0o644)
}

func (s *MemoryStore) GetMemoryContext() (string, error) {
	lt, err := s.ReadLongTerm()
	if err != nil {
		return "", err
	}
	td, err := s.ReadToday()
	if err != nil {
		return "", err
	}
	
	var sb strings.Builder
	if lt != "" {
		sb.WriteString("## Long Term Memory\n" + lt + "\n\n")
	}
	if td != "" {
		sb.WriteString(fmt.Sprintf("## Today's Notes (%s)\n%s\n", time.Now().UTC().Format("2006-01-02"), td))
	}
	
	return sb.String(), nil
}
