# Go Reloaded

Go Reloaded est un programme en Go qui lit un fichier texte, applique plusieurs
règles de correction, puis écrit le résultat dans un autre fichier.

## Prérequis

- Go installé sur votre ordinateur.

## Utilisation

Depuis le dossier `go-reloaded`, lancez :

```powershell
go run . entree.txt sortie.txt
```

Le premier chemin est le fichier à corriger et le second est le fichier où
enregistrer le résultat. Utilisez deux chemins différents pour ne pas remplacer
le fichier d'entrée.

Le programme affiche une erreur si le fichier d'entrée ne peut pas être lu ou si
le fichier de sortie ne peut pas être écrit.

## Règles de correction

- Remplace les mots `mal`, `mauvais` et `incorrect` par `bien`, `bon` et
  `correct`.
- Applique les marqueurs :
  - `(up)` met le mot précédent en majuscules.
  - `(low)` met le mot précédent en minuscules.
  - `(cap)` met la première lettre du mot précédent en majuscule et le reste
    en minuscules.
  - `(up, 2)`, `(low, 3)` ou `(cap, 2)` appliquent la règle aux mots précédents
    indiqués par le nombre.
  - `(hex)` convertit le nombre hexadécimal précédent en décimal.
  - `(bin)` convertit le nombre binaire précédent en décimal.
- Corrige les espaces avant et après les signes `. , ; : ! ?`.
- Remplace `a` par `an` devant un mot commençant par une voyelle ou un `h`.
- Retire les espaces placés à l'intérieur des guillemets appariés, sans modifier
  les apostrophes au milieu d'un mot.

Les marqueurs doivent être écrits en minuscules. Les signes de ponctuation seuls
ne comptent pas comme des mots pour les marqueurs avec un nombre.

## Exemple

Entrée :

```text
it (cap) was ' a amazing ' day ,right ? ff (hex) files
```

Résultat :

```text
It was 'an amazing' day, right? 255 files
```

Le fichier [entree.txt](./entree.txt) contient d'autres exemples. Le résultat
peut être enregistré dans [sortie.txt](./sortie.txt) ou dans un autre fichier.

## Tests

Depuis le dossier `go-reloaded`, lancez :

```powershell
go test ./...
```

## Fichiers principaux

- `main.go` : lit les arguments, lit le fichier d'entrée et écrit le résultat.
- `corriger.go` : applique les règles ligne par ligne.
- `marqueurs.go` : traite les marqueurs de conversion et de mise en forme.
- `ponctuation.go` : corrige les espaces autour de la ponctuation.
- `articles.go` : applique la règle de `a` et `an`.
- `guillemets.go` : colle les guillemets aux mots qu'ils entourent.
- `corriger_test.go` : vérifie les corrections avec des tests.
- `explication_code.txt` : guide détaillé en commentaires pour débuter.
