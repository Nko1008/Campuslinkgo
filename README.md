
# CampusLink — Explorer FR05

## Présentation du projet

CampusLink est une application web de services destinée à faciliter la vie sur un campus.

Elle rassemble dans une interface unique des informations pratiques sur les locaux, les équipements, les incidents, les transports, la météo et les restaurants à proximité.

### Public visé

- Les étudiants.
- Les enseignants.
- Le personnel du campus.
- Les visiteurs souhaitant découvrir les services disponibles.

L'interface adopte un thème sombre avec des accents néon. Le projet est développé en Go pour le serveur et utilise HTML/CSS pour les pages web.

## Fonctionnalités

### Fonctionnalités du socle

- **Tableau de bord** : page d'accueil et accès rapide aux différentes rubriques du campus.
- **Salles** : consultation des informations relatives aux salles.
- **Équipements** : consultation des équipements du campus.
- **Incidents** : consultation des incidents, affichage d'une fiche détaillée et accès au formulaire de déclaration.
- **Vie du campus** : découverte des services disponibles autour du campus.
- **Restaurants** : recherche de restaurants dans les villes françaises, filtrage, tri, pagination et consultation d'une fiche détaillée.
- **Transports** : recherche des arrêts, consultation des horaires, des lignes et des perturbations.
- **Météo** : conditions météorologiques actuelles et prévisions sur cinq jours pour Nanterre.
- **À propos** : présentation du projet et des choix techniques.
- **Page d'erreur** : page personnalisée lorsque la ressource demandée est introuvable.
- **Graphiques SVG** : représentation des données calculées côté serveur.
- **Gestion des erreurs HTTP** : validation des paramètres et gestion des erreurs 400, 404 et 502.

### Fonctionnalités du module Restaurants

- Recherche par ville.
- Recherche par nom sans distinction de majuscules et minuscules.
- Filtrage par type de cuisine.
- Rayon de recherche compris entre 500 et 10 000 mètres.
- Tri alphabétique ou par distance.
- Pagination de 10 restaurants par page.
- Conservation des paramètres lors de la pagination.
- Graphique SVG représentant les huit cuisines les plus fréquentes.
- Consultation de la fiche détaillée d'un restaurant.
- Affichage des informations disponibles : adresse, cuisine, horaires, téléphone et site web.
- Gestion des paramètres invalides.
- Gestion des villes et restaurants inexistants.
- Gestion de l'indisponibilité des API.

### Fonctionnalités du niveau +

- Cache des recherches de restaurants pendant 10 minutes.
- Utilisation d'un serveur Overpass de secours.
- Utilisation de deux API complémentaires pour les restaurants : Nominatim et Overpass.
- Données locales de secours pour les transports.
- Cache des données de transport.

Ces fonctionnalités sont distinguées du socle obligatoire.

## Technologies utilisées

- **Go** : serveur HTTP, récupération et traitement des données.
- **html/template** : génération dynamique des pages HTML.
- **JSON** : format des données échangées avec les API.
- **HTML5** : structure des pages.
- **CSS3** : mise en forme et identité visuelle.
- **SVG** : représentation graphique des données.
- **Git et GitHub** : gestion des versions et travail collaboratif.

Le traitement des données, la recherche, les filtres, le tri et la pagination sont réalisés côté serveur en Go.

## Prérequis

- Git.
- Go installé dans une version compatible avec celle déclarée dans `go.mod`.
- Une connexion Internet pour interroger les API externes.
- Une clé PRIM d'Île-de-France Mobilités pour utiliser les fonctionnalités de transport.

Les services Restaurants et Météo ne nécessitent pas de clé API.

## Installation depuis un clone propre

Cloner le dépôt GitHub :

```bash
git clone https://github.com/Nko1008/Campuslinkgo.git
```

Accéder au dossier contenant le programme Go :

```bash
cd Campuslinkgo/CampusLink
```

Vérifier la version de Go :

```bash
go version
```

### Configuration de la clé API des transports

Sous Windows PowerShell :

```powershell
$env:PRIM_API_KEY="VOTRE_CLE_API"
```

Sous Linux ou macOS :

```bash
export PRIM_API_KEY="VOTRE_CLE_API"
```

Remplacer `VOTRE_CLE_API` par sa propre clé.

La clé ne doit jamais être inscrite directement dans le code source ni publiée sur GitHub.

## Lancement du projet

Depuis le dossier contenant `main.go` et `go.mod` :

```bash
go run .
```

Lorsque le serveur démarre correctement, ouvrir dans un navigateur :

```text
http://localhost:8080
```

Pour arrêter le serveur, utiliser `Ctrl + C` dans le terminal.

## Routes locales

| Route | Description |
|---|---|
| `/` | Tableau de bord |
| `/index.html` | Tableau de bord |
| `/salles.html` | Consultation des salles |
| `/equipements.html` | Consultation des équipements |
| `/incidents.html` | Liste des incidents |
| `/incident-detail.html` | Fiche détaillée d'un incident |
| `/declarer-incident.html` | Déclaration d'un incident |
| `/vie-alentour.html` | Vie du campus |
| `/apropos.html` | Présentation du projet |
| `/erreur.html` | Page d'erreur personnalisée |
| `/transports.html` | Recherche et consultation des transports |
| `/meteo.html` | Météo et prévisions |
| `/restaurants` | Catalogue des restaurants |
| `/restaurants.html` | Autre accès au catalogue des restaurants |
| `/restaurant-detail` | Fiche détaillée d'un restaurant |

### Routes de données des transports

| Route | Paramètres | Description |
|---|---|---|
| `/api/transports/proximite` | Aucun obligatoire | Arrêts et transports proches du campus |
| `/api/transports/horaires` | `id` | Horaires associés à un arrêt |

### Paramètres de la page Transports

| Paramètre | Description |
|---|---|
| `q` | Recherche textuelle |
| `arret` | Identifiant de l'arrêt |
| `ligne` | Ligne sélectionnée |
| `bloc` | Bloc d'informations à afficher |
| `mode` | Mode de transport |
| `distance` | Distance maximale |
| `tri` | Ordre de tri |
| `par` | Nombre de résultats par page |
| `page` | Numéro de page |

### Paramètres du catalogue Restaurants

| Paramètre | Description | Valeur par défaut |
|---|---|---|
| `ville` | Ville recherchée | Aucun |
| `nom` | Nom du restaurant | Aucun |
| `cuisine` | Type de cuisine | Toutes |
| `rayon` | Rayon entre 500 et 10000 mètres | 1500 |
| `tri` | `distance` ou `nom` | distance |
| `page` | Entier positif | 1 |

Exemple de recherche :

```text
http://localhost:8080/restaurants?ville=Paris&rayon=1500&tri=distance
```

Exemple avec un filtre :

```text
http://localhost:8080/restaurants?ville=Paris&rayon=1500&cuisine=italian
```

### Paramètres de la fiche détaillée

Route :

```text
/restaurant-detail
```

| Paramètre | Description |
|---|---|
| `type` | Type d'objet OpenStreetMap : node, way ou relation |
| `id` | Identifiant numérique positif de l'objet |

Exemple :

```text
http://localhost:8080/restaurant-detail?type=node&id=247439841
```

Les informations affichées dépendent des données disponibles dans OpenStreetMap.

## API externes utilisées

### 1. Nominatim

Service de géocodage utilisant les données OpenStreetMap.

Adresse principale :

```text
https://nominatim.openstreetmap.org
```

| Méthode | Route | Utilisation |
|---|---|---|
| GET | `/search` | Conversion du nom d'une ville en coordonnées géographiques |
| GET | `/lookup` | Récupération des informations détaillées d'un restaurant |

Documentation :

https://nominatim.org/release-docs/latest/api/Overview/

### 2. Overpass API

Service permettant d'interroger les données OpenStreetMap.

| Méthode | Route | Utilisation |
|---|---|---|
| POST | `/api/interpreter` | Récupération des restaurants autour des coordonnées recherchées |

La recherche utilise les coordonnées obtenues auprès de Nominatim.

Le programme dispose également d'un serveur Overpass de secours.

Documentation :

https://wiki.openstreetmap.org/wiki/Overpass_API

Source des données :

https://www.openstreetmap.org/copyright

Données OpenStreetMap sous licence ODbL.

### 3. Île-de-France Mobilités — PRIM / Navitia

Adresse de base :

```text
https://prim.iledefrance-mobilites.fr/marketplace/v2/navitia
```

| Méthode | Route | Utilisation |
|---|---|---|
| GET | `/coverage/fr-idf/coords/{coordonnees}/places_nearby` | Recherche des arrêts proches |
| GET | `/stop_areas/{id}/lines` | Consultation des lignes |
| GET | `/stop_areas/{id}/departures` | Consultation des prochains départs |
| GET | `/line_reports/line_reports` | Consultation des perturbations |

Une clé API est nécessaire.

Source :

https://prim.iledefrance-mobilites.fr/

### 4. Open-Meteo

Adresse principale :

```text
https://api.open-meteo.com
```

| Méthode | Route | Utilisation |
|---|---|---|
| GET | `/v1/forecast` | Conditions météorologiques et prévisions |

Source et documentation :

https://open-meteo.com/

## Gestion des erreurs

| Code HTTP | Signification | Exemple |
|---|---|---|
| 200 | Requête réussie | Recherche valide |
| 400 | Paramètre invalide | Rayon incorrect |
| 404 | Ressource introuvable | Ville ou restaurant inexistant |
| 405 | Méthode non autorisée | Méthode POST sur le catalogue |
| 502 | Service externe indisponible | API Nominatim inaccessible |
| 500 | Erreur interne | Impossible de charger un template |

Une recherche valide ne retournant aucun restaurant conserve le code HTTP 200.

Les appels aux API disposent de délais d'attente afin de limiter les blocages du serveur.

## Sécurité et validation des entrées

- Validation des paramètres de recherche.
- Contrôle des valeurs numériques.
- Contrôle des types et identifiants OpenStreetMap.
- Refus des paramètres de recherche inconnus.
- Refus des paramètres fournis plusieurs fois.
- Utilisation de `html/template` pour l'affichage.
- Conservation de la clé PRIM dans une variable d'environnement.
- Absence de collecte volontaire de données personnelles des visiteurs dans le module Restaurants.

## Organisation des fichiers

```text
Campuslinkgo/
├── README.md
└── CampusLink/
    ├── data/
    │   └── proximite.json
    ├── apropos.html
    ├── declarer-incident.html
    ├── equipements.html
    ├── erreur.html
    ├── incident-detail.html
    ├── incidents.html
    ├── index.html
    ├── main.go
    ├── go.mod
    ├── meteo.go
    ├── meteo.html
    ├── restaurants.go
    ├── restaurants.css
    ├── restaurants.html
    ├── restaurant-detail.html
    ├── restaurants_handler.go
    ├── restaurants_test.go
    ├── salles.html
    ├── secours.go
    ├── style.css
    ├── transport.go
    ├── transports.html
    ├── vie-alentour.html
    └── export.json
```

### Rôle des fichiers du module Restaurants

| Fichier | Rôle |
|---|---|
| `restaurants.go` | Appels API et traitement des données |
| `restaurants_handler.go` | Gestion des requêtes HTTP, du cache et des templates |
| `restaurants.html` | Catalogue des restaurants |
| `restaurant-detail.html` | Fiche détaillée |
| `restaurants.css` | Mise en forme du catalogue et de la fiche |
| `restaurants_test.go` | Tests automatisés |
| `export.json` | Données locales utilisées par les tests |

## Tests automatisés

Depuis le dossier CampusLink :

```bash
go test ./...
```

Pour afficher le détail des tests :

```bash
go test -v ./...
```

Pour détecter les problèmes de concurrence :

```bash
go test -race ./...
```

Sous macOS et Linux, pour exécuter les tests sans les appels directs facultatifs aux API Restaurants :

```bash
TEST_NOMINATIM=0 TEST_OVERPASS=0 TEST_RESTAURANTS_VILLE=0 go test -race -count=1 ./...
```

Résultat obtenu le 7 décembre 2026 :

```text
ok      campuslink      2.876s
```

Aucune erreur de concurrence n'a été signalée lors de cette exécution.

## Scénario de validation

Les résultats ci-dessous correspondent aux vérifications effectuées pendant le développement.

Les données des API peuvent évoluer. Le nombre de restaurants observé n'est donc pas garanti lors d'une nouvelle recherche.

| N° | Requête ou action | Situation | Résultat attendu | Résultat obtenu |
|---|---|---|---|---|
| 1 | `/restaurants` | Accès au catalogue | Formulaire affiché | Formulaire affiché |
| 2 | `/restaurants?ville=Paris&rayon=1500` | Recherche valide | HTTP 200 et liste | 1480 restaurants observés |
| 3 | Cliquer sur Suivant | Pagination | Page 2 et paramètres conservés | Validé |
| 4 | Consulter le graphique SVG | Statistiques | Répartition des cuisines | Graphique affiché |
| 5 | Cliquer sur Voir le détail | Restaurant existant | Fiche détaillée | Fiche du Café Leone affichée |
| 6 | `/restaurants?ville=Paris&rayon=abc` | Rayon non numérique | HTTP 400 | HTTP 400 confirmé |
| 7 | `/restaurants?ville=Paris&rayon=15000` | Rayon hors limites | HTTP 400 | HTTP 400 |
| 8 | `/restaurants?ville=Paris&page=-1` | Page négative | HTTP 400 | HTTP 400 |
| 9 | `/restaurants?ville=Paris&tri=prix` | Tri inconnu | HTTP 400 | HTTP 400 |
| 10 | `/restaurants?ville=Paris&cuisine=inconnue` | Cuisine invalide | HTTP 400 | HTTP 400 |
| 11 | `/restaurants?ville=VilleInexistanteXYZ123&rayon=1500` | Ville inexistante | HTTP 404 | HTTP 404 confirmé |
| 12 | `/restaurant-detail?type=node&id=abc` | Identifiant invalide | HTTP 400 | HTTP 400 |
| 13 | `/restaurant-detail?type=node&id=999999999999` | Restaurant inexistant | HTTP 404 | HTTP 404 |
| 14 | Fiche restaurant avec Nominatim inaccessible | API coupée | HTTP 502 | HTTP 502 |
| 15 | `/restaurants?ville=Paris&nom=RestaurantXYZ987654` | Aucun résultat | HTTP 200 et message adapté | HTTP 200 confirmé |
| 16 | `/adresse-inconnue` | Route inexistante | HTTP 404 | HTTP 404 confirmé |
| 17 | Recherche de restaurants avec Nominatim inaccessible | API coupée | HTTP 502 | HTTP 502 confirmé |
| 18 | `go test -race -count=1 ./...` avec tests directs désactivés | Tests automatisés | Réussite | Réussi en 2.876 s |

### Simulation d'une API Restaurants indisponible

Arrêter le serveur avec `Ctrl + C`.

Sous macOS ou Linux :

```bash
NOMINATIM_URL="http://127.0.0.1:1/search" go run .
```

Tester ensuite une recherche de ville non présente dans le cache ou une fiche détaillée existante.

Le serveur doit afficher un message d'erreur adapté et rester opérationnel.

Après le test, arrêter le serveur puis le relancer normalement :

```bash
go run .
```

## Équipe et répartition du travail

CampusLink est un projet réalisé dans un cadre de travail en équipe.

| Membre | Contributions |
|---|---|
| Pseudo du responsable Restaurants à compléter | API Nominatim et Overpass, structures Go, recherche, filtres, tri, pagination, graphique SVG, fiche détaillée, cache, gestion des erreurs, tests et intégration HTML/CSS |
| Membre responsable Transports à compléter | API PRIM, recherche des transports, horaires, lignes, perturbations et données de secours |
| Membre responsable Météo à compléter | API Open-Meteo, traitement des données et affichage des prévisions |

La répartition exacte des autres pages et des tâches communes doit être confirmée par l'équipe.

## Utilisation de l'intelligence artificielle

L'intelligence artificielle, notamment ChatGPT, a été utilisée comme outil d'accompagnement pédagogique pour le module Restaurants.

### Assistance demandée

- Compréhension des API REST.
- Décodage des réponses JSON en Go.
- Construction des requêtes HTTP.
- Explication du fonctionnement des structures et fonctions Go.
- Proposition et correction de code.
- Mise en place des mécanismes de cache.
- Gestion des erreurs HTTP.
- Création et amélioration des tests.
- Intégration des templates HTML et CSS.
- Vérification des exigences du sujet.
- Assistance à la rédaction du README.

### Vérifications réalisées

- Exécution du programme dans VS Code et le terminal.
- Exécution des tests automatisés.
- Vérification des problèmes de concurrence avec `go test -race`.
- Tests des routes avec la commande `curl`.
- Vérification de l'affichage dans le navigateur.
- Vérification de la pagination.
- Consultation des fiches détaillées.
- Simulation de l'indisponibilité de Nominatim.

Les résultats ont été contrôlés lors des essais sur le projet.

L'utilisation éventuelle de l'IA par les autres membres doit être complétée par chacun.

## Travail collaboratif

Pour contribuer au projet :

1. Récupérer la dernière version du dépôt GitHub avant de commencer.
2. Travailler sur une branche dédiée à la fonctionnalité.
3. Éviter de remplacer les fichiers modifiés par les autres membres.
4. Effectuer des commits courts et explicites.
5. Vérifier les modifications avant leur fusion.
6. Ne pas publier de clés API ni de fichiers exécutables.
7. Ne pas envoyer une ancienne copie complète du projet afin d'éviter d'écraser les versions récentes.

## Sources des données

- OpenStreetMap : https://www.openstreetmap.org/
- Nominatim : https://nominatim.org/
- Overpass API : https://wiki.openstreetmap.org/wiki/Overpass_API
- Île-de-France Mobilités : https://prim.iledefrance-mobilites.fr/
- Open-Meteo : https://open-meteo.com/

---

**CampusLink — Toutes les informations utiles au campus, au même endroit.**
