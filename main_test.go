package main

import (
	"reflect"
	"sort"
	"testing"
	// "golang.org/x/tools/go/expect"
)

func sortResult(res [][]int) {
	sort.Slice(res, func(i, j int) bool {
		if res[i][0] == res[j][0] {
			return res[i][1] < res[j][1]
		}
		return res[i][0] < res[j][0]
	})
}

func TestPacificAtlanticExample(t *testing.T) {
	heights := [][]int{
		{1, 2, 2, 3, 5},
		{3, 2, 3, 4, 4},
		{2, 4, 5, 3, 1},
		{6, 7, 1, 4, 5},
		{5, 1, 1, 2, 4},
	}

	expected := [][]int{ // nolint
		{0, 4},
		{1, 3},
		{1, 4},
		{2, 2},
		{3, 0},
		{3, 1},
		{4, 0},
	}

	result := pacificAtlantic(heights)

	sortResult(result)
	sortResult(expected)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Expected %v, got %v", expected, result)
	}
}
