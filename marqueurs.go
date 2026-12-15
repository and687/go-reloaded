package main 

import (
	"strconv"
	"strings"
	"unicode"
)


// appliquerMarqueurs exécute les marqueurs et les retire de la liste.
func appliquerMarqueurs(mots []string) []string {
	resultat := []string{}
	for i := 0; i < len(mots); i++ {
		// Marqueur en deux morceaux, comme (up, 2)
		if i+1 < len(mots) {
			changer, nombre := lireMarqueurNombre(mots[i], mots[i+1])
			if changer != nil {
				changerDerniers(resultat, nombre, changer)
				i++ // on saute le deuxième morceau
				continue
			}
		}
		// Marqueur simple ou mot normal
		switch mots[i] {
		case "(hex)":
			convertirDernier(resultat, 16)
		case "(bin)":
			convertirDernier(resultat, 2)
		case "(up)":
			changerDerniers(resultat, 1, strings.ToUpper)
		case "(low)":
			changerDerniers(resultat, 1, strings.ToLower)
		case "(cap)":
			changerDerniers(resultat, 1, capitaliser)
		default:
			resultat = append(resultat, mots[i])
		}
	}
	return resultat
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

// changerDerniers applique une fonction aux derniers mots de la liste.
func changerDerniers(mots []string, nombre int, changer func(string) string) {
	debut := len(mots) - nombre
	if debut < 0 {
		debut = 0
	}
	for i := debut; i < len(mots); i++ {
		mots[i] = changer(mots[i])
	}
}

// lireMarqueurNombre reconnaît un marqueur en deux morceaux, comme "(up," et "2)".
// Elle rend nil si ce n'est pas un marqueur.
func lireMarqueurNombre(debut, fin string) (func(string) string, int) {
	if !strings.HasPrefix(debut, "(") || !strings.HasSuffix(debut, ",") || !strings.HasSuffix(fin, ")") {
		return nil, 0
	}
	// Extraire le nombre du marqueur
	nombreStr := strings.TrimSuffix(fin, ")")
	nombre, err := strconv.Atoi(nombreStr)
	if err != nil || nombre < 1 {
		return nil, 0
	}
	// Déterminer la fonction à appliquer selon le marqueur
	switch strings.TrimSuffix(strings.TrimPrefix(debut, "("), ",") {
	case "up":
		return strings.ToUpper, nombre
	case "low":
		return strings.ToLower, nombre
	case "cap":
		return capitaliser, nombre
	default:
		return nil, 0
	}
}