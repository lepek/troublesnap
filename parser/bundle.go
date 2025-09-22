package parser

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func ParseBundle(bundlePath string) (string, error) {
	var output strings.Builder

	err := filepath.WalkDir(bundlePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		if strings.HasSuffix(d.Name(), ".yaml") || strings.HasSuffix(d.Name(), ".yml") ||
			strings.HasSuffix(d.Name(), ".json") || strings.HasSuffix(d.Name(), ".log") {
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			output.WriteString("--- FILE: " + path + "\n")
			output.Write(content)
			output.WriteString("\n\n")
		}
		return nil
	})

	if err != nil {
		return "", err
	}
	return output.String(), nil
}
