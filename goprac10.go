package main

import (
	"fmt"
	"sync"
)

func worker(id int, input <-chan int, output chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()

	for data := range input {
		if data < 0 || data > 100 {
			fmt.Printf("Worker %d: Invalid marks %d\n", id, data)
			continue
		}

		result := fmt.Sprintf("Worker %d: %d%% - Valid", id, data)
		output <- result
	}
}

func main() {
	rawData := make(chan int, 5)
	processedData := make(chan string, 5)

	var wg sync.WaitGroup

	// Start workers
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, rawData, processedData, &wg)
	}

	// Send raw data
	marks := []int{85, 120, 45, 95, -10, 70}

	for _, mark := range marks {
		rawData <- mark
	}

	close(rawData)

	// Wait for workers and close output
	go func() {
		wg.Wait()
		close(processedData)
	}()

	// Display processed data
	fmt.Println("Processed Data:")

	for result := range processedData {
		fmt.Println(result)
	}

	fmt.Println("Data processing completed!")
}