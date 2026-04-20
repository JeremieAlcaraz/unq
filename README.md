# unq

Petit CLI macOS pour supprimer le flag de quarantaine (`com.apple.quarantine`) sur une app.

## Pourquoi

Le script Bash initial (`unquarantine.sh`) fonctionne bien, mais `unq` vise à être :

- portable sous forme d'un **binaire unique**
- simple à distribuer via **releases**
- sans dépendances runtime externes (`gum`, `python3`)

## MVP visé

1. `unq /path/to/App.app` supprime la quarantaine
2. `unq --interactive` liste les apps de `/Applications` et permet de choisir
3. `unq --dry-run` et `unq --verbose`
4. pipeline de build/release avec `goreleaser`

## Statut

🚧 Initialisation du repo + création des issues d'implémentation.
