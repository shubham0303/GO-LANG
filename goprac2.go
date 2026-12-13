package main

import "fmt"

func main() {
	var rows, cols int

	fmt.Print("Enter number of rows: ")
	fmt.Scan(&rows)

	fmt.Print("Enter number of columns: ")
	fmt.Scan(&cols)

	grid := make([][]int, rows)

	fmt.Println("Enter grid elements:")

	for i := 0; i < rows; i++ {
		grid[i] = make([]int, cols)

		for j := 0; j < cols; j++ {
			fmt.Scan(&grid[i][j])
		}
	}

	fmt.Println("\nRow Statistics:")

	for i := 0; i < rows; i++ {
		sum := 0
		max := grid[i][0]
		min := grid[i][0]

		for j := 0; j < cols; j++ {
			sum += grid[i][j]

			if grid[i][j] > max {
				max = grid[i][j]
			}

			if grid[i][j] < min {
				min = grid[i][j]
			}
		}

		average := float64(sum) / float64(cols)

		fmt.Printf(
			"Row %d: Sum=%d, Average=%.2f, Max=%d, Min=%d\n",
			i+1, sum, average, max, min,
		)
	}

	fmt.Println("\nColumn Statistics:")

	for j := 0; j < cols; j++ {
		sum := 0
		max := grid[0][j]
		min := grid[0][j]

		for i := 0; i < rows; i++ {
			sum += grid[i][j]

			if grid[i][j] > max {
				max = grid[i][j]
			}

			if grid[i][j] < min {
				min = grid[i][j]
			}
		}

		average := float64(sum) / float64(rows)

		fmt.Printf(
			"Column %d: Sum=%d, Average=%.2f, Max=%d, Min=%d\n",
			j+1, sum, average, max, min,
		)
	}
}