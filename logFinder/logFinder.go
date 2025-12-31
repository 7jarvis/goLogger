package logfinder

import (
	"fmt"
	"os"
	"path/filepath"
)

func ScanLogDirectory(dirPath string) ([]string, error) {
	var logFiles []string
	fmt.Printf("Scanning directory: %s", dirPath)
	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && filepath.Ext(path) == ".log" {
			logFiles = append(logFiles, path)
		}

		return nil
	})

	fmt.Printf("Found %d log files", len(logFiles))
	for _, v := range logFiles {
		fmt.Printf("- %s\n", GetName(v))
	}

	return logFiles, err
}

func GetName(path string) string {
	return filepath.Base(path)
}
