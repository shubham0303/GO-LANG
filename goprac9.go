package main

import (
	"fmt"
	"sync"
	"time"
)

// Download function
func downloadAsset(asset string, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Println("Downloading:", asset)

	// Simulate network delay
	time.Sleep(2 * time.Second)

	fmt.Println("Download completed:", asset)
}

func main() {
	assets := []string{
		"image.png",
		"document.pdf",
		"video.mp4",
	}

	var wg sync.WaitGroup

	fmt.Println("Starting asset downloads...")

	for _, asset := range assets {
		wg.Add(1)

		go downloadAsset(asset, &wg)
	}

	// Wait for all downloads
	wg.Wait()

	fmt.Println("All downloads completed successfully!")
}