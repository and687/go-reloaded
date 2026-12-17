package main

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var expressionMarqueur = regexp.MustCompile(`\((up|low|cap|hex|bin)(?:,\s*(\d+))?\)([.,;:!?]*)`)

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
		marqueur, ponctuation := separerPonctuationMarqueur(mots[i])
		switch marqueur {
		case "(hex)":
			changerDerniers(resultat, 1, hexEnDecimal)
		case "(bin)":
			changerDerniers(resultat, 1, binEnDecimal)
		case "(up)":
			changerDerniers(resultat, 1, strings.ToUpper)
		case "(low)":
			changerDerniers(resultat, 1, strings.ToLower)
		case "(cap)":
			changerDerniers(resultat, 1, capitaliser)
		default:
			resultat = append(resultat, mots[i])
		}
		if ponctuation != "" {
			resultat = append(resultat, ponctuation)
		}
	}
	return resultat
}

// separerMarqueurs isole les marqueurs même lorsqu'ils sont collés à d'autres caractères.
func separerMarqueurs(ligne string) string {
	return expressionMarqueur.ReplaceAllStringFunc(ligne, func(marqueur string) string {
		parties := expressionMarqueur.FindStringSubmatch(marqueur)
		texteMarqueur := "(" + parties[1]
		if parties[2] != "" {
			texteMarqueur += ", " + parties[2]
		}
		texteMarqueur += ")"
		return " " + texteMarqueur + " " + parties[3] + " "
	})
}

// separerPonctuationMarqueur extrait la ponctuation collée à un marqueur simple.
func separerPonctuationMarqueur(mot string) (string, string) {
	marqueur := strings.TrimRight(mot, signes)
	switch marqueur {
	case "(hex)", "(bin)", "(up)", "(low)", "(cap)":
		return marqueur, mot[len(marqueur):]
	default:
		return mot, ""
	}
}

// hexEnDecimal convertit un nombre hexadécimal en décimal.
func hexEnDecimal(mot string) string {
	return convertir(mot, 16)
}

// binEnDecimal convertit un nombre binaire en décimal.
func binEnDecimal(mot string) string {
	return convertir(mot, 2)
}

// convertir rend le nombre en décimal, ou le mot tel quel si ce n'est pas un nombre.
func convertir(mot string, base int) string {
	nombre, err := strconv.ParseInt(mot, base, 64)
	if err != nil {
		return mot
	}
	return strconv.FormatInt(nombre, 10)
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

// changerDerniers applique une fonction aux derniers mots, sans compter les signes seuls.
func changerDerniers(mots []string, nombre int, changer func(string) string) {
	// On part du dernier mot et on recule
	for i := len(mots) - 1; i >= 0 && nombre > 0; i-- {
		// Un signe seul, comme "!", n'est pas un mot : on le saute
		if seulementSignes(mots[i]) {
			continue
		}
		mots[i] = changer(mots[i])
		// Un mot de moins à changer
		nombre--
	}
}

// seulementSignes indique si un mot ne contient que des signes de ponctuation.
func seulementSignes(mot string) bool {
	if mot == "" {
		return false
	}
	for _, c := range mot {
		if !lettreSigne(c) {
			return false
		}
	}
	return true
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
