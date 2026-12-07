package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// --- restaurants.go ---

const adresseOverpass = "https://overpass-api.de/api/interpreter"

var adresseNominatim = lireAdresseNominatim()

var mutexNominatim sync.Mutex
var derniereRequeteNominatim time.Time
var cacheNominatim = make(map[string]CoordonneesVille)
var mutexCacheNominatim sync.Mutex
var mutexGeocodage sync.Mutex

const requeteOverpass = `
[out:json][timeout:25];
nwr["amenity"="restaurant"]["name"](around:1500,48.8566,2.3522);
out center;
`

type TagsRestaurant struct {
	Nom              string `json:"name"`
	Cuisine          string `json:"cuisine"`
	Horaires         string `json:"opening_hours"`
	NumeroRue        string `json:"addr:housenumber"`
	Rue              string `json:"addr:street"`
	CodePostal       string `json:"addr:postcode"`
	Ville            string `json:"addr:city"`
	Telephone        string `json:"phone"`
	TelephoneContact string `json:"contact:phone"`
	SiteWeb          string `json:"website"`
	SiteWebContact   string `json:"contact:website"`
}

type CentreRestaurant struct {
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lon"`
}

type Restaurant struct {
	Type           string            `json:"type"`
	ID             int64             `json:"id"`
	Latitude       float64           `json:"lat"`
	Longitude      float64           `json:"lon"`
	Centre         *CentreRestaurant `json:"center"`
	Tags           TagsRestaurant    `json:"tags"`
	DistanceMetres *float64          `json:"-"`
}

type ResultatNominatim struct {
	Latitude  string `json:"lat"`
	Longitude string `json:"lon"`
	Nom       string `json:"display_name"`
}

type CoordonneesVille struct {
	Latitude  float64
	Longitude float64
}

type ReponseRestaurants struct {
	Elements []Restaurant `json:"elements"`
}

func lireAdresseNominatim() string {
	adresse := strings.TrimSpace(os.Getenv("NOMINATIM_URL"))

	if adresse != "" {
		return adresse
	}

	return "https://nominatim.openstreetmap.org/search"
}

func decoderRestaurants(donnees []byte, resultat *ReponseRestaurants) error {
	return json.Unmarshal(donnees, resultat)
}

func interrogerOverpass(latitude, longitude float64, rayonMetres int) (*http.Response, error) {
	return interrogerOverpassSurServeur(adresseOverpass, construireRequeteOverpass(latitude, longitude, rayonMetres), 45*time.Second, "CampusLink-Restaurants/1.0")
}

func interrogerOverpassSurServeur(adresse, requeteQL string, delai time.Duration, agent string) (*http.Response, error) {
	formulaire := url.Values{}
	formulaire.Set("data", requeteQL)

	requete, err := http.NewRequest(http.MethodPost, adresse, strings.NewReader(formulaire.Encode()))
	if err != nil {
		return nil, err
	}
	requete.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	requete.Header.Set("User-Agent", agent)

	clientOverpass := &http.Client{Timeout: delai}
	return clientOverpass.Do(requete)
}

func reponseOverpassValide(reponse *http.Response) bool {
	return reponse != nil && reponse.StatusCode == http.StatusOK
}

func recupererRestaurantsOverpass() (ReponseRestaurants, error) {
	return recupererRestaurantsParCoordonnees(48.8566, 2.3522, 1500)
}

func recupererRestaurantsParCoordonnees(latitude, longitude float64, rayonMetres int) (ReponseRestaurants, error) {
	var resultat ReponseRestaurants

	reponse, err := interrogerOverpass(latitude, longitude, rayonMetres)

	if err != nil {
		return resultat, err
	}

	defer reponse.Body.Close()

	if !reponseOverpassValide(reponse) {
		return resultat, fmt.Errorf(
			"Overpass a renvoyé le code HTTP %d",
			reponse.StatusCode,
		)
	}

	err = json.NewDecoder(reponse.Body).Decode(&resultat)

	if err != nil {
		return resultat, err
	}

	calculerDistancesRestaurants(resultat.Elements, latitude, longitude)
	return resultat, nil
}

func construireRequeteOverpass(latitude, longitude float64, rayonMetres int) string {
	return fmt.Sprintf(`
[out:json][timeout:25];
nwr["amenity"="restaurant"]["name"](around:%d,%.6f,%.6f);
out center;
`, rayonMetres, latitude, longitude)
}

func construireURLNominatim(ville string) string {
	parametres := url.Values{}

	parametres.Set("city", ville)
	parametres.Set("countrycodes", "fr")
	parametres.Set("format", "json")
	parametres.Set("limit", "1")

	return adresseNominatim + "?" + parametres.Encode()
}

func calculerAttenteNominatim(tempsEcoule time.Duration) time.Duration {
	if tempsEcoule < time.Second {
		return time.Second - tempsEcoule
	}

	return 0
}

func interrogerNominatim(ville string) (*http.Response, error) {
	return interrogerURLNominatim(construireURLNominatim(ville))
}

// Les routes search et lookup partagent la meme limitation de frequence.
func interrogerURLNominatim(adresse string) (*http.Response, error) {
	mutexNominatim.Lock()
	defer mutexNominatim.Unlock()

	requete, err := http.NewRequest(
		http.MethodGet,
		adresse,
		nil,
	)

	if err != nil {
		return nil, err
	}

	requete.Header.Set(
		"User-Agent",
		"CampusLink-Restaurants/1.0",
	)

	requete.Header.Set("Accept", "application/json")

	clientNominatim := &http.Client{
		Timeout: 15 * time.Second,
	}

	tempsEcoule := time.Since(derniereRequeteNominatim)

	time.Sleep(calculerAttenteNominatim(tempsEcoule))

	derniereRequeteNominatim = time.Now()

	return clientNominatim.Do(requete)
}

func reponseNominatimValide(reponse *http.Response) bool {
	return reponse != nil && reponse.StatusCode == http.StatusOK
}

func decoderNominatim(donnees []byte, resultat *[]ResultatNominatim) error {
	return json.Unmarshal(donnees, resultat)
}

func villeTrouvee(resultat []ResultatNominatim) bool {
	return len(resultat) > 0
}

func convertirCoordonnees(resultat ResultatNominatim) (float64, float64, error) {
	latitude, err := strconv.ParseFloat(resultat.Latitude, 64)

	if err != nil {
		return 0, 0, err
	}

	longitude, err := strconv.ParseFloat(resultat.Longitude, 64)

	if err != nil {
		return 0, 0, err
	}

	if !(latitude >= -90 && latitude <= 90 &&
		longitude >= -180 && longitude <= 180) {
		return 0, 0, fmt.Errorf("Coordonnées géographiques invalides")
	}

	return latitude, longitude, nil
}

func normaliserVille(ville string) string {
	return strings.ToLower(strings.TrimSpace(ville))
}

func lireCacheNominatim(ville string) (CoordonneesVille, bool) {
	cle := normaliserVille(ville)

	mutexCacheNominatim.Lock()
	defer mutexCacheNominatim.Unlock()

	coordonnees, existe := cacheNominatim[cle]

	return coordonnees, existe
}

func enregistrerCacheNominatim(ville string, latitude, longitude float64) {
	cle := normaliserVille(ville)

	mutexCacheNominatim.Lock()
	defer mutexCacheNominatim.Unlock()

	cacheNominatim[cle] = CoordonneesVille{
		Latitude:  latitude,
		Longitude: longitude,
	}
}

// Erreur identifiable par le gestionnaire HTTP, distincte d’une panne API.
var errVilleIntrouvable = errors.New("Ville introuvable")

func geocoderVille(ville string) (float64, float64, error) {
	ville = strings.TrimSpace(ville)

	if ville == "" {
		return 0, 0, fmt.Errorf("Le nom de la ville est vide")
	}

	coordonnees, existe := lireCacheNominatim(ville)

	if existe {
		return coordonnees.Latitude, coordonnees.Longitude, nil
	}

	mutexGeocodage.Lock()
	defer mutexGeocodage.Unlock()

	coordonnees, existe = lireCacheNominatim(ville)

	if existe {
		return coordonnees.Latitude, coordonnees.Longitude, nil
	}

	reponse, err := interrogerNominatim(ville)

	if err != nil {
		return 0, 0, err
	}

	if reponse == nil {
		return 0, 0, fmt.Errorf("Aucune réponse de Nominatim")
	}

	defer reponse.Body.Close()

	if !reponseNominatimValide(reponse) {
		return 0, 0, fmt.Errorf(
			"Nominatim a renvoyé le code HTTP %d",
			reponse.StatusCode,
		)
	}

	donnees, err := io.ReadAll(reponse.Body)

	if err != nil {
		return 0, 0, err
	}

	var resultat []ResultatNominatim

	err = decoderNominatim(donnees, &resultat)

	if err != nil {
		return 0, 0, err
	}

	if resultat == nil {
		return 0, 0, fmt.Errorf("Réponse Nominatim invalide : liste absente")
	}

	if !villeTrouvee(resultat) {
		return 0, 0, fmt.Errorf("%w : %s", errVilleIntrouvable, ville)
	}

	latitude, longitude, err := convertirCoordonnees(resultat[0])

	if err != nil {
		return 0, 0, err
	}

	enregistrerCacheNominatim(ville, latitude, longitude)

	return latitude, longitude, nil
}

func recupererRestaurantsParVille(ville string, rayonMetres int) (ReponseRestaurants, error) {
	latitude, longitude, err := geocoderVille(ville)

	if err != nil {
		return ReponseRestaurants{}, err
	}

	return recupererRestaurantsParCoordonnees(latitude, longitude, rayonMetres)
}

func coordonneesRestaurant(restaurant Restaurant) (float64, float64) {
	if restaurant.Centre != nil {
		return restaurant.Centre.Latitude, restaurant.Centre.Longitude
	}

	return restaurant.Latitude, restaurant.Longitude
}

func coordonneesRestaurantValides(restaurant Restaurant) bool {
	latitude, longitude := coordonneesRestaurant(restaurant)

	if latitude == 0 && longitude == 0 {
		return false
	}

	return latitude >= -90 && latitude <= 90 &&
		longitude >= -180 && longitude <= 180
}

func adresseRestaurant(restaurant Restaurant) string {
	parties := []string{
		restaurant.Tags.NumeroRue,
		restaurant.Tags.Rue,
		restaurant.Tags.CodePostal,
		restaurant.Tags.Ville,
	}

	elements := []string{}

	for _, partie := range parties {
		partie = strings.TrimSpace(partie)

		if partie != "" {
			elements = append(elements, partie)
		}
	}

	return strings.Join(elements, " ")
}
func telephoneRestaurant(restaurant Restaurant) string {
	telephone := strings.TrimSpace(restaurant.Tags.Telephone)

	if telephone != "" {
		return telephone
	}

	return strings.TrimSpace(restaurant.Tags.TelephoneContact)
}

func siteWebRestaurant(restaurant Restaurant) string {
	site := strings.TrimSpace(restaurant.Tags.SiteWeb)

	if siteWebValide(site) {
		return site
	}

	site = strings.TrimSpace(restaurant.Tags.SiteWebContact)

	if siteWebValide(site) {
		return site
	}

	return ""
}

func siteWebValide(site string) bool {
	adresse, err := url.Parse(site)

	if err != nil {
		return false
	}

	return (adresse.Scheme == "http" ||
		adresse.Scheme == "https") &&
		adresse.Hostname() != "" &&
		adresse.User == nil
}

// --- restaurants_distance.go ---

const rayonTerreMetres = 6371000.0

func degresEnRadians(degres float64) float64 {
	return degres * math.Pi / 180
}

func distanceMetres(latitude1, longitude1, latitude2, longitude2 float64) float64 {
	latitude1Radians := degresEnRadians(latitude1)
	latitude2Radians := degresEnRadians(latitude2)

	differenceLatitude := latitude2Radians - latitude1Radians
	differenceLongitude := degresEnRadians(longitude2 - longitude1)

	premierTerme := math.Pow(math.Sin(differenceLatitude/2), 2)

	deuxiemeTerme := math.Cos(latitude1Radians) *
		math.Cos(latitude2Radians) *
		math.Pow(math.Sin(differenceLongitude/2), 2)

	a := premierTerme + deuxiemeTerme

	a = math.Max(0, math.Min(1, a))

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return rayonTerreMetres * c
}

func calculerDistanceRestaurant(restaurant *Restaurant, latitude, longitude float64) {
	if restaurant == nil {
		return
	}

	restaurant.DistanceMetres = nil

	if !coordonneesRestaurantValides(*restaurant) {
		return
	}

	latitudeRestaurant, longitudeRestaurant := coordonneesRestaurant(*restaurant)

	distance := distanceMetres(
		latitude, longitude,
		latitudeRestaurant, longitudeRestaurant,
	)

	restaurant.DistanceMetres = &distance
}
func calculerDistancesRestaurants(restaurants []Restaurant, latitude, longitude float64) {
	for i := range restaurants {
		calculerDistanceRestaurant(&restaurants[i], latitude, longitude)
	}
}

// --- restaurants_tri.go ---

func trierRestaurantsParDistance(restaurants []Restaurant) {
	sort.SliceStable(restaurants, func(i, j int) bool {
		distanceI := restaurants[i].DistanceMetres
		distanceJ := restaurants[j].DistanceMetres

		if distanceI == nil {
			return false
		}

		if distanceJ == nil {
			return true
		}

		return *distanceI < *distanceJ
	})
}
func trierRestaurantsParNom(restaurants []Restaurant) {
	sort.SliceStable(restaurants, func(i, j int) bool {
		nomI := strings.ToLower(restaurants[i].Tags.Nom)
		nomJ := strings.ToLower(restaurants[j].Tags.Nom)

		return nomI < nomJ
	})
}

// --- restaurants_filtres.go ---

func filtrerRestaurantsParNom(restaurants []Restaurant, nom string) []Restaurant {
	nom = strings.ToLower(strings.TrimSpace(nom))

	resultat := []Restaurant{}

	for _, restaurant := range restaurants {
		nomRestaurant := strings.ToLower(restaurant.Tags.Nom)

		if strings.Contains(nomRestaurant, nom) {
			resultat = append(resultat, restaurant)
		}
	}

	return resultat
}

func filtrerRestaurantsParCuisine(restaurants []Restaurant, cuisine string) []Restaurant {
	cuisine = strings.ToLower(strings.TrimSpace(cuisine))

	if cuisine == "" {
		return restaurants
	}

	resultat := []Restaurant{}

	for _, restaurant := range restaurants {
		cuisines := strings.Split(restaurant.Tags.Cuisine, ";")

		for _, valeur := range cuisines {
			valeur = strings.ToLower(strings.TrimSpace(valeur))

			if valeur == cuisine {
				resultat = append(resultat, restaurant)
				break
			}
		}
	}

	return resultat
}

func filtrerRestaurants(restaurants []Restaurant, nom, cuisine string) []Restaurant {
	resultat := filtrerRestaurantsParNom(restaurants, nom)

	resultat = filtrerRestaurantsParCuisine(resultat, cuisine)

	return resultat
}

// --- restaurants_pagination.go ---

const restaurantsParPage = 10

type PaginationRestaurants struct {
	Restaurants    []Restaurant
	PageActuelle   int
	TotalPages     int
	TotalResultats int
	PagePrecedente int
	PageSuivante   int
	APrecedente    bool
	ASuivante      bool
}

func paginerRestaurants(restaurants []Restaurant, page, taille int) PaginationRestaurants {
	if taille <= 0 {
		taille = restaurantsParPage
	}

	total := len(restaurants)

	totalPages := total / taille

	if total%taille != 0 {
		totalPages++
	}

	if totalPages == 0 {
		totalPages = 1
	}

	if page < 1 {
		page = 1
	}

	if page > totalPages {
		page = totalPages
	}

	debut := (page - 1) * taille

	fin := debut + taille

	if fin > total {
		fin = total
	}

	resultat := PaginationRestaurants{
		Restaurants:    restaurants[debut:fin],
		PageActuelle:   page,
		TotalPages:     totalPages,
		TotalResultats: total,
		APrecedente:    page > 1,
		ASuivante:      page < totalPages,
	}

	if resultat.APrecedente {
		resultat.PagePrecedente = page - 1
	}

	if resultat.ASuivante {
		resultat.PageSuivante = page + 1
	}

	return resultat
}

// --- restaurants_graphique.go ---

type BarreCuisine struct {
	Cuisine string
	Nombre  int
	Largeur int
	Y       int
	TexteY  int
}

type GraphiqueCuisines struct {
	Largeur int
	Hauteur int
	Barres  []BarreCuisine
}

func genererGraphiqueCuisines(restaurants []Restaurant) GraphiqueCuisines {
	compteurs := make(map[string]int)

	for _, restaurant := range restaurants {
		cuisines := strings.Split(
			restaurant.Tags.Cuisine,
			";",
		)

		cuisinesVues := make(map[string]bool)

		for _, cuisine := range cuisines {
			cuisine = strings.ToLower(
				strings.TrimSpace(cuisine),
			)

			if cuisine == "" || cuisinesVues[cuisine] {
				continue
			}

			compteurs[cuisine]++

			cuisinesVues[cuisine] = true
		}
	}

	barres := []BarreCuisine{}

	for cuisine, nombre := range compteurs {
		barres = append(barres, BarreCuisine{
			Cuisine: cuisine,
			Nombre:  nombre,
		})
	}

	sort.Slice(barres, func(i, j int) bool {
		if barres[i].Nombre == barres[j].Nombre {
			return barres[i].Cuisine < barres[j].Cuisine
		}

		return barres[i].Nombre > barres[j].Nombre
	})

	if len(barres) > 8 {
		barres = barres[:8]
	}

	largeurMax := 420

	if len(barres) > 0 {
		maximum := barres[0].Nombre

		for i := range barres {
			barres[i].Largeur = barres[i].Nombre *
				largeurMax / maximum

			barres[i].Y = 12 + i*36

			barres[i].TexteY = barres[i].Y + 18
		}
	}

	return GraphiqueCuisines{
		Largeur: 720,
		Hauteur: 24 + len(barres)*36,
		Barres:  barres,
	}
}

// --- Basculement Overpass ---

// Instance Europe utilisée par la page Restaurants.
const adresseOverpassEurope = "https://ovp.dresel.systems/api/interpreter"

// Limite locale volontairement inférieure au quota public de quatre requêtes.
var placesOverpassEurope = make(chan struct{}, 2)

const adresseOverpassSecours = "https://overpass.private.coffee/api/interpreter"
const delaiTentativeOverpass = 15 * time.Second
const agentOverpassCampusLink = "CampusLink-Restaurants/1.0 (+https://github.com/Nko1008/Campuslinkgo)"

// Une tentative comprend la reception et la lecture complete de la reponse.
// Le bool indique si une tentative sur le serveur de secours est pertinente.
func tenterRechercheOverpass(adresse, requeteQL string, delai time.Duration) (ReponseRestaurants, bool, error) {
	reponse, err := interrogerOverpassSurServeur(adresse, requeteQL, delai, agentOverpassCampusLink)
	if err != nil {
		return ReponseRestaurants{}, true, err
	}
	defer reponse.Body.Close()

	if !reponseOverpassValide(reponse) {
		statut := reponse.StatusCode
		temporaire := statut == http.StatusRequestTimeout ||
			statut == http.StatusInternalServerError ||
			statut == http.StatusBadGateway ||
			statut == http.StatusServiceUnavailable ||
			statut == http.StatusGatewayTimeout
		// Ne pas contourner les limitations de debit (HTTP 429).
		return ReponseRestaurants{}, temporaire, fmt.Errorf("Overpass a renvoyé le code HTTP %d", statut)
	}

	donnees, err := io.ReadAll(reponse.Body)
	if err != nil {
		return ReponseRestaurants{}, true, err
	}

	// Overpass peut renvoyer un code 200 avec un message d'erreur
	// et des resultats incomplets. Ne jamais les mettre en cache.
	var contenu struct {
		ReponseRestaurants
		Remark string `json:"remark"`
	}
	if err := json.Unmarshal(donnees, &contenu); err != nil {
		return ReponseRestaurants{}, true, err
	}
	if strings.TrimSpace(contenu.Remark) != "" {
		return ReponseRestaurants{}, true, fmt.Errorf("Overpass a renvoyé un avertissement : %s", contenu.Remark)
	}
	if contenu.Elements == nil {
		return ReponseRestaurants{}, true, fmt.Errorf("Réponse Overpass sans liste de restaurants")
	}
	return contenu.ReponseRestaurants, false, nil
}

// Les adresses et le delai sont des parametres pour permettre des tests locaux.
func recupererRestaurantsAvecBasculement(latitude, longitude float64, rayonMetres int, principale, secours string, delai time.Duration) (ReponseRestaurants, error) {
	// Le delai de calcul demande au serveur est inferieur au delai HTTP.
	requeteQL := strings.Replace(construireRequeteOverpass(latitude, longitude, rayonMetres), "[timeout:25]", "[timeout:12]", 1)

	debut := time.Now()
	resultat, temporaire, err := tenterRechercheOverpass(principale, requeteQL, delai)
	if err != nil && temporaire {
		log.Printf("Overpass principal : échec après %s : %v ; basculement vers le secours", time.Since(debut), err)
		debutSecours := time.Now()
		resultatSecours, _, errSecours := tenterRechercheOverpass(secours, requeteQL, delai)
		if errSecours != nil {
			return ReponseRestaurants{}, fmt.Errorf("Overpass principal : %v ; secours : %w", err, errSecours)
		}
		log.Printf("Overpass secours : succès en %s", time.Since(debutSecours))
		resultat = resultatSecours
	} else if err != nil {
		return ReponseRestaurants{}, err
	} else {
		log.Printf("Overpass principal : succès en %s", time.Since(debut))
	}

	calculerDistancesRestaurants(resultat.Elements, latitude, longitude)
	return resultat, nil
}

// Recherche utilisée par le cache de la page Restaurants.
func recupererRestaurantsParVilleAvecSecours(ville string, rayonMetres int) (ReponseRestaurants, error) {
	latitude, longitude, err := geocoderVille(ville)
	if err != nil {
		return ReponseRestaurants{}, err
	}
	// Limiter les recherches externes simultanées de cette instance CampusLink.
	placesOverpassEurope <- struct{}{}
	defer func() { <-placesOverpassEurope }()

	return recupererRestaurantsAvecBasculement(latitude, longitude, rayonMetres, adresseOverpassEurope, adresseOverpassSecours, delaiTentativeOverpass)
}

// --- Fiche individuelle : Nominatim Lookup ---

var errIdentifiantRestaurantInvalide = errors.New("Identifiant du restaurant invalide")
var errRestaurantIntrouvable = errors.New("Restaurant introuvable")

// Seuls les champs utiles a la fiche sont conserves.
type DetailRestaurant struct {
	TypeOSM      string `json:"osm_type"`
	ID           int64  `json:"osm_id"`
	Nom          string `json:"name"`
	Adresse      string `json:"display_name"`
	Categorie    string `json:"category"`
	TypeLieu     string `json:"type"`
	Localisation struct {
		Pays string `json:"country_code"`
	} `json:"address"`
	Informations struct {
		Cuisine  string `json:"cuisine"`
		Horaires string `json:"opening_hours"`
	} `json:"extratags"`
}

// Un identifiant OSM doit toujours associer le type d'objet et son numero.
func construireURLDetailRestaurant(typeOSM string, id int64) (string, error) {
	prefixes := map[string]string{"node": "N", "way": "W", "relation": "R"}
	prefixe, valide := prefixes[typeOSM]
	if !valide || id <= 0 {
		return "", errIdentifiantRestaurantInvalide
	}
	adresse, err := url.Parse(adresseNominatim)
	if err != nil {
		return "", err
	}
	if !strings.HasSuffix(adresse.Path, "/search") {
		return "", fmt.Errorf("L'adresse Nominatim doit se terminer par /search")
	}
	adresse.Path = strings.TrimSuffix(adresse.Path, "/search") + "/lookup"
	parametres := url.Values{}
	parametres.Set("osm_ids", prefixe+strconv.FormatInt(id, 10))
	parametres.Set("format", "jsonv2")
	parametres.Set("addressdetails", "1")
	parametres.Set("extratags", "1")
	parametres.Set("accept-language", "fr")
	adresse.RawQuery = parametres.Encode()
	return adresse.String(), nil
}

type entreeDetailRestaurant struct {
	Detail     DetailRestaurant
	Expiration time.Time
}

var mutexDetailsRestaurants sync.Mutex
var cacheDetailsRestaurants = make(map[string]entreeDetailRestaurant)

// Consultation uniquement a la demande de l'utilisateur, pas de requetes
// supplementaires pour chaque carte du catalogue.
func recupererDetailRestaurant(typeOSM string, id int64) (DetailRestaurant, error) {
	adresse, err := construireURLDetailRestaurant(typeOSM, id)
	if err != nil {
		return DetailRestaurant{}, err
	}

	mutexDetailsRestaurants.Lock()
	defer mutexDetailsRestaurants.Unlock()
	if entree, existe := cacheDetailsRestaurants[adresse]; existe && time.Now().Before(entree.Expiration) {
		return entree.Detail, nil
	}
	reponse, err := interrogerURLNominatim(adresse)
	if err != nil {
		return DetailRestaurant{}, err
	}
	defer reponse.Body.Close()
	if reponse.StatusCode == http.StatusNotFound {
		return DetailRestaurant{}, errRestaurantIntrouvable
	}
	if !reponseNominatimValide(reponse) {
		return DetailRestaurant{}, fmt.Errorf("Nominatim Lookup : HTTP %d", reponse.StatusCode)
	}
	var resultats []DetailRestaurant
	if err := json.NewDecoder(reponse.Body).Decode(&resultats); err != nil {
		return DetailRestaurant{}, err
	}
	for _, detail := range resultats {
		if detail.ID != id || detail.TypeOSM != typeOSM || detail.TypeLieu != "restaurant" || detail.Categorie != "amenity" || !strings.EqualFold(detail.Localisation.Pays, "fr") {
			continue
		}
		maintenant := time.Now()
		for cle, entree := range cacheDetailsRestaurants {
			if !maintenant.Before(entree.Expiration) {
				delete(cacheDetailsRestaurants, cle)
			}
		}
		if len(cacheDetailsRestaurants) >= 64 {
			for cle := range cacheDetailsRestaurants {
				delete(cacheDetailsRestaurants, cle)
				break
			}
		}
		cacheDetailsRestaurants[adresse] = entreeDetailRestaurant{Detail: detail, Expiration: maintenant.Add(10 * time.Minute)}
		return detail, nil
	}
	return DetailRestaurant{}, errRestaurantIntrouvable
}
