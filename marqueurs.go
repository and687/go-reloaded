package main 

import (
	"strconv"
	"strings"
	"unicode"
)


// appliquerMarqueurs execute les marqueurs et les retire de la liste 
func appliquerMarqueurs(marqueurs []string, texte string) string {
	resultat := make([]string, 0)
	for _, marqueur := range marqueurs {
		switch marqueur {
		case "(hex)":
			convertirDernier(resultat, 16)
		case "(bin)":
			convertirDernier(resultat, 2)
		case "(up)":
			changerDernier(resultat, strings.ToUpper)
		case "(low)":
			changerDernier(resultat, strings.ToLower)
		case "(cap)":
			changerDernier(resultat, capitaliser)
		default:
			resultat = append(resultat, marqueur)
		}
	}
	return strings.Join(resultat, " ")
}

// convertirDernier convertit le dernier mot de la liste en décimal selon la base donnée
func convertirDernier(mots []string, base int) {
	if len(mots) == 0 {
		return
	}
	dernier := mots[len(mots)-1]
	// Convertir le dernier mot en décimal selon la base donnée
	valeur, err := strconv.ParseInt(dernier, base, 64)
	if err != nil {
		return // Si la conversion échoue, on ne fait rien
	}
	// Remplacer le dernier mot par sa valeur décimale
	mots[len(mots)-1] = strconv.FormatInt(valeur, 10)
}

// capitaliser met la premiere lettre en majuscule et le reste en minuscules
func capitaliser(texte string) string {
	lettres := []rune(strings.ToLower(texte))
	if len(lettres) == 0 {
		return texte
	}
	lettres[0] = unicode.ToUpper(lettres[0])
	return string(lettres)
}

// changerDernier applique une fonction au dernier mot de la liste
func changerDernier(mots []string, f func(string) string) {
	if len(mots) == 0 {
		return
	}
	dernier := mots[len(mots)-1]
	mots[len(mots)-1] = f(dernier)
}
	                   