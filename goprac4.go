package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode"
)

type WordCount struct {
	Word  string
	Count int
}

func cleanText(text string) string {
	var result []rune

	for _, ch := range text {
		if unicode.IsLetter(ch) || unicode.IsNumber(ch) || unicode.IsSpace(ch) {
			result = append(result, unicode.ToLower(ch))
		}
	}

	return string(result)
}

func main() {
	file, err := os.Open("input.txt")

	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}

	defer file.Close()

	wordCount := make(map[string]int)

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := cleanText(scanner.Text())
		words := strings.Fields(line)

		for _, word := range words {
			wordCount[word]++
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	var counts []WordCount

	for word, count := range wordCount {
		counts = append(counts, WordCount{
			Word:  word,
			Count: count,
		})
	}

	sort.Slice(counts, func(i, j int) bool {
		if counts[i].Count == counts[j].Count {
			return counts[i].Word < counts[j].Word
		}

		return counts[i].Count > counts[j].Count
	})

	fmt.Println("Top 10 Most Frequent Words")
	fmt.Println("--------------------------")

	limit := 10

	if len(counts) < limit {
		limit = len(counts)
	}

	for i := 0; i < limit; i++ {
		fmt.Printf("%d. %s - %d\n",
			i+1, counts[i].Word, counts[i].Count)
	}
}