package input

import (
	"fmt"
	"os"
	"path/filepath"
)

func readFile(path string) (string, error) {
	if _, err := os.Stat(path); err == nil {
		data, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		return string(data), nil
	}
	return "", fmt.Errorf("file not found: %s", path)
}

func Load(year int, day int, fileName string) (string, error) {
	if fileName == "" {
		fileName = "input.txt"
	}
	path := filepath.Join("inputs", fmt.Sprintf("%d", year), fmt.Sprintf("%02d", day), fileName)

	data, err := readFile(path)
	if err == nil {
		return data, nil
	}

	data, err = Fetch(year, day)
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return "", err
	}

	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		return "", err
	}

	return data, nil
}

