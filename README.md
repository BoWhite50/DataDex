# DataDex – Super Smash Bros. Ultimate

<!-- 1 ou 2 phrases : c'est quoi le site, à quoi il sert -->
___

## Lancer le projet

Prérequis : Go 1.22 ou plus.

```bash
git clone https://github.com/BoWhite50/DataDex.git
cd DataDex
go run .
```

Puis ouvrir http://localhost:8080

## API utilisée

- Base : https://smash-ultimate-api.vercel.app/beta
- Documentation : https://smash-ultimate-api.vercel.app/beta/redoc

| Endpoint | Ce qu'on récupère |
|---|---|
| `/roster-slots` | ___ |
| `/stages` | ___ |
| `/items` | ___ |

<!-- Explique en 1 phrase pourquoi on charge tout une seule fois au démarrage (api/cache.go) -->
___

## Routes du site

| Route | Méthode | Page |
|---|---|---|
| `/` | GET | Accueil + collection des combattants (recherche, filtres, pagination) |
| `/fighter?slug=...` | GET | ___ |
| `/stages` | GET | ___ |
| `/items` | GET | ___ |
| `/favorites` | GET | ___ |
| `/favorites/add` | POST | ___ |
| `/favorites/remove` | POST | ___ |
| `/about` | GET | ___ |

<!-- Vérifie avec ton collègue les noms exacts des routes qu'il a codées -->

## Fonctionnalités

- **FT1 Recherche** : sur ___ et ___ (paramètre `q`)
- **FT2 Filtres** (cumulables) : ___ (`serie`), ___ (`dispo`), ___ (`jeu`)
- **FT3 Pagination** : ___
- **FT4 Favoris** : enregistrés dans `data/favorites.json` (liste de slugs)

Tout est codé à la main en Go : on n'utilise pas les filtres de l'API.

## Organisation du code

```
api/        appels HTTP à l'API + cache chargé au démarrage
models/     structures Go (Fighter, Stage, Item)
services/   recherche, filtres, favoris
templates/  pages HTML (html/template)
static/     CSS et images
data/       favorites.json
main.go     routes et handlers
```

## Équipe

- ___ : back-end (api, models, services)
- ___ : front-end (templates, CSS, routes)
