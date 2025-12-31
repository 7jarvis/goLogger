package logger

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

var totalLines, valid, errorsCount int
var fileName string

func ParseLogLine(line string) (LogEntry, error) {
	// Регулярное выражение для парсинга
	pattern := `^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z)\s+\[(\w+)\]\s+([\w-]+):\s+([^,]+)(.*)$`

	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(line)

	if len(matches) < 6 {
		return LogEntry{}, fmt.Errorf("failed to parse log entry")
	}

	// Парсим timestamp
	timestamp, err := time.Parse(time.RFC3339Nano, matches[1])
	if err != nil {
		return LogEntry{}, fmt.Errorf("failed to parse timestamp: %w", err)
	}

	entry := LogEntry{
		Timestamp: timestamp,
		Level:     matches[2],
		Service:   matches[3],
		Message:   matches[4],
	}

	// Извлекаем request_id и user_id из остатка
	rest := matches[5]

	if m := regexp.MustCompile(`request_id=([\w-]+)`).FindStringSubmatch(rest); m != nil {
		entry.RequestID = m[1]
	}
	if m := regexp.MustCompile(`user_id=(\d+)`).FindStringSubmatch(rest); m != nil {
		entry.UserID = m[1]
	}

	return entry, nil
}

func ReadLogFile(path string) ([]LogEntry, error, int, int) {
	totalLines, valid, errorsCount = 0, 0, 0
	logs := []LogEntry{}
	fileName = filepath.Base(path)

	//объявить слайс логов
	file, err := os.Open(path) // For read access.
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		log, err := ParseLogLine(line)
		totalLines++
		if err != nil {
			errorsCount++
			continue
		}
		logs = append(logs, log)
		valid++
	}
	return logs, nil, totalLines, errorsCount
}

func PrintResults() {
	fmt.Printf("Processing file: %s \nTotal lines: %d\nValid entries: %d\nParse errors: %d\n", fileName, totalLines, valid, errorsCount)
}
