package main

import (
	"testing"
)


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
			input: "  Hello World ",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("length of array doesn't match expected value %v : %v", len(actual), len(c.expected))
			continue
		}
		
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("word didn't match expected word: %s != %s", word, expectedWord)
				continue
			}
		}
	}
}
