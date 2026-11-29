# push-swap

Projet en Go (bibliothèque standard uniquement) : deux programmes qui travaillent sur deux piles `a` et `b`.

- `push-swap` affiche une liste d'instructions qui trie les entiers reçus (le plus petit en haut de `a`).
- `checker` lit des instructions sur l'entrée standard, les exécute et affiche `OK` ou `KO`.

Les erreurs (argument non entier, doublon, instruction inconnue) affichent `Error` sur la sortie d'erreur.

## Utilisation

```
go build -o push-swap ./cmd/push-swap
go build -o checker ./cmd/checker
go test ./...

ARG="4 67 3 87 23"; ./push-swap "$ARG" | ./checker "$ARG"
```

## Organisation

- `cmd/push-swap`, `cmd/checker` : les deux `main.go`
- `internal/parser` : lecture et validation des arguments
- `internal/stack` : les piles et les 11 instructions
- `internal/solver` : l'algorithme de tri

## Algorithme

- 6 nombres ou moins : on essaie toutes les instructions niveau par niveau (parcours en largeur). Le premier résultat trié est le plus court possible.
- Plus de 6 nombres : on remplace les nombres par leur rang, on envoie les nombres de `a` vers `b` par tranches de rangs, puis on ramène toujours le plus grand de `b` vers `a`.
