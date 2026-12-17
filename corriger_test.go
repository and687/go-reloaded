package main

import "testing"

// TestCorriger vérifie que corriger rend le texte attendu
func TestCorriger(t *testing.T) {
	// Chaque cas contient un texte de départ et le résultat attendu
	tests := []struct {
		input  string
		output string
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
		{"1E ! (hex)", "30!"},
		// (bin) : 10 en binaire vaut 2
		{"It has been 10 (bin) years", "It has been 2 years"},
		{"10 ! (bin)", "2!"},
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
		// Les signes seuls ne comptent pas dans le nombre de mots à modifier
		{"hello ! world (up, 2)", "HELLO! WORLD"},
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
		// Ponctuation : exemples du sujet
		{"Ready, set, go (up) !", "Ready, set, GO!"},
		{"I was sitting over there ,and then BAMM !!", "I was sitting over there, and then BAMM!!"},
		{"I was thinking ... You were right", "I was thinking... You were right"},
		{"Punctuation tests are ... kinda boring ,what do you think ?", "Punctuation tests are... kinda boring, what do you think?"},
		// Signe collé à un marqueur
		{"go (up), set", "GO, set"},
		{"go(up), set", "GO, set"},
		// Un signe seul ne compte pas comme un mot
		{"bonjour ! (up)", "BONJOUR!"},
		{"un , deux (up, 2)", "UN, DEUX"},
		// Groupe de signes différents
		{"Quoi !? Vraiment", "Quoi!? Vraiment"},
		// Ligne avec seulement un signe
		{"!", "!"},
		// a devient an : exemples du sujet
		{"There it was. A amazing rock!", "There it was. An amazing rock!"},
		{"a house", "an house"},
		// Pas de voyelle après : rien ne change
		{"a book", "a book"},
		// Mot suivant en majuscules
		{"a APPLE", "an APPLE"},
		// a en dernier mot : pas de mot suivant
		{"this is a", "this is a"},
		// Mot qui finit par a : ce n'est pas le mot a seul
		{"banana is good", "banana is good"},
		// Les guillemets sont collés au texte qu'ils entourent
		{"She said \" hello world \"", "She said \"hello world\""},
				// Guillemets : exemple du sujet
		{"As Elton John said: ' I am the most well-known homosexual in the world '", "As Elton John said: 'I am the most well-known homosexual in the world'"},
		// Toutes les règles ensemble : exemple du sujet
		{"it (cap) was ' a amazing ' day ,right ? ff (hex) files", "It was 'an amazing' day, right? 255 files"},
		// L'apostrophe dans un mot ne bouge pas
		{"It's ' parfait '", "It's 'parfait'"},
		// Deux paires dans la même ligne
		{"' un ' et ' deux '", "'un' et 'deux'"},
		// Guillemet sans partenaire : rien ne change
		{"un ' deux", "un ' deux"},
		// Guillemets et ponctuation
		{"' bonjour ! '", "'bonjour!'"},
	}
	// On essaie tous les cas, un par un
	for _, test := range tests {
		result := corriger(test.input)
		if result != test.output {
			t.Errorf("corriger(%q) = %q, attendu %q", test.input, result, test.output)
		}
	}
}
