
package main

import (
	"fmt"
	"sync"
)

var (
	analyticsCount int
	mutex          sync.Mutex
)

func simulateTraffic(wg *sync.WaitGroup, requests int) {
	defer wg.Done()

	for i := 0; i < requests; i++ {
		mutex.Lock()
		analyticsCount++
		mutex.Unlock()
	}
}

func main() {
	var wg sync.WaitGroup

	numberOfUsers := 10
	requestsPerUser := 1000

	fmt.Println("Peak Traffic Simulation Started")

	for i := 0; i < numberOfUsers; i++ {
		wg.Add(1)
		go simulateTraffic(&wg, requestsPerUser)
	}

	wg.Wait()

	fmt.Println("Total Users:", numberOfUsers)
	fmt.Println("Requests Per User:", requestsPerUser)
	fmt.Println("Total Analytics Count:", analyticsCount)
	fmt.Println("Simulation Completed")
}
