package main

import (
	"fmt"
	"math/rand"
	"time"
)

func unique2D(rows, cols, min, max int) [][]int {

	arr := make([][]int, rows)
	for i := range arr {
		arr[i] = make([]int, cols)
	}

	used := make(map[int]bool)
	rand.Seed(time.Now().UnixNano())

	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			for {
				num := rand.Intn(max-min+1) + min
				if !used[num] {
					arr[i][j] = num
					used[num] = true
					break
				}
			}
		}
	}
	return arr
}

func main() {
	arr := unique2D(3, 4, 1, 50)

	fmt.Println("Уникальный двумерный массив:")
	for i := 0; i < len(arr); i++ {
		for j := 0; j < len(arr[i]); j++ {
			fmt.Printf("%2d ", arr[i][j])
		}
		fmt.Println()
	}
}
