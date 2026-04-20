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

## Usage actuel

```bash
unq /Applications/Foo.app
```

Codes de sortie:

- `0` succès
- `2` usage invalide
- `3` chemin introuvable
- `4` chemin invalide (pas un bundle `.app`)
- `5` échec de suppression (permissions, etc.)

## Développement

```bash
go test ./...
```

## Statut

- ✅ Repo initialisé
- ✅ MVP #3 (mode chemin) implémenté
- ⏳ `--interactive`
- ⏳ `--dry-run` / `--verbose`
- ⏳ Goreleaser + releases
