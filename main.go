package main

import "fmt"

const (
	welcomeMessage = "Hello, World!"
)

// Pacific Atlantic Water Flow
//
// You are given an m x n grid of non-negative integers heights, where heights[r][c]
// represents the height above sea level of the cell at row r and column c.
//
// The island is surrounded by two oceans:
//   - The Pacific Ocean touches the top and left edges of the grid.
//   - The Atlantic Ocean touches the bottom and right edges of the grid.
//
// Water can flow from a cell to one of its four neighboring cells (up, down,
// left, or right) if and only if the neighboring cell's height is less than or
// equal to the current cell's height.
//
// Water that reaches a cell adjacent to an ocean can flow into that ocean.
//
// Return all coordinates [r, c] such that water starting from cell (r, c)
// can flow to both the Pacific and Atlantic oceans.
//
// The order of the returned coordinates does not matter.
//
// Example 1:
//
// Input:
//   heights = [][]int{
//     {1, 2, 2, 3, 5},
//     {3, 2, 3, 4, 4},
//     {2, 4, 5, 3, 1},
//     {6, 7, 1, 4, 5},
//     {5, 1, 1, 2, 4},
//   }
//
// Output:
//   [][]int{
//     {0, 4},
//     {1, 3},
//     {1, 4},
//     {2, 2},
//     {3, 0},
//     {3, 1},
//     {4, 0},
//   }
//
// Note:
//   - The output order may vary.
//
// Constraints:
//   - 1 <= m, n
//   - heights[r][c] >= 0
//

func pacificAtlantic(heights [][]int) [][]int {
	panic("implement me")
}

func main() {
	heights := [][]int{
		{1, 2, 2, 3, 5},
		{3, 2, 3, 4, 4},
		{2, 4, 5, 3, 1},
		{6, 7, 1, 4, 5},
		{5, 1, 1, 2, 4},
	}

	result := pacificAtlantic(heights)

	fmt.Println("Cells that can reach both oceans:")
	for _, x := range result {
		fmt.Println(x)
	}
}

// HelloWorld returns the classic greeting message
func HelloWorld() string {
	return welcomeMessage
}
