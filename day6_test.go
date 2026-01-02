package main

import (
	"reflect"
	"testing"
)

func TestPopulateTable(t *testing.T) {
	tests := []struct {
		name            string
		input           [5]string
		expectedNumbers [][]int
	}{
		{
			name: "Sample data with aligned columns",
			input: [5]string{
				"563  334 22 38 2624 77  49 73 39  49  85",
				"396 6981 61 88 8878 496 22 56 189 23  58",
				"287 3485 83 17 3576 929 26 31 133 49  42",
				"655 4247 97 83  257 518 33 78 634 552 54",
				"",
			},
			expectedNumbers: [][]int{
				{563, 334, 22, 38, 2624, 77, 49, 73, 39, 49, 85},
				{396, 6981, 61, 88, 8878, 496, 22, 56, 189, 23, 58},
				{287, 3485, 83, 17, 3576, 929, 26, 31, 133, 49, 42},
				{655, 4247, 97, 83, 257, 518, 33, 78, 634, 552, 54},
			},
		},
		{
			name: "Sample data with aligned columns",
			input: [5]string{
				"77   77",
				"496 496",
				"929 929",
				"518 518",
				"",
			},
			expectedNumbers: [][]int{
				{77, 77},
				{496, 496},
				{929, 929},
				{518, 518},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := populateTable(tt.input)

			// Check that we have the correct number of operations
			if len(result.operations) != len(tt.expectedNumbers) {
				t.Errorf("Expected %d operations, got %d", len(tt.expectedNumbers), len(result.operations))
				return
			}

			// Check each operation's numbers
			for i, expectedRow := range tt.expectedNumbers {
				if !reflect.DeepEqual(result.operations[i].numbers, expectedRow) {
					t.Errorf("Row %d: expected numbers %v, got %v", i, expectedRow, result.operations[i].numbers)
				}
			}
		})
	}
}
