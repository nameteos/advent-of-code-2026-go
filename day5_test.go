package main

import "testing"

func TestPartOne(t *testing.T) {
	ranges := []IntRange{
		{3, 5},
		{10, 14},
		{12, 18},
		{16, 20},
		{16, 20},
		{16, 20},
		{16, 20},
		{79225938624159, 79772919561224},
		{445994870830027, 449475105431654},
		{485052355932434, 489723347156062},
		{252033180861215, 252511696149831},
		{455027942886900, 455027942886900},
	}

	tests := []struct {
		id            int
		expectedMatch bool
	}{
		{1, false},               // spoiled - not in any range
		{5, true},                // fresh - in range 3-5
		{8, false},               // spoiled
		{11, true},               // fresh - in range 10-14
		{17, true},               // fresh - in ranges 12-18 and 16-20
		{32, false},              // spoiled
		{3, true},                // boundary - start of 3-5
		{20, true},               // boundary - end of 16-20
		{483969530684122, false}, // boundary - end of 16-20
		{134846534475894, false}, // boundary - end of 16-20
		{324241214092481, false}, // boundary - end of 16-20
		{244191528770542, false}, // boundary - end of 16-20
		{124507758892152, false}, // boundary - end of 16-20
	}

	for _, tt := range tests {
		hasMatch := hasMatchWithRanges(tt.id, ranges)
		if hasMatch != tt.expectedMatch {
			t.Errorf("ID %d: expected match=%v, got match=%v", tt.id, tt.expectedMatch, hasMatch)
		}
	}
}

func hasMatchWithRanges(id int, ranges []IntRange) bool {
	for _, r := range ranges {
		if id >= r.Start && id <= r.End {
			return true
		}
	}
	return false
}

func TestAddRange(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		initialRanges []IntRange
		expectedRange []IntRange
	}{
		{
			name:          "Add range to empty list",
			input:         "5-10",
			initialRanges: []IntRange{},
			expectedRange: []IntRange{{5, 10}},
		},
		{
			name:          "Add non-overlapping range",
			input:         "15-20",
			initialRanges: []IntRange{{5, 10}},
			expectedRange: []IntRange{{5, 10}, {15, 20}},
		},
		{
			name:          "Merge overlapping range - extend end",
			input:         "8-15",
			initialRanges: []IntRange{{5, 10}},
			expectedRange: []IntRange{{5, 15}},
		},
		{
			name:          "Merge overlapping range - extend start",
			input:         "1-7",
			initialRanges: []IntRange{{5, 10}},
			expectedRange: []IntRange{{1, 10}},
		},
		{
			name:          "Merge overlapping range - extend both",
			input:         "1-15",
			initialRanges: []IntRange{{5, 10}},
			expectedRange: []IntRange{{1, 15}},
		},
		{
			name:          "Range completely within existing",
			input:         "6-8",
			initialRanges: []IntRange{{5, 10}},
			expectedRange: []IntRange{{5, 10}},
		},
		{
			name:          "Range overlapping multiple, closing gap",
			input:         "6-12",
			initialRanges: []IntRange{{5, 8}, {10, 14}},
			expectedRange: []IntRange{{5, 14}},
		},
		{
			name:          "Range overlapping multiple, enlarging range",
			input:         "2-20",
			initialRanges: []IntRange{{5, 8}, {10, 14}},
			expectedRange: []IntRange{{2, 20}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ranges = tt.initialRanges
			addRange(tt.input)

			if len(ranges) != len(tt.expectedRange) {
				t.Errorf("Expected %d ranges, got %d", len(tt.expectedRange), len(ranges))
				t.Errorf("Expected: %v", tt.expectedRange)
				t.Errorf("Got: %v", ranges)
				return
			}

			for i, r := range ranges {
				if r.Start != tt.expectedRange[i].Start || r.End != tt.expectedRange[i].End {
					t.Errorf("Range %d: expected {%d, %d}, got {%d, %d}",
						i, tt.expectedRange[i].Start, tt.expectedRange[i].End, r.Start, r.End)
				}
			}
		})
	}
}
