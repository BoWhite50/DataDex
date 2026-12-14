# DataDex – Super Smash Bros. Ultimate

DataDex est un catalogue web de personnages, d’arènes et d’objets. Les pages sont rendues en Go avec `net/http` et `html/template`. La recherche, les filtres, la pagination et les favoris fonctionnent côté serveur, sans JavaScript ni bibliothèque externe.

## Installation et lancement

Go 1.22 ou ultérieur et Git sont nécessaires. Le premier chargement de chaque collection nécessite un accès Internet. Lance les commandes depuis le dossier parent du projet.

```sh
git clone https://github.com/BoWhite50/DataDex.git
cd DataDex
go run .
```

Ouvre [DataDex](http://localhost:8080). Le serveur lit les templates, les fichiers statiques et les favoris depuis la racine du dépôt. Arrête-le avec Ctrl+C.

## API

L’application interroge [Smash Ultimate API](https://smash-ultimate-api.vercel.app/beta/redoc) avec des requêtes GET et décode les réponses JSON. L’URL de base est `https://smash-ultimate-api.vercel.app/beta`.

| Endpoint | Données utilisées |
|---|---|
| `/roster-slots` | Nom, identifiant textuel (slug), série, disponibilité, autres jeux et images des personnages |
| `/stages` | Identifiant, nom, série, disponibilité, autres jeux et image des arènes |
| `/items` | Identifiant, nom, série, types, poids et image des objets |

Les appels demandent des lots de 100 ressources. Pour les arènes, le client parcourt les pages de l’API jusqu’à un lot vide. Les paramètres de navigation du site ne sont jamais envoyés à l’API.

Le serveur conserve chaque collection en mémoire après son premier chargement réussi. Un redémarrage renouvelle le cache. En cas d’échec, la page concernée renvoie une erreur HTTP 502 et la prochaine requête réessaie. Les autres collections restent accessibles.

## Routes

| Méthode | URL | Fonction |
|---|---|---|
| GET | `/` | Accueil, personnages et résultats de recherche |
| GET | `/stages` | Catalogue et recherche d’arènes |
| GET | `/items` | Catalogue et recherche d’objets |
| GET | `/fighter?slug=link` | Fiche d’un personnage |
| GET | `/stage?id=1` | Fiche d’une arène |
| GET | `/item?id=1` | Fiche d’un objet |
| GET | `/favorites` | Liste commune des favoris |
| POST | `/favorites/toggle` | Ajout ou retrait par clé, puis retour à la page d’origine |
| GET | `/about` | Présentation du site et questions fréquentes |
| GET | `/static/...` | Feuilles de style et ressources statiques |

Une fiche absente ou une adresse inconnue renvoie une erreur 404. Une erreur de lecture ou d’écriture des favoris renvoie une erreur 500.

## Utilisation

- **Recherche** — `q` cherche une partie du nom ou de la série, sans distinction entre majuscules et minuscules. Par exemple, [chercher Zelda](http://localhost:8080/?q=zelda) permet de retrouver Link par sa série.
- **Filtres cumulables** — Les personnages et les arènes utilisent `serie`, `disponibilite` et `jeu`. Les objets utilisent `serie`, `type` et `poids` (`lourd` ou `non-lourd`).
- **Pagination** — Le serveur découpe les résultats filtrés en pages de 10, 20 ou 30 éléments. Les paramètres `page` et `par-page` valent 1 et 10 par défaut.
- **Favoris** — Une étoile ajoute ou retire une ressource. Le formulaire transmet `key` (par exemple `item:1` ou `stage:1`) et `return` pour retrouver les filtres et la page. La liste est commune à tous les visiteurs et persiste dans `data/favorites.json`. Le serveur doit pouvoir écrire dans `data/`.

## Organisation et vérification

- `main.go` déclare les routes et prépare les données des pages.
- `api/` et `models/` gèrent les appels HTTP, le cache et les structures JSON.
- `services/` regroupe la recherche des personnages, leurs filtres, les fiches et le stockage des favoris.
- `handlers/`, `templates/` et `static/` assurent le rendu des pages et des erreurs.

Depuis la racine du dépôt, lance les vérifications suivantes.

```sh
go build ./...
go test ./...
go vet ./...
```

## Équipe

- Yannis — API, modèles, services, favoris et erreurs.
- Andy — Templates, CSS, routes et pagination.
