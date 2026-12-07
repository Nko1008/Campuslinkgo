package main

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const dureeCacheRestaurants = 10 * time.Minute
const tailleMaxCacheRestaurants = 32

type CleCacheRestaurants struct {
	Ville string
	Rayon int
}

type EntreeCacheRestaurants struct {
	Resultat   ReponseRestaurants
	Expiration time.Time
}

type RechercheRestaurantsEnCours struct {
	Termine  chan struct{}
	Resultat ReponseRestaurants
	Erreur   error
}

var cacheRechercheRestaurants = make(map[CleCacheRestaurants]EntreeCacheRestaurants)
var recherchesRestaurantsEnCours = make(map[CleCacheRestaurants]*RechercheRestaurantsEnCours)
var mutexCacheRestaurants sync.Mutex

func copierResultatRestaurants(resultat ReponseRestaurants) ReponseRestaurants {
	copie := ReponseRestaurants{Elements: append([]Restaurant(nil), resultat.Elements...)}
	for i := range copie.Elements {
		if centre := copie.Elements[i].Centre; centre != nil {
			valeur := *centre
			copie.Elements[i].Centre = &valeur
		}
		if distance := copie.Elements[i].DistanceMetres; distance != nil {
			valeur := *distance
			copie.Elements[i].DistanceMetres = &valeur
		}
	}
	return copie
}

// Conserve le comportement utilisé par les tests du cache existants.
func recupererRestaurantsAvecCache(ville string, rayon int) (ReponseRestaurants, error) {
	return recupererRestaurantsCache(ville, rayon, recupererRestaurantsParVille)
}

// Utilisé par les routes publiques : cache et serveur Overpass de secours.
func recupererRestaurantsAvecCacheEtSecours(ville string, rayon int) (ReponseRestaurants, error) {
	return recupererRestaurantsCache(ville, rayon, recupererRestaurantsParVilleAvecSecours)
}

func recupererRestaurantsCache(ville string, rayon int, charger func(string, int) (ReponseRestaurants, error)) (ReponseRestaurants, error) {
	cle := CleCacheRestaurants{Ville: normaliserVille(ville), Rayon: rayon}
	mutexCacheRestaurants.Lock()
	entree, existe := cacheRechercheRestaurants[cle]
	if existe && time.Now().Before(entree.Expiration) {
		mutexCacheRestaurants.Unlock()
		log.Printf("Cache Restaurants : HIT")
		return copierResultatRestaurants(entree.Resultat), nil
	}
	delete(cacheRechercheRestaurants, cle)
	if recherche, existe := recherchesRestaurantsEnCours[cle]; existe {
		mutexCacheRestaurants.Unlock()
		<-recherche.Termine
		return copierResultatRestaurants(recherche.Resultat), recherche.Erreur
	}
	recherche := &RechercheRestaurantsEnCours{Termine: make(chan struct{})}
	recherchesRestaurantsEnCours[cle] = recherche
	mutexCacheRestaurants.Unlock()

	log.Printf("Cache Restaurants : MISS")
	resultat, err := charger(ville, rayon)

	mutexCacheRestaurants.Lock()
	if err == nil {
		maintenant := time.Now()
		for ancienneCle, ancienneEntree := range cacheRechercheRestaurants {
			if !maintenant.Before(ancienneEntree.Expiration) {
				delete(cacheRechercheRestaurants, ancienneCle)
			}
		}
		if len(cacheRechercheRestaurants) >= tailleMaxCacheRestaurants {
			for ancienneCle := range cacheRechercheRestaurants {
				delete(cacheRechercheRestaurants, ancienneCle)
				break
			}
		}
		cacheRechercheRestaurants[cle] = EntreeCacheRestaurants{Resultat: resultat, Expiration: maintenant.Add(dureeCacheRestaurants)}
	}
	recherche.Resultat = resultat
	recherche.Erreur = err
	delete(recherchesRestaurantsEnCours, cle)
	close(recherche.Termine)
	mutexCacheRestaurants.Unlock()
	return copierResultatRestaurants(resultat), err
}

func init() {
	gestionnaire := func(w http.ResponseWriter, r *http.Request) {
		afficherPageRestaurants(w, r, recupererRestaurantsAvecCacheEtSecours)
	}
	http.HandleFunc("/restaurants", gestionnaire)
	http.HandleFunc("/restaurants.html", gestionnaire)
	http.HandleFunc("/restaurant-detail", restaurantDetailHandler)
}

type DonneesPageRestaurants struct {
	Ville              string
	Nom                string
	Cuisine            string
	Tri                string
	Rayon              int
	RechercheEffectuee bool
	Erreur             string
	Pagination         PaginationRestaurants
	Graphique          GraphiqueCuisines
}

// cuisineFr traduit les libellés OSM uniquement pour l'affichage.
// Une cuisine inconnue conserve son libellé original.
func cuisineFr(cuisines string) string {
	traductions := map[string]string{
		"afghan": "afghane", "african": "africaine", "algerian": "algérienne",
		"american": "américaine", "arab": "arabe", "argentinian": "argentine",
		"asian": "asiatique", "austrian": "autrichienne", "bbq": "barbecue",
		"brazilian": "brésilienne", "breakfast": "petit-déjeuner", "british": "britannique",
		"brunch": "brunch", "burger": "burger", "caribbean": "caribéenne",
		"chinese": "chinoise", "crepe": "crêpes", "cuban": "cubaine",
		"ethiopian": "éthiopienne", "european": "européenne", "fish": "poisson",
		"french": "française", "fusion": "fusion", "german": "allemande",
		"greek": "grecque", "grill": "grillades", "indian": "indienne",
		"indonesian": "indonésienne", "international": "internationale", "iranian": "iranienne",
		"italian": "italienne", "ivorian": "ivoirienne", "japanese": "japonaise",
		"kebab": "kebab", "korean": "coréenne", "lebanese": "libanaise",
		"mediterranean": "méditerranéenne", "mexican": "mexicaine", "middle_eastern": "moyen-orientale",
		"moroccan": "marocaine", "nepalese": "népalaise", "noodle": "nouilles",
		"oriental": "orientale", "pakistani": "pakistanaise", "peruvian": "péruvienne",
		"pizza": "pizza", "polish": "polonaise", "portuguese": "portugaise",
		"ramen": "ramen", "regional": "régionale", "russian": "russe",
		"sandwich": "sandwich", "seafood": "fruits de mer", "senegalese": "sénégalaise",
		"spanish": "espagnole", "steak_house": "viandes grillées", "sushi": "sushi",
		"thai": "thaïlandaise", "tunisian": "tunisienne", "turkish": "turque",
		"vegan": "végane", "vegetarian": "végétarienne", "vietnamese": "vietnamienne",
	}

	libelles := []string{}
	for _, valeur := range strings.Split(cuisines, ";") {
		valeur = strings.TrimSpace(valeur)
		if valeur == "" {
			continue
		}
		if traduction, existe := traductions[strings.ToLower(valeur)]; existe {
			libelles = append(libelles, traduction)
		} else {
			libelles = append(libelles, valeur)
		}
	}
	if len(libelles) == 0 {
		return "Non renseignée"
	}
	return strings.Join(libelles, ", ")
}

func distanceRestaurantAffichee(restaurant Restaurant) string {
	if restaurant.DistanceMetres == nil {
		return "Distance inconnue"
	}
	distance := *restaurant.DistanceMetres
	if distance >= 1000 {
		return fmt.Sprintf("%.1f km", distance/1000)
	}
	return fmt.Sprintf("%.0f m", distance)
}

func restaurantsHandler(w http.ResponseWriter, r *http.Request) {
	afficherPageRestaurants(w, r, recupererRestaurantsParVille)
}

func afficherPageRestaurants(w http.ResponseWriter, r *http.Request, recuperer func(string, int) (ReponseRestaurants, error)) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	// Les valeurs par défaut ne s'appliquent qu'aux paramètres absents.
	errParametres := r.ParseForm()
	parametres := r.Form
	ville := strings.TrimSpace(parametres.Get("ville"))
	nom := strings.TrimSpace(parametres.Get("nom"))
	cuisine := strings.TrimSpace(parametres.Get("cuisine"))
	tri := "distance"
	rayon := 1500
	page := 1
	messageErreur := ""

	if errParametres != nil {
		messageErreur = "Paramètres de recherche invalides."
	}
	for cle, valeurs := range parametres {
		switch cle {
		case "ville", "nom", "cuisine", "tri", "rayon", "page":
		default:
			messageErreur = "Paramètre de recherche inconnu."
		}
		if len(valeurs) != 1 {
			messageErreur = "Un paramètre ne peut être fourni plusieurs fois."
		}
	}
	if parametres.Has("ville") && ville == "" {
		messageErreur = "Veuillez saisir une ville."
	}
	if parametres.Has("tri") {
		tri = parametres.Get("tri")
		if tri != "nom" && tri != "distance" {
			messageErreur = "Le tri doit être nom ou distance."
		}
	}
	if parametres.Has("rayon") {
		valeur, err := strconv.Atoi(parametres.Get("rayon"))
		if err != nil || valeur < 500 || valeur > 10000 {
			messageErreur = "Le rayon doit être compris entre 500 et 10000 mètres."
		} else {
			rayon = valeur
		}
	}
	if parametres.Has("page") {
		valeur, err := strconv.Atoi(parametres.Get("page"))
		if err != nil || valeur < 1 {
			messageErreur = "Le numéro de page doit être un entier positif."
		} else {
			page = valeur
		}
	}
	switch cuisine {
	case "", "french", "italian", "pizza", "japanese", "chinese", "indian", "african", "burger", "kebab", "vegetarian":
	default:
		messageErreur = "Type de cuisine invalide."
	}
	donnees := DonneesPageRestaurants{
		Ville:      ville,
		Nom:        nom,
		Cuisine:    cuisine,
		Tri:        tri,
		Rayon:      rayon,
		Pagination: paginerRestaurants(nil, 1, restaurantsParPage),
	}
	statut := http.StatusOK
	if messageErreur != "" {
		donnees.Erreur = messageErreur
		statut = http.StatusBadRequest
	} else if ville != "" {
		donnees.RechercheEffectuee = true
		resultat, err := recuperer(ville, rayon)
		if errors.Is(err, errVilleIntrouvable) {
			donnees.Erreur = "Ville introuvable. Vérifiez le nom de la ville."
			statut = http.StatusNotFound
		} else if err != nil {
			log.Printf("Erreur recherche restaurants : %v", err)
			donnees.Erreur = "Impossible de récupérer les restaurants. Vérifiez la ville ou réessayez."
			statut = http.StatusBadGateway
		} else {
			restaurants := filtrerRestaurants(resultat.Elements, nom, cuisine)
			if tri == "nom" {
				trierRestaurantsParNom(restaurants)
			} else {
				trierRestaurantsParDistance(restaurants)
			}
			donnees.Graphique = genererGraphiqueCuisines(restaurants)
			donnees.Pagination = paginerRestaurants(restaurants, page, restaurantsParPage)
		}
	}
	fonctions := template.FuncMap{
		"adresse":   adresseRestaurant,
		"telephone": telephoneRestaurant,
		"siteWeb":   siteWebRestaurant,
		"distance":  distanceRestaurantAffichee,
		"cuisineFr": cuisineFr,
	}
	modele, err := template.New("restaurants.html").Funcs(fonctions).ParseFiles("restaurants.html")
	if err != nil {
		http.Error(w, "Impossible de charger la page Restaurants", http.StatusInternalServerError)
		return
	}
	var contenu bytes.Buffer
	err = modele.Execute(&contenu, donnees)
	if err != nil {
		http.Error(w, "Impossible d'afficher les restaurants", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statut)
	contenu.WriteTo(w)
}

// --- Fiche individuelle du restaurant ---

type DonneesDetailRestaurant struct {
	Detail DetailRestaurant
	Erreur string
}

func restaurantDetailHandler(w http.ResponseWriter, r *http.Request) {
	afficherDetailRestaurant(w, r, recupererDetailRestaurant)
}

// La fonction de récupération est un paramètre pour permettre des tests locaux.
func afficherDetailRestaurant(w http.ResponseWriter, r *http.Request, recuperer func(string, int64) (DetailRestaurant, error)) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	donnees := DonneesDetailRestaurant{}
	statut := http.StatusOK
	parametres := r.URL.Query()
	typeOSM := parametres.Get("type")
	id, err := strconv.ParseInt(parametres.Get("id"), 10, 64)

	if err != nil || id <= 0 || (typeOSM != "node" && typeOSM != "way" && typeOSM != "relation") {
		statut = http.StatusBadRequest
		donnees.Erreur = "Identifiant ou type de restaurant invalide."
	} else {
		detail, err := recuperer(typeOSM, id)
		switch {
		case errors.Is(err, errIdentifiantRestaurantInvalide):
			statut = http.StatusBadRequest
			donnees.Erreur = "Identifiant du restaurant invalide."
		case errors.Is(err, errRestaurantIntrouvable):
			statut = http.StatusNotFound
			donnees.Erreur = "Ce restaurant est introuvable."
		case err != nil:
			log.Printf("Erreur fiche restaurant : %v", err)
			statut = http.StatusBadGateway
			donnees.Erreur = "Le service de détail est indisponible. Réessayez plus tard."
		default:
			donnees.Detail = detail
		}
	}

	fonctions := template.FuncMap{"cuisineFr": cuisineFr}
	modele, err := template.New("restaurant-detail.html").Funcs(fonctions).ParseFiles("restaurant-detail.html")
	if err != nil {
		http.Error(w, "Impossible de charger la fiche du restaurant", http.StatusInternalServerError)
		return
	}
	var contenu bytes.Buffer
	if err := modele.Execute(&contenu, donnees); err != nil {
		http.Error(w, "Impossible d'afficher la fiche du restaurant", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statut)
	contenu.WriteTo(w)
}
