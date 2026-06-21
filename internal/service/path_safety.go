package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type PathSafety struct {
	allowedDirs []string
}

func NewPathSafety(allowedDirs ...string) *PathSafety {
	return &PathSafety{allowedDirs: allowedDirs}
}

func (p *PathSafety) IsAllowed(path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	for _, dir := range p.allowedDirs {
		absDir, err := filepath.Abs(dir)
		if err != nil {
			continue
		}

		rel, err := filepath.Rel(absDir, absPath)
		if err != nil {
			continue
		}

		if !strings.HasPrefix(rel, "..") {
			return nil
		}
	}

	return fmt.Errorf("path not in allowed directories: %s", path)
}

func (p *PathSafety) ValidateWrite(path string) error {
	if err := p.IsAllowed(path); err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("parent directory does not exist: %s", dir)
	}

	return nil
}

func (p *PathSafety) ValidateExecute(path string) error {
	return p.IsAllowed(path)
}
