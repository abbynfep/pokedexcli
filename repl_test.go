package main

import (
	"reflect"
	"testing"
)

func TestCleanInput(t *testing.T) {
	type testCase struct {
		input    string
		expected []string
	}

	testCases := []testCase{
		{
			input:    "BULBASAUR",
			expected: []string{"bulbasaur"},
		},
		{
			input:    "bulbasaur",
			expected: []string{"bulbasaur"},
		},
		{
			input:    "BuLbASauR",
			expected: []string{"bulbasaur"},
		},
		{
			input:    "HELLO POKEMON",
			expected: []string{"hello", "pokemon"},
		},
		{
			input:    "Charzard squirtle PIKACHU ",
			expected: []string{"charzard", "squirtle", "pikachu"},
		},
	}

	for _, test := range testCases {
		got := cleanInput(test.input)
		if !reflect.DeepEqual(got, test.expected) {
			t.Fatalf("expected: %#v got: %#v", test.expected, got)
		}
	}
}
