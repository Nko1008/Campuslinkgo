# CampusLink

CampusLink est une application web de services destinée à faciliter la vie sur un campus. Elle rassemble dans une interface unique des informations pratiques sur les locaux, les équipements, les incidents, les transports, la météo et les restaurants à proximité.

L'interface adopte un thème sombre avec des accents néon. Le projet est développé en Go pour le serveur et utilise HTML/CSS pour les pages web.

## Fonctionnalités

- **Tableau de bord** : page d'accueil et accès rapide aux différentes rubriques du campus.
- **Salles** : consultation des informations relatives aux salles.
- **Équipements** : consultation des équipements du campus.
- **Incidents** : consultation des incidents, affichage d'une fiche détaillée et accès au formulaire de déclaration.
- **Vie du campus** : informations sur les services et lieux situés autour du campus.
- **Restaurants** : recherche de restaurants par ville, filtrage par nom et type de cuisine, tri par distance ou par nom, pagination et répartition des cuisines.
- **Transports** : recherche de transports et d'arrêts proches, consultation des horaires et affichage des informations sur les lignes et les perturbations.
- **Météo** : conditions météorologiques actuelles et prévisions sur cinq jours pour Nanterre.
- **À propos** : présentation du projet.
- **Page d'erreur** : page personnalisée lorsque la ressource demandée est introuvable.

## Technologies utilisées

- **Go** : serveur HTTP, récupération et traitement des données, gestion des routes et des modèles HTML.
- **HTML5** : structure des pages.
- **CSS3** : mise en forme et identité visuelle.
- **API Île-de-France Mobilités (PRIM / Navitia)** : données relatives aux transports.
- **Open-Meteo** : données météorologiques et prévisions.
- **OpenStreetMap / Overpass API** : recherche de restaurants et de lieux à proximité.
- **Nominatim** : recherche des coordonnées géographiques d'une ville pour les recherches de restaurants.

## Prérequis

- Go installé sur la machine. La version déclarée dans `go.mod` est Go **1.27.1**.
- Une clé d'accès à l'API PRIM d'Île-de-France Mobilités pour utiliser les fonctionnalités de transport.
- Une connexion Internet pour interroger les services externes.

## Installation

1. Télécharger ou cloner le dépôt GitHub.
2. Ouvrir un terminal dans le dossier du projet, à l'emplacement du fichier `go.mod`.
3. Configurer la clé API des transports dans une variable d'environnement nommée `PRIM_API_KEY`.

### Configuration de la clé API

Sous **Windows PowerShell** :

```powershell
$env:PRIM_API_KEY="VOTRE_CLE_API"
```

Sous **Linux / macOS** :

```bash
export PRIM_API_KEY="VOTRE_CLE_API"
```

Remplacez `VOTRE_CLE_API` par votre propre clé. Ne publiez pas cette clé dans le dépôt GitHub et ne l'inscrivez pas directement dans le code source.

## Lancement du projet

Depuis le dossier qui contient `main.go` et `go.mod`, exécuter :

```bash
go run .
```

Lorsque le serveur démarre correctement, le terminal indique l'adresse suivante :

```text
http://localhost:8080
```

Ouvrir cette adresse dans un navigateur pour accéder au tableau de bord CampusLink.

Pour arrêter le serveur, utiliser `Ctrl + C` dans le terminal.

## Routes principales

| Adresse | Description |
|---|---|
| `/` | Tableau de bord |
| `/index.html` | Tableau de bord |
| `/salles.html` | Salles |
| `/equipements.html` | Équipements |
| `/incidents.html` | Liste des incidents |
| `/incident-detail.html` | Détail d'un incident |
| `/declarer-incident.html` | Déclaration d'un incident |
| `/vie-alentour.html` | Vie du campus |
| `/apropos.html` | À propos |
| `/erreur.html` | Page d'erreur personnalisée |
| `/transports.html` | Recherche et consultation des transports |
| `/meteo.html` | Météo et prévisions |
| `/restaurants` ou `/restaurants.html` | Recherche de restaurants |

### Routes de données des transports

| Route | Description |
|---|---|
| `/api/transports/proximite` | Récupération des arrêts et informations de transport à proximité du campus |
| `/api/transports/horaires` | Récupération des horaires de transport |

La page des transports accepte notamment des paramètres de recherche et de filtrage : `q`, `arret`, `ligne`, `bloc`, `mode`, `distance`, `tri`, `par` et `page`.

### Paramètres de recherche des restaurants

La page `/restaurants` accepte notamment les paramètres suivants :

- `ville` : ville dans laquelle effectuer la recherche ;
- `nom` : filtre sur le nom du restaurant ;
- `cuisine` : filtre sur le type de cuisine ;
- `rayon` : rayon de recherche en mètres ;
- `tri` : tri par distance ou par nom ;
- `page` : numéro de page des résultats.

Exemple :

```text
http://localhost:8080/restaurants?ville=Nanterre&rayon=1500&tri=distance
```

## Organisation des fichiers

```text
CampusLink/
├── data/
│   └── proximite.json          # Données locales de secours pour les transports
├── apropos.html                # Présentation du projet
├── declarer-incident.html      # Formulaire de déclaration d'incident
├── equipements.html            # Page des équipements
├── erreur.html                 # Page d'erreur personnalisée
├── incident-detail.html        # Détail d'un incident
├── incidents.html              # Liste des incidents
├── index.html                  # Tableau de bord
├── meteo.go                    # Récupération et préparation des données météo
├── meteo.html                  # Page météo
├── restaurants.go              # Recherche et traitement des restaurants
├── restaurants.css             # Styles propres à la page restaurants
├── restaurants.html            # Affichage des restaurants
├── restaurants_handler.go      # Gestionnaire HTTP de la page restaurants
├── restaurants_test.go         # Tests du module restaurants
├── salles.html                 # Page des salles
├── secours.go                  # Gestion des données de secours
├── style.css                   # Feuille de style principale
├── transport.go                # Gestion des données et pages de transport
├── transports.html             # Page des transports
├── vie-alentour.html           # Page de la vie autour du campus
├── main.go                     # Point d'entrée et serveur HTTP
├── go.mod                      # Déclaration du module Go
└── export.json                 # Fichier de données utilisé par les tests
```

## Tests

Pour exécuter les tests Go du projet :

```bash
go test ./...
```

Pour obtenir davantage de détails sur l'exécution :

```bash
go test -v ./...
```

## Données et services externes

Certaines fonctionnalités nécessitent une connexion Internet et dépendent de la disponibilité des API externes. En particulier, les transports utilisent la clé `PRIM_API_KEY`. Le projet contient également un fichier local `data/proximite.json` utilisé comme données de secours pour les transports lorsque la récupération distante échoue.

Les données météo sont récupérées auprès d'Open-Meteo. Les recherches de restaurants s'appuient sur les services OpenStreetMap, notamment Overpass et Nominatim.

## Équipe et contribution

CampusLink est un projet réalisé dans un cadre de travail en équipe. Pour contribuer :

1. Récupérer la dernière version du dépôt GitHub avant de commencer.
2. Éviter de remplacer des fichiers déjà modifiés par d'autres membres.
3. Lors de l'envoi des modifications, ne pousser que les nouveaux fichiers ou les fichiers réellement modifiés et validés.
4. Ne pas envoyer une ancienne copie complète du dossier du projet, afin d'éviter d'écraser les versions plus récentes présentes sur GitHub.

---

**CampusLink — Toutes les informations utiles au campus, au même endroit.**
