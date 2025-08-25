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
			input:    "hello",
			expected: []string{"hello"},
		}, {
			input:    "",
			expected: []string{},
		}, {
			input:    "hello world CHARMANDER GUH",
			expected: []string{"hello", "world", "charmander", "guh"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		expectedLen, actualLen := len(c.expected), len(actual)

		if expectedLen != actualLen {
			t.Errorf("Expected Length: %v, Actual Length: %v", expectedLen, actualLen)
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf(("Actual and Expected don't match!"))
			}
		}
	}

}
