# Forum Fix

Application web de forum en Go avec SQLite, authentification par session, posts, commentaires, catégories et réactions.

## Fonctionnalités

- inscription et connexion utilisateur
- gestion de session par cookie
- création et suppression de posts
- ajout de commentaires
- likes et dislikes sur posts et commentaires
- filtrage des posts par catégorie, posts likés et posts écrits
- pages d'erreur dédiées

## Prérequis

- Go `1.25.4`
- Git
- Docker et Docker Compose pour l'exécution conteneurisée

## Lancer en local

Depuis la racine du projet :

```bash
go run cmd/server/main.go
```

Le serveur écoute ensuite sur `http://localhost:8080`.

## Lancer les tests

```bash
go test ./...
```

Les tests ajoutés couvrent notamment :

- l'initialisation de la base SQLite
- l'insertion utilisateur et la détection des doublons
- la récupération d'utilisateur depuis une session
- la récupération des posts avec filtres
- la déconnexion et la suppression de session

## Docker

Pour démarrer l'application :

```bash
docker compose up
```

Pour l'arrêter :

```bash
docker compose down
```

Pour arrêter et supprimer les volumes :

```bash
docker compose down -v
```

Puis ouvrir `http://localhost:8080`.

## Structure

```text
cmd/server/         point d'entrée HTTP
database/schema.sql schéma SQLite
internal/db/        ouverture et initialisation de la base
internal/handlers/  logique HTTP
internal/models/    structures de données
static/             assets front
templates/          templates HTML
docs/               notes projet
```

## Base de données

Le fichier SQLite utilisé par défaut est `forum.db`. Le schéma est chargé depuis `database/schema.sql` au démarrage du serveur.
