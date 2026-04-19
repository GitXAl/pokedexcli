package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	test_cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  HeLlO WWworld        ",
			expected: []string{"hello", "wwworld"},
		},
	}

	for _, test := range test_cases {
		result := cleanInput(test.input)
		if len(test.expected) != len(result) {
			t.Errorf("Result is a slice of wrong length for input test \"%s\"\nExpected slice length: %d\nActual slice length:%d", test.input, len(test.expected), len(result))
			continue
		}
		for i := 0; i < len(result); i++ {
			if result[i] != test.expected[i] {
				t.Errorf("Wrong output on position %d:\nExpected: %s\nGotten: %s", i, test.expected[i], result[i])
			}
		}
	}
}
