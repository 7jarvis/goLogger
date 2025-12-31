package logger

import (
	"fmt"
	logfinder "loggerProject/logFinder"
)

var totalEntries, filesProccessed int
var entriesSlice []int

func ProcessMultipleFiles(filePaths []string) ([]LogEntry, error) {
	var allLogs []LogEntry
	fmt.Println("Processing files..")

	for _, v := range filePaths {
		currentEntries := 0
		logs, err, entries, errors := ReadLogFile(v)
		if err != nil || len(logs) == 0 {
			continue
		}
		allLogs = append(allLogs, logs...)
		currentEntries = entries - errors
		totalEntries += currentEntries
		filesProccessed++
		entriesSlice = append(entriesSlice, totalEntries)
		fmt.Printf("%s: %d entries\n", logfinder.GetName(v), currentEntries)
	}

	fmt.Printf("\nTotal entries processed: %d\nFiles processed successfully: %d", totalEntries, filesProccessed)
	return allLogs, nil

}
