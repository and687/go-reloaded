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
		// (hex) : 1E en hexadécimal vaut 30
				{"1E (hex) files were added", "30 files were added"},
				// (bin) : 10 en binaire vaut 2
		{"It has been 10 (bin) years", "It has been 2 years"},
		// Les deux marqueurs dans la même ligne
		{"Simply add 42 (hex) and 10 (bin) and you will see the result is 68.", "Simply add 66 and 2 and you will see the result is 68."},
		// zz n'est pas un nombre : le mot reste, le marqueur est effacé
		{"zz (hex) is", "zz is"},
		// Aucun mot avant le marqueur : il est juste effacé
		{"(hex) hello", "hello"},
		// Ligne avec seulement un marqueur : résultat vide
		{"(bin)", ""},
		// (up) : le mot passe en majuscules
		{"Ready, set, go (up) now", "Ready, set, GO now"},
		// (low) : le mot passe en minuscules
		{"I should stop SHOUTING (low)", "I should stop shouting"},
		// (cap) : majuscule au début
		{"Welcome to the Brooklyn bridge (cap)", "Welcome to the Brooklyn Bridge"},
		// (cap) : les autres lettres passent en minuscules
		{"bRIDGE (cap)", "Bridge"},
		// Première lettre avec un accent
		{"élan (cap)", "Élan"},
		// Aucun mot avant le marqueur
		{"(up) hello world", "hello world"},
				// (up, 2) : change les deux mots d'avant
		{"This is so exciting (up, 2)", "This is SO EXCITING"},
		// (low, 3) : change les trois mots d'avant
		{"STOP THAT NOISE NOW (low, 3)", "STOP that noise now"},
		// (cap, 6) : change les six mots d'avant
		{"it was the age of foolishness (cap, 6)", "It Was The Age Of Foolishness"},
		// Nombre plus grand que le nombre de mots : tous changent
		{"hello world (up, 5)", "HELLO WORLD"},
		// Ligne avec seulement un marqueur
		{"(up, 2)", ""},
		// Marqueurs incomplets ou faux : le texte reste
		{"hello (up,", "hello (up,"},
		{"hello (up, abc)", "hello (up, abc)"},
	}
	// On essaie tous les cas, un par un
	for _, test := range tests {
		result := corriger(test.input)
		if result != test.output {
			t.Errorf("corriger(%q) = %q, attendu %q", test.input, result, test.output)
		}
	}
}