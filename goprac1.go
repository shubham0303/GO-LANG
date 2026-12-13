package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	amount := flag.Float64("amount", 1.0, "Amount to convert")
	from := flag.String("from", "USD", "Source currency")
	to := flag.String("to", "INR", "Target currency")

	flag.Parse()

	if *amount < 0 {
		fmt.Println("Error: Amount cannot be negative.")
		os.Exit(1)
	}

	rates := map[string]float64{
		"USD": 1.00,
		"INR": 83.00,
		"EUR": 0.92,
		"GBP": 0.79,
		"JPY": 150.00,
		"AUD": 1.52,
		"CAD": 1.36,
	}

	source := strings.ToUpper(*from)
	target := strings.ToUpper(*to)

	sourceRate, sourceOK := rates[source]
	targetRate, targetOK := rates[target]

	if !sourceOK {
		fmt.Println("Error: Invalid source currency.")
		os.Exit(1)
	}

	if !targetOK {
		fmt.Println("Error: Invalid target currency.")
		os.Exit(1)
	}

	usdAmount := *amount / sourceRate
	convertedAmount := usdAmount * targetRate

	fmt.Printf("%.2f %s = %.2f %s\n",
		*amount, source, convertedAmount, target)
}