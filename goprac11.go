package main

import (
	"fmt"
	"time"
)

func main() {
	stock := make(chan float64)
	crypto := make(chan float64)
	gold := make(chan float64)

	target := 1000.0

	// Stock price generator
	go func() {
		prices := []float64{950, 980, 1000, 1050}

		for _, p := range prices {
			time.Sleep(time.Second)
			stock <- p
		}
	}()

	// Crypto price generator
	go func() {
		prices := []float64{900, 950, 990, 1020}

		for _, p := range prices {
			time.Sleep(time.Second)
			crypto <- p
		}
	}()

	// Gold price generator
	go func() {
		prices := []float64{920, 960, 980, 1010}

		for _, p := range prices {
			time.Sleep(time.Second)
			gold <- p
		}
	}()

	fmt.Println("Monitoring Market Prices...")
	fmt.Println("Target Price:", target)

	for {
		select {
		case price := <-stock:
			fmt.Println("Stock Price:", price)

			if price >= target {
				fmt.Println("ALERT! Stock reached target price.")
				return
			}

		case price := <-crypto:
			fmt.Println("Crypto Price:", price)

			if price >= target {
				fmt.Println("ALERT! Crypto reached target price.")
				return
			}

		case price := <-gold:
			fmt.Println("Gold Price:", price)

			if price >= target {
				fmt.Println("ALERT! Gold reached target price.")
				return
			}
		}
	}
}