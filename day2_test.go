package main

import (
	"testing"
)

func TestIsInvalid(t *testing.T) {
	tests := []struct {
		number   int
		expected bool
	}{
		{4444544445, true}, // 5 repeated twice
		{6464, true},       // 64 repeated twice
		{123123, true},     // 123 repeated twice
		{12, false},        // no repeat
		{123, false},       // no repeat
		{1234, false},      // no repeat
		{2222221, false},   // no repeat
		{123123123, true},  // 123 repeated 3 times
	}

	for _, tt := range tests {
		result := IsInvalid(tt.number)
		if result != tt.expected {
			t.Errorf("isInvalid(%d) = %v, expected %v", tt.number, result, tt.expected)
		}
	}
}
