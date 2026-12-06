package main

import (
	"bytes"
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
	parametres := r.URL.Query()
	ville := strings.TrimSpace(parametres.Get("ville"))
	nom := strings.TrimSpace(parametres.Get("nom"))
	cuisine := strings.TrimSpace(parametres.Get("cuisine"))
	tri := parametres.Get("tri")
	if tri != "nom" {
		tri = "distance"
	}
	rayon, err := strconv.Atoi(parametres.Get("rayon"))
	if err != nil || rayon < 500 || rayon > 10000 {
		rayon = 1500
	}
	page, err := strconv.Atoi(parametres.Get("page"))
	if err != nil || page < 1 {
		page = 1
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
	if ville != "" {
		donnees.RechercheEffectuee = true
		resultat, err := recuperer(ville, rayon)
		if err != nil {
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
