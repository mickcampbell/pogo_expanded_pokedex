package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hElLo WoRlD",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Hello GoLang World",
			expected: []string{"hello", "golang", "world"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		// Check the length of the actual slice
		// if they don't match, use t.Errorf and continue to the next case
		if len(actual) != len(c.expected) {
			t.Errorf("Length Expected %v, Length Received %v\nInput: %s", len(c.expected), len(actual), c.input)
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			// and fail the test
			if word != expectedWord {
				t.Errorf("Word Expected %s, Word Received %s\nInput: %s", expectedWord, word, c.input)
			}
		}
	}
}