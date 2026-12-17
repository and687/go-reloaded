package main

import (
	"strings"
	"unicode"
)

// corrigerArticles remplace a par an devant une voyelle ou un h.
func corrigerArticles(texte string) string {
	mots := strings.Fields(texte)
	for i := 0; i+1 < len(mots); i++ {
		if !strings.EqualFold(mots[i], "a") || !estVoyelleOuH(mots[i+1]) {
			continue
		}
		if mots[i] == "A" {
			mots[i] = "An"
		} else {
			mots[i] = "an"
		}
	}
	return strings.Join(mots, " ")
}

// estVoyelleOuH indique si un mot commence par une voyelle ou un h.
func estVoyelleOuH(mot string) bool {
	for _, lettre := range mot {
		switch unicode.ToLower(lettre) {
		case 'a', 'e', 'i', 'o', 'u', 'h':
			return true
		default:
			return false
		}
	}
	return false
}
