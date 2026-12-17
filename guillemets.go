package main

import "unicode"

// corrigerGuillemets colle les guillemets aux mots qu'ils entourent.
func corrigerGuillemets(ligne string) string {
	lettres := []rune(ligne)
	positions := trouverGuillemets(lettres)
	debuts := map[int]bool{}
	fins := map[int]bool{}
	ouvertures := map[rune]int{}
	for _, position := range positions {
		guillemet := lettres[position]
		if ouverture, ouvert := ouvertures[guillemet]; ouvert {
			debuts[ouverture] = true
			fins[position] = true
			delete(ouvertures, guillemet)
		} else {
			ouvertures[guillemet] = position
		}
	}

	resultat := []rune{}
	for i := 0; i < len(lettres); i++ {
		switch {
		case debuts[i]:
			resultat = append(resultat, lettres[i])
			for i+1 < len(lettres) && lettres[i+1] == ' ' {
				i++
			}
		case fins[i]:
			for len(resultat) > 0 && resultat[len(resultat)-1] == ' ' {
				resultat = resultat[:len(resultat)-1]
			}
			resultat = append(resultat, lettres[i])
		default:
			resultat = append(resultat, lettres[i])
		}
	}
	return string(resultat)
}

// trouverGuillemets rend la position de chaque guillemet de la ligne.
func trouverGuillemets(lettres []rune) []int {
	positions := []int{}
	for i, c := range lettres {
		if c == '"' || (c == '\'' && !estApostrophe(lettres, i)) {
			positions = append(positions, i)
		}
	}
	return positions
}

// estApostrophe dit si le signe est a l'intérieur d'un mot, comme dans "l'ordinateur".
func estApostrophe(lettres []rune, position int) bool {
	if position < 0 || position >= len(lettres) || lettres[position] != '\'' {
		return false
	}
	if position == 0 || position == len(lettres)-1 {
		return false
	}
	return unicode.IsLetter(lettres[position-1]) && unicode.IsLetter(lettres[position+1])
}

// estdansMot indique si le caractère est une lettre ou un chiffre.
func estdansMot(lettres []rune, position int) bool {
	if position < 0 || position >= len(lettres) {
		return false
	}
	return unicode.IsLetter(lettres[position]) || unicode.IsNumber(lettres[position])
}
