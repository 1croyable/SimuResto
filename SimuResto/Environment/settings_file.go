package environment

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ConfigDir is the folder that holds the named settings.
const ConfigDir = "configs"

const (
	configExt     = ".txt"
	MaxConfigName = 40
)

// ValidateConfigName checks a name before it becomes a file name.
func ValidateConfigName(name string) error {
	if name == "" {
		return fmt.Errorf("the name must not be empty")
	}
	if len(name) > MaxConfigName {
		return fmt.Errorf("the name must be at most %d characters", MaxConfigName)
	}
	for _, r := range name {
		letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
		if !letter && !(r >= '0' && r <= '9') && r != '-' && r != '_' {
			return fmt.Errorf("use letters, digits, - and _ only")
		}
	}
	return nil
}

func configPath(name string) string {
	return filepath.Join(ConfigDir, filepath.Base(name)+configExt)
}

// SaveConfig saves the settings as ConfigDir/name.txt, replacing a file with the same name.
func (s Settings) SaveConfig(name string) error {
	if err := ValidateConfigName(name); err != nil {
		return err
	}
	if err := os.MkdirAll(ConfigDir, 0o755); err != nil {
		return err
	}
	return s.Save(configPath(name))
}

// LoadConfig loads ConfigDir/name.txt.
func (s *Settings) LoadConfig(name string) error {
	return s.Load(configPath(name))
}

// ListConfigs returns the names of the saved settings, newest first.
func ListConfigs() ([]string, error) {
	entries, err := os.ReadDir(ConfigDir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	type saved struct {
		name     string
		modified time.Time
	}
	var list []saved
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != configExt {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		list = append(list, saved{strings.TrimSuffix(entry.Name(), configExt), info.ModTime()})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].modified.After(list[j].modified) })

	names := make([]string, len(list))
	for i, item := range list {
		names[i] = item.name
	}
	return names, nil
}

// Save writes every setting as one "Key = Value" line.
func (s Settings) Save(path string) error {
	var b strings.Builder
	b.WriteString("# SimuResto settings\n")
	for _, field := range s.Fields() {
		fmt.Fprintf(&b, "%s = %s\n", field.Key, field.Value)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// Load reads a file written by Save. The settings change only if the whole file is valid.
func (s *Settings) Load(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	loaded := *s
	scanner := bufio.NewScanner(file)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			return fmt.Errorf("line %d: expected Key = Value", lineNumber)
		}
		if err := loaded.SetField(strings.TrimSpace(key), value); err != nil {
			return fmt.Errorf("line %d: %w", lineNumber, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if err := loaded.Validate(); err != nil {
		return err
	}
	*s = loaded
	return nil
}
