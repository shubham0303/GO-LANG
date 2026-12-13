package main

import (
	"fmt"
	"log"
	"os"
	"time"
)

// Variadic function to accept multiple messages
func writeLogs(messages ...string) {
	// Open the log file
	file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}

	// Close the file when the function finishes
	defer file.Close()

	// Create a logger that writes to the file
	logger := log.New(file, "", 0)

	// Custom timestamp format
	timestampFormat := "02-01-2006 03:04:05 PM"

	// Write each message to the log file
	for _, message := range messages {
		timestamp := time.Now().Format(timestampFormat)
		logger.Printf("[%s] %s", timestamp, message)
	}

	fmt.Println("Logs written successfully!")
}

func main() {
	writeLogs(
		"Application started",
		"User logged in",
		"Data saved successfully",
		"Application stopped",
	)
}