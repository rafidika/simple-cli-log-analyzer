package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"regexp"
	"github.com/rafidika/simple-cli-log-analyzer/model"
	"strconv"
)

var logPattern = regexp.MustCompile(
	`^(\S+) - (\S+) \[([^\]]+)\] "([^"]*)" (\d+) (\d+) "([^"]*)" "([^"]*)"$`,
)

func extractFields(line string) (ip, time, request, status, bytes, referer, ua string) {
	m := logPattern.FindStringSubmatch(line)
	if m == nil {
		return "", "", "", "", "", "", ""
	}
	ip = m[1]
	_ = m[2] // remote user
	time = m[3]
	request = m[4]
	status = m[5]
	bytes = m[6]
	referer = m[7]
	ua = m[8]
	return
}

func main() {
	filePath := "./sample_access.log"

	// 1. Open the log file
	file, err := os.Open(filePath)
	if err != nil {
		log.Fatalf("failed to open file: %s", err)
	}
	defer file.Close()

	// 2. Create a scanner to read the file line by line
	scanner := bufio.NewScanner(file)

	var LogAnalysisResult model.LogAnalysisResult
	// 3. Process each line
	for scanner.Scan() {
		_, _, _, status, bytes, _, _ := extractFields(scanner.Text())
		statusCode, _ := strconv.Atoi(status)
		bytesSent, _ := strconv.Atoi(bytes)
		LogAnalysisResult.AddRequest(statusCode, bytesSent)
	}

	// 4. Check for errors during scanning
	if err := scanner.Err(); err != nil {
		log.Fatalf("error reading file: %s", err)
	}

	// 5. Print the analysis results
	b, err := json.MarshalIndent(LogAnalysisResult, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(b))
}
