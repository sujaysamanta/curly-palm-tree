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
	// panic("implement me")

	m, n := len(heights), len(heights[0])
	var res [][]int

	dirs := [][]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	var dfs func(r, c int, vis [][]bool, pacific, atlantic *bool)
	dfs = func(r, c int, vis [][]bool, pacific, atlantic *bool) {
		// both the oceans are visted
		if *pacific && *atlantic {
			return
		}

		vis[r][c] = true

		// respect borders
		if r == 0 || c == 0 {
			*pacific = true
		}
		if r == m-1 || c == n-1 {
			*atlantic = true
		}

		for _, v := range dirs {
			i, j := r+v[0], c+v[1]
			if i < 0 || j < 0 || i >= m || j >= n {
				continue
			}

			if vis[i][j] {
				continue
			}

			if heights[i][j] <= heights[r][c] {
				dfs(i, j, vis, pacific, atlantic)
			}
		}
	}

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			vis := make([][]bool, m)
			for v := range vis {
				vis[v] = make([]bool, n)
			}

			pacific, atlantic := false, false
			dfs(i, j, vis, &pacific, &atlantic)

			if pacific && atlantic {
				res = append(res, []int{i, j})
			}
		}
	}

	return res
}

func main() {
	heights := [][]int{
		{1, 2, 2, 3, 5},
		{3, 2, 3, 4, 4},
		{2, 4, 5, 3, 1},
		{6, 7, 1, 4, 5},
		{5, 1, 1, 2, 4},
	}

	fmt.Println("Cells that can reach both oceans: ", pacificAtlantic(heights))
}
