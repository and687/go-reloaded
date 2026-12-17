package main

import "strings"

// signes contient les signes de ponctuation a corriger
const signes = ".,;:!?"

// lettreSigne dit si une lettre est un signe de ponctuation
func lettreSigne(c rune) bool {
	return strings.ContainsRune(signes, c)
}

// corrigerPonctuation corrige les espaces avant et après la ponctuation
func corrigerPonctuation(ligne string) string {
	lettres := []rune(ligne)
	resultat := []rune{}

	for i, c := range lettres {
		if c == ' ' {
			// Supprimer les espaces avant un signe de ponctuation
			if i+1 < len(lettres) && lettreSigne(lettres[i+1]) {
				continue
			}
		}

		resultat = append(resultat, c)

		if lettreSigne(c) && i+1 < len(lettres) {
			suivante := lettres[i+1]
			if suivante != ' ' && suivante != '\n' &&
				!lettreSigne(suivante) && suivante != ')' && suivante != ']' && suivante != '}' {
				resultat = append(resultat, ' ')
			}
		}
	}

	return separerSignes(string(resultat))
}

// separerSignes ajuste les parenthèses et les signes de ponctuation collés
func separerSignes(ligne string) string {
	return strings.Join(strings.Fields(ligne), " ")
}
