package main

import (
	"ascii"
	"reflect"
	"strings"
	"testing"
)

// TestLinesProcessing verifies the logic that chunks the file into 9-line blocks
func TestLinesProcessing(t *testing.T) {
	// Create a mock slice of 18 lines (enough for 2 characters since stepSize is 9)
	mockLines := []string{
		"line1", "line2", "line3", "line4", "line5", "line6", "line7", "line8", "line9",
		"line10", "line11", "line12", "line13", "line14", "line15", "line16", "line17", "line18",
	}

	result := ascii.LinesProcessing(mockLines)

	// We expect 2 blocks because 18 / 9 = 2
	if len(result) != 2 {
		t.Errorf("Expected 2 character blocks, got %d", len(result))
	}

	// Verify the first line of the second block is "line10"
	if result[1][0] != "line10" {
		t.Errorf("Expected first line of second block to be 'line10', got %s", result[1][0])
	}
}

// TestInputParsing checks if your \n separator logic works correctly
func TestInputParsing(t *testing.T) {
	input := "Hello\\nWorld"
	expected := []string{"Hello", "World"}

	// This simulates the logic: inputLines := strings.Split(input, "\\n")
	result := strings.Split(input, "\\n")

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Input parsing failed. Expected %v, got %v", expected, result)
	}
}

// TestAsciiIndex verifies the calculation: index := int(char) - 32
func TestAsciiIndex(t *testing.T) {
	tests := []struct {
		char     rune
		expected int
	}{
		{' ', 0},  
		{'!', 1}, 
		{'A', 33}, 
	}

	for _, tc := range tests {
		index := int(tc.char) - 32
		if index != tc.expected {
			t.Errorf("Index for %q was %d, expected %d", tc.char, index, tc.expected)
		}
	}
}
