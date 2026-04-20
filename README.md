# unq

Petit CLI macOS pour supprimer le flag de quarantaine (`com.apple.quarantine`) sur une app **ou un binaire**.

`unq` détecte automatiquement `gum` et reprend le rendu du script original (style, picker, confirm, spinner).
Sans `gum` (ou avec `--no-gum`), il bascule sur une UI native Go.

## Pourquoi

Le script Bash initial (`unquarantine.sh`) fonctionne bien, mais `unq` vise à être :

- portable sous forme d'un **binaire unique**
- simple à distribuer via **releases**
- sans dépendances runtime externes (`gum`, `python3`)

## Usage

```bash
# mode direct
unq /Applications/Foo.app
unq ~/.local/bin/mon-binaire

# picker par défaut (si lancé dans un terminal)
unq

# options
unq --interactive
unq --dry-run
unq --verbose
unq --no-gum   # forcer l'UI native
```

## Picker + sources scannées

Par défaut, `unq` scanne :

- `/Applications` (apps)
- `~/Applications` (apps)
- `~/.local/bin` (binaires)
- `/opt/homebrew/bin` (binaires)

Les éléments sont affichés triés par **date d'ajout** (les plus récents en haut), avec leur **dossier source** (`/Applications`, `~/.local/bin`, etc.).

L'UI affiche aussi des animations de chargement (spinner) au scan et lors de la suppression, comme dans le script d'origine.

## Config YAML

Fichier créé automatiquement à la première exécution :

`~/.config/unq/config.yaml`

Exemple :

```yaml
scan_paths:
  - path: /Applications
    kind: app
  - path: ~/Applications
    kind: app
  - path: ~/.local/bin
    kind: bin
  - path: /opt/homebrew/bin
    kind: bin
max_display: 25
```

Tu peux ajouter/supprimer des `scan_paths` librement.

## Cache incrémental

`unq` garde un cache dans `~/Library/Caches/unq/cache.json` :

- si un dossier n'a pas changé, il n'est pas rescanné
- seules les nouveautés/changements sont recalculés

But : garder le picker **ultra rapide** après le premier scan.

## Codes de sortie

- `0` succès
- `2` usage invalide
- `3` chemin introuvable
- `4` chemin invalide (ni `.app`, ni binaire exécutable)
- `5` échec de suppression
- `6` annulation utilisateur

## Installation

### Homebrew (tap perso)

```bash
brew tap JeremieAlcaraz/tap https://github.com/JeremieAlcaraz/homebrew-tap
brew install unq
```

## Release

### Prévisualiser localement

```bash
goreleaser release --snapshot --clean
```

### Publier sur GitHub (automatique)

Le workflow `.github/workflows/release.yml` publie une release à chaque tag `v*`.

```bash
git tag v0.1.0
git push origin v0.1.0
```

### Publier sur Gitea (manuel)

```bash
goreleaser release --skip=publish --clean
tea releases create --login Marigold --repo jeremiealcaraz/unq --tag v0.1.0 --title v0.1.0
tea releases attach --login Marigold --repo jeremiealcaraz/unq --tag v0.1.0 dist/*
```

## Développement

```bash
go test ./...
```
