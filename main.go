package main

import (
	"fmt"
	logfinder "loggerProject/logFinder"
	"loggerProject/logger"
	"os"
)

func main() {
	// log := "2023-12-25T14:30:15.123Z [INFO] user-service: User authenticated, request_id=req_abc123, user_id=12345"

	// entry, err := logger.ParseLogLine(log)
	// if err != nil {
	// 	fmt.Println("Error:", err)
	// 	return
	// }

	// fmt.Printf("%+v\n", entry)

	logger.ReadLogFile("user-service.log")
	logger.PrintResults()

	logger.ReadLogFile("payment-service.log")
	logger.PrintResults()

	logger.ReadLogFile("order-service.log")
	logger.PrintResults()

	logs, err := logfinder.ScanLogDirectory("D:\\loggerGoProject\\")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println(logs)

	allLogs, err := logfinder.ScanLogDirectory("D:\\loggerGoProject\\")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	logger.ProcessMultipleFiles(allLogs)

}
