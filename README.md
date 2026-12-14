# DataDex – Super Smash Bros. Ultimate

DataDex est un site web en Go (`net/http` + `html/template`) pour explorer les combattants, stages et objets de Super Smash Bros. Ultimate à partir d'une API REST. On peut rechercher et filtrer les combattants, les parcourir page par page, voir leur fiche et garder ses favoris.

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
| `/roster-slots` | Les 86 combattants : nom, slug, série, disponibilité, jeux précédents, images des costumes |
| `/stages` | Les stages : nom, série, disponibilité, image. L'API les découpe en pages, donc on boucle sur les pages jusqu'à une page vide |
| `/items` | Les objets : nom, série, types, objet lourd ou non, image |

`api.LoadAll()` (`api/cache.go`) appelle les 3 endpoints une seule fois au démarrage du serveur et garde les résultats en mémoire (protégés par un mutex) : les pages n'appellent plus l'API à chaque requête, elles s'affichent plus vite et on ne surcharge pas l'API.

## Routes du site

| Route | Méthode | Page |
|---|---|---|
| `/` | GET | Accueil + collection des combattants (recherche, filtres, pagination) |
| `/fighter?slug=...` | GET | Fiche détaillée d'un combattant |
| `/stages` | GET | Liste des stages |
| `/items` | GET | Liste des objets |
| `/favorites` | GET | Page des favoris |
| `/favorites/add` | POST | Ajoute un favori (champ `slug`) |
| `/favorites/remove` | POST | Retire un favori (champ `slug`) |
| `/about` | GET | Page À propos / FAQ |
| `/static/...` | GET | Fichiers CSS et images |

## Paramètres de recherche

Le formulaire de l'accueil envoie ses valeurs en GET, dans l'URL :

| Paramètre | Rôle | Exemple |
|---|---|---|
| `q` | Texte recherché dans le nom ou la série | `mario` |
| `serie` | Série du combattant | `Super Mario` |
| `dispo` | Disponibilité | `Starter`, `Unlockable`, `Paid DLC` |
| `jeu` | Jeu précédent où le combattant apparaît | `64`, `Melee`, `Brawl`, `3DS`, `Wii U`, `new` |
| `page` | Numéro de page | `2` |

Exemple : http://localhost:8080/?q=mario&dispo=Starter&page=2

## Fonctionnalités

- **FT1 Recherche** : sur le nom et la série du combattant, sans tenir compte des majuscules ni des espaces autour (paramètre `q`)
- **FT2 Filtres** (cumulables) : série (`serie`), disponibilité Starter / Unlockable / Paid DLC (`dispo`), jeu précédent 64 / Melee / Brawl / 3DS / Wii U, ou `new` pour les nouveaux venus (`jeu`)
- **FT3 Pagination** : 9 combattants par page, page choisie avec le paramètre `page` (ramenée entre 1 et le nombre de pages), liens Précédent / Suivant
- **FT4 Favoris** : enregistrés dans `data/favorites.json` (liste de slugs). Un ajout ne crée pas de doublon, une suppression renvoie une erreur si le slug n'est pas dans la liste

Tout est codé à la main en Go : on n'utilise pas les filtres de l'API.

## Pages et critères

| Page demandée | Route |
|---|---|
| Accueil | `/` |
| Collection | `/` (liste paginée des combattants) |
| Recherche et filtres | `/?q=...&serie=...&dispo=...&jeu=...` |
| Détail | `/fighter?slug=...` |
| Favoris | `/favorites` |
| À propos | `/about` |

Le header et le footer sont présents sur toutes les pages : ils sont définis une seule fois dans `templates/layout.html` (`{{define "header"}}` et `{{define "footer"}}`) et appelés dans chaque page avec `{{template "header" .}}` et `{{template "footer" .}}`.

## Gestion des erreurs

- `handlers.RenderError` affiche `templates/error.html` avec le code HTTP (404, 500...) et un message clair, au lieu de faire planter le serveur.
- Si l'API ne répond pas au démarrage, `LoadAll` échoue mais le serveur démarre quand même : il affiche seulement un avertissement dans la console.

## Organisation du code

```
api/        appels HTTP à l'API + cache chargé au démarrage
models/     structures Go (Fighter, Stage, Item)
services/   recherche, filtres, favoris
handlers/   fonctions partagées par les handlers (page d'erreur)
templates/  pages HTML (html/template)
static/     CSS et images
data/       favorites.json
main.go     démarrage du serveur, routes et handlers
```

## Gestion de projet

- Une branche par fonctionnalité (`backend`, `back-filtre`, `feat/front-layout`, `feat/go-templates`, `check-error`...), fusionnée dans `main` par pull request.
- Commits au format Conventional Commits : `feat:`, `fix:`, `docs:`, `chore:`.
- `.gitignore` pour ne pas versionner les exécutables et les fichiers d'éditeur.

## Limites et améliorations possibles

- Les données sont chargées au démarrage : si l'API change, il faut redémarrer le serveur pour les mettre à jour.
- Les favoris sont dans un seul fichier, donc partagés par tous les utilisateurs du site.
- Pas de tests automatisés pour l'instant.

## Équipe

- Yannis : back-end (api, models, services, favoris, erreurs)
- Andy : front-end (templates, CSS, routes, pagination)
