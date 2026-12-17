package main 

import (
	"fmt"
	"os"
)

func main() {
	// vérifier qu'on a bien deux noms de fichiers 
	// os.Args contient les mots tapé dans le terminal
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . <input_file> <output_file>")
		return
	}
	entree := os.Args[1]
	sortie := os.Args[2]

	// refuser le même nom de fichier pour l'entrée et la sortie
	if entree == sortie {
		fmt.Println("Erreur: le fichier d'entrée et de sortie ne peuvent pas être les mêmes.")
		return
	}

	// lire le  fichier d'entrée
	contenu, err := os.ReadFile(entree)
	if err != nil {
		fmt.Printf("Erreur lors de la lecture du fichier d'entrée: %v\n", err)
		// %v affiche la valeur de la variable passée à fmt.Printf
		return
	}

	// corrigerr le texte 
	corrige := corriger(string(contenu))

	// écrire le texte corrigé dans le fichier de sortie
	err = os.WriteFile(sortie, []byte(corrige), 0644)
	if err != nil {
		fmt.Printf("Erreur lors de l'écriture du fichier de sortie: %v\n", err)
		return
	}

	fmt.Println("Correction terminée avec succès.")
}

// arretter affiche un message d'erreur et quitte le programme
func arretter(message string) {
	fmt.Println("Le fichier est introuvable")
	os.Exit(1)
} 

// memeFichier dit si les deux chemins menent au même fichier
func memeFichier(fichier1, fichier2 string) bool {
	info1, err1 := os.Stat(fichier1)
	info2, err2 := os.Stat(fichier2)
	if err1 != nil || err2 != nil {
		return false
	}
	return os.SameFile(info1, info2)
}