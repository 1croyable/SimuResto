package environment

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// DefaultConfigFile is the file used by the "Save config" and "Load config" buttons.
const DefaultConfigFile = "simuresto_config.txt"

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
