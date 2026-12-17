package main

import "strings"

// corriger corrige le texte ligne par ligne en remplaçant les mots mal orthographiés par leurs corrections.
func corriger(texte string) string {
	texte = strings.ReplaceAll(texte, "\r\n", "\n") // normaliser les retours à la ligne
	lignes := strings.Split(texte, "\n")
	for i, ligne := range lignes {
		lignes[i] = corrigerLigne(ligne)
	}

	return strings.Join(lignes, "\n")
}

// corrigerLigne corrige une seule ligne
func corrigerLigne(ligne string) string {
	mots := strings.Fields(ligne)
	ligne = strings.Join(mots, " ")
	// remplacer les mots mal orthographiés par leurs corrections
	corrections := map[string]string{
		"mal":       "bien",
		"mauvais":   "bon",
		"incorrect": "correct",
	}
	for mot, correction := range corrections {
		ligne = strings.ReplaceAll(ligne, mot, correction)
	}
	ligne = strings.Join(appliquerMarqueurs(strings.Fields(ligne)), " ")
	ligne = corrigerArticles(ligne)
	return corrigerPonctuation(ligne)
}
