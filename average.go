package main

import (
	"fmt"
	"sort"
)

type Student struct {
	Name    string
	Average float64
}

func main() {

	// Map of slices: Student Name -> Marks

	students := map[string][]float64{
		"Sudarshan": {85, 90, 78, 92, 88},
		"Vedant":    {75, 80, 72, 85, 79},
		"Tanmay":    {95, 91, 89, 94, 96},
		"Tejas":     {82, 86, 80, 88, 84},
		"Rohan":     {70, 75, 78, 72, 80},
	}

	// Slice to store students with their averages
	var result []Student

	// Calculate average for each student
	for name, marks := range students {
		var sum float64

		for _, mark := range marks {
			sum += mark
		}

		average := sum / float64(len(marks))

		result = append(result, Student{
			Name:    name,
			Average: average,
		})
	}

	// Sort from highest average to lowest average
	sort.Slice(result, func(i, j int) bool {
		return result[i].Average > result[j].Average
	})

	// Display ranking
	fmt.Println("Student Ranking")
	fmt.Println("-------------------------------")

	for rank, student := range result {
		fmt.Printf(
			"Rank %d: %-10s Average: %.2f\n",
			rank+1,
			student.Name,
			student.Average,
		)
	}
}
