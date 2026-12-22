package main

import (
	"slices"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "trims and splits whitespace",
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			name:     "lowercases mixed case",
			input:    "Hello WorlD",
			expected: []string{"hello", "world"},
		},
		{
			name:     "handles empty string",
			input:    "   ",
			expected: []string{},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual := cleanInput(c.input)

			if !slices.Equal(actual, c.expected) {
				t.Fatalf("input %q: expected %#v, got %#v", c.input, c.expected, actual)
			}
		})
	}
}
