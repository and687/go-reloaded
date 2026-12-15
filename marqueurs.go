package main 

import "strconv"

// appliquerMarqueurs execute les marqueurs et les retire de la liste 
func appliquerMarqueurs(marqueurs []string, texte string) string {
	resultat := []string()
	for _, marqueur := range marqueurs {
		switch marqueur {
			case "(hex)":
				convertirDernier(resultat, 16)
				case "(bin)":
				convertirDernier(resultat, 2)
				default:
				resultat = append(resultat, marqueur)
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
	                   