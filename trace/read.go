package trace

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ReadFile loads a Node tree from a JSON file at the given path.
func ReadFile(path string) (*Node, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("trace: read file: %w", err)
	}
	var node Node
	if err := json.Unmarshal(data, &node); err != nil {
		return nil, fmt.Errorf("trace: unmarshal: %w", err)
	}
	return &node, nil
}

// ReadLatest loads the most recently modified .json trace file from a directory.
// Returns an error if the directory contains no JSON files.
func ReadLatest(dir string) (*Node, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("trace: read dir: %w", err)
	}

	var latest os.DirEntry
	var latestTime int64
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if t := info.ModTime().UnixNano(); t > latestTime {
			latestTime = t
			latest = e
		}
	}

	if latest == nil {
		return nil, fmt.Errorf("trace: no JSON files in %s", dir)
	}

	return ReadFile(filepath.Join(dir, latest.Name()))
}
