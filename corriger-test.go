package main 

import "testing"

func TestCorriger(t *testing.T) {
	tests := []struct {
		input    string
		output   string
	}{
		{"mal mauvais incorrect", "bien bon correct"},
		{"ceci est un test", "ceci est un test"},
		{"mal mal mal", "bien bien bien"},
	}
	for _, test := range tests {
		result := corriger(test.input)
		if result != test.output {
			t.Errorf("corriger(%q) = %q, attendu %q", test.input, result, test.output)
		}
	}
}