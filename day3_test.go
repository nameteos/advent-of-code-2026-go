package main

import (
	"testing"
)

func TestGetJoltage(t *testing.T) {
	tests := []struct {
		numbers  string
		expected int
	}{
		{"987654321111111", 987654321111},
		{"811111111111119", 811111111119},
		{"234234234234278", 434234234278},
		{"818181911112111", 888911112111},
	}

	for _, tt := range tests {
		result := getJoltage(tt.numbers)
		if result != tt.expected {
			t.Errorf("getJoltage(%s) = %v, expected %v", tt.numbers, result, tt.expected)
		}
	}
}
