package main 

import "testing"

// TestCorriger vérifie que corriger rend le texte attendu
func TestCorriger(t *testing.T) {
	// Chaque cas contient un texte de départ et le résultat attendu
	tests := []struct {
		input    string
		output   string
	}{
			// Texte vide
		{"", ""},
		// Texte déjà correct
		{"hello world", "hello world"},
		// Espaces en trop
		{"  hello    world  ", "hello world"},
		// Plusieurs lignes
		{"un\ndeux", "un\ndeux"},
		// Fins de ligne Windows
		{"un\r\ndeux", "un\ndeux"},
		// Lignes vides gardées
		{"un\n\ndeux\n", "un\n\ndeux\n"},
	}
	}
	// On essaie tous les cas, un par un
	for _, test := range tests {
		result := corriger(test.input)
		if result != test.output {
			t.Errorf("corriger(%q) = %q, attendu %q", test.input, result, test.output)
		}
	}