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
	students := map[string][]float64{
		"Rahul":  {85, 78, 92, 88},
		"Priya":  {92, 89, 95, 91},
		"Amit":   {76, 82, 79, 85},
		"Neha":   {88, 94, 90, 86},
		"Shubham": {95, 90, 93, 96},
	}

	var result []Student

	for name, marks := range students {
		total := 0.0

		for _, mark := range marks {
			total += mark
		}

		average := total / float64(len(marks))

		result = append(result, Student{
			Name:    name,
			Average: average,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Average > result[j].Average
	})

	fmt.Println("Student Ranking")
	fmt.Println("-------------------------")

	for i, student := range result {
		fmt.Printf(
			"Rank %d: %s - Average: %.2f\n",
			i+1, student.Name, student.Average,
		)
	}
}