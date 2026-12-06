package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// --- restaurants_adresse_test.go ---

func TestAdresseRestaurantComplete(t *testing.T) {
	restaurant := Restaurant{
		Tags: TagsRestaurant{
			NumeroRue:  "12 bis",
			Rue:        "Rue de la République",
			CodePostal: "06000",
			Ville:      "Nice",
		},
	}

	resultat := adresseRestaurant(restaurant)

	attendu := "12 bis Rue de la République 06000 Nice"

	if resultat != attendu {
		t.Fatalf(
			"Adresse incorrecte : obtenu %q, attendu %q",
			resultat,
			attendu,
		)
	}
}

func TestAdresseRestaurantPartielle(t *testing.T) {
	restaurant := Restaurant{
		Tags: TagsRestaurant{
			Rue:   "Rue de la République",
			Ville: "Nice",
		},
	}

	resultat := adresseRestaurant(restaurant)

	attendu := "Rue de la République Nice"

	if resultat != attendu {
		t.Fatalf(
			"Adresse incorrecte : obtenu %q, attendu %q",
			resultat,
			attendu,
		)
	}
}

func TestAdresseRestaurantAbsente(t *testing.T) {
	restaurant := Restaurant{}

	resultat := adresseRestaurant(restaurant)

	if resultat != "" {
		t.Fatalf(
			"Une adresse vide est attendue, obtenu %q",
			resultat,
		)
	}
}

func TestAdresseRestaurantAvecEspaces(t *testing.T) {
	restaurant := Restaurant{
		Tags: TagsRestaurant{
			NumeroRue:  "  12 bis  ",
			Rue:        "  Rue de la République  ",
			CodePostal: "   ",
			Ville:      "  Nice  ",
		},
	}

	resultat := adresseRestaurant(restaurant)

	attendu := "12 bis Rue de la République Nice"

	if resultat != attendu {
		t.Fatalf(
			"Adresse incorrecte : obtenu %q, attendu %q",
			resultat,
			attendu,
		)
	}
}

// --- restaurants_config_test.go ---

func TestLireAdresseNominatimParDefaut(t *testing.T) {
	t.Setenv("NOMINATIM_URL", "")

	resultat := lireAdresseNominatim()

	attendu := "https://nominatim.openstreetmap.org/search"

	if resultat != attendu {
		t.Fatalf(
			"Adresse incorrecte : obtenu %q, attendu %q",
			resultat,
			attendu,
		)
	}
}

func TestLireAdresseNominatimPersonnalisee(t *testing.T) {
	t.Setenv("NOMINATIM_URL", "http://localhost:8081/search")

	resultat := lireAdresseNominatim()

	attendu := "http://localhost:8081/search"

	if resultat != attendu {
		t.Fatalf(
			"Adresse incorrecte : obtenu %q, attendu %q",
			resultat,
			attendu,
		)
	}
}

func TestLireAdresseNominatimAvecEspaces(t *testing.T) {
	t.Setenv("NOMINATIM_URL", "   http://localhost:8081/search   ")

	resultat := lireAdresseNominatim()

	attendu := "http://localhost:8081/search"

	if resultat != attendu {
		t.Fatalf(
			"Adresse incorrecte : obtenu %q, attendu %q",
			resultat,
			attendu,
		)
	}
}

func TestLireAdresseNominatimEspacesSeulement(t *testing.T) {
	t.Setenv("NOMINATIM_URL", "   ")

	resultat := lireAdresseNominatim()

	attendu := "https://nominatim.openstreetmap.org/search"

	if resultat != attendu {
		t.Fatalf(
			"Adresse incorrecte : obtenu %q, attendu %q",
			resultat,
			attendu,
		)
	}
}

func TestConstruireURLNominatimPersonnalisee(t *testing.T) {
	ancienneAdresse := adresseNominatim

	t.Cleanup(func() {
		adresseNominatim = ancienneAdresse
	})

	adresseNominatim = "http://localhost:8081/search"

	resultat := construireURLNominatim("Lyon")

	attendu := "http://localhost:8081/search?city=Lyon&countrycodes=fr&format=json&limit=1"

	if resultat != attendu {
		t.Fatalf(
			"URL incorrecte : obtenu %q, attendu %q",
			resultat,
			attendu,
		)
	}
}

// --- restaurants_coordonnees_test.go ---

func TestCoordonneesRestaurantNode(t *testing.T) {
	restaurant := Restaurant{
		Latitude:  48.8566,
		Longitude: 2.3522,
	}

	latitude, longitude := coordonneesRestaurant(restaurant)

	if latitude != 48.8566 {
		t.Fatalf("Latitude incorrecte : %f", latitude)
	}

	if longitude != 2.3522 {
		t.Fatalf("Longitude incorrecte : %f", longitude)
	}
}

func TestCoordonneesRestaurantWay(t *testing.T) {
	restaurant := Restaurant{
		Centre: &CentreRestaurant{
			Latitude:  45.7640,
			Longitude: 4.8357,
		},
	}

	latitude, longitude := coordonneesRestaurant(restaurant)

	if latitude != 45.7640 {
		t.Fatalf("Latitude incorrecte : %f", latitude)
	}

	if longitude != 4.8357 {
		t.Fatalf("Longitude incorrecte : %f", longitude)
	}
}

func TestCoordonneesRestaurantRelation(t *testing.T) {
	restaurant := Restaurant{
		Latitude:  48.8566,
		Longitude: 2.3522,

		Centre: &CentreRestaurant{
			Latitude:  43.2965,
			Longitude: 5.3698,
		},
	}

	latitude, longitude := coordonneesRestaurant(restaurant)

	if latitude != 43.2965 {
		t.Fatalf("Latitude incorrecte : %f", latitude)
	}

	if longitude != 5.3698 {
		t.Fatalf("Longitude incorrecte : %f", longitude)
	}
}

func TestDecoderRestaurantsAvecCentre(t *testing.T) {
	donnees := []byte(`{
        "elements": [
            {
                "type": "way",
                "id": 123456,
                "center": {
                    "lat": 45.7640,
                    "lon": 4.8357
                },
                "tags": {
                    "name": "Restaurant Test"
                }
            }
        ]
    }`)

	var resultat ReponseRestaurants

	err := decoderRestaurants(donnees, &resultat)

	if err != nil {
		t.Fatal(err)
	}

	if len(resultat.Elements) != 1 {
		t.Fatal("Un seul restaurant est attendu")
	}

	restaurant := resultat.Elements[0]

	if restaurant.Centre == nil {
		t.Fatal("Le centre du restaurant est absent")
	}

	latitude, longitude := coordonneesRestaurant(restaurant)

	if latitude != 45.7640 {
		t.Fatalf("Latitude incorrecte : %f", latitude)
	}

	if longitude != 4.8357 {
		t.Fatalf("Longitude incorrecte : %f", longitude)
	}
}

func TestCoordonneesRestaurantValides(t *testing.T) {
	restaurant := Restaurant{
		Latitude:  48.8566,
		Longitude: 2.3522,
	}

	if !coordonneesRestaurantValides(restaurant) {
		t.Fatal("Les coordonnées doivent être valides")
	}
}

func TestCoordonneesRestaurantAbsentes(t *testing.T) {
	restaurant := Restaurant{}

	if coordonneesRestaurantValides(restaurant) {
		t.Fatal("Les coordonnées absentes doivent être invalides")
	}
}

func TestCoordonneesRestaurantLatitudeInvalide(t *testing.T) {
	restaurant := Restaurant{
		Latitude:  120,
		Longitude: 2.3522,
	}

	if coordonneesRestaurantValides(restaurant) {
		t.Fatal("Une latitude supérieure à 90 doit être invalide")
	}
}

func TestCoordonneesRestaurantLongitudeInvalide(t *testing.T) {
	restaurant := Restaurant{
		Latitude:  48.8566,
		Longitude: 200,
	}

	if coordonneesRestaurantValides(restaurant) {
		t.Fatal("Une longitude supérieure à 180 doit être invalide")
	}
}

func TestCoordonneesRestaurantLimites(t *testing.T) {
	cas := []struct {
		nom       string
		latitude  float64
		longitude float64
		attendu   bool
	}{
		{"Latitude minimale", -90, 2, true},
		{"Latitude maximale", 90, 2, true},
		{"Latitude trop basse", -91, 2, false},
		{"Latitude trop haute", 91, 2, false},
		{"Longitude minimale", 48, -180, true},
		{"Longitude maximale", 48, 180, true},
		{"Longitude trop basse", 48, -181, false},
		{"Longitude trop haute", 48, 181, false},
		{"Longitude nulle", 48, 0, true},
		{"Latitude nulle", 0, 2, true},
	}

	for _, test := range cas {
		t.Run(test.nom, func(t *testing.T) {
			restaurant := Restaurant{
				Latitude:  test.latitude,
				Longitude: test.longitude,
			}

			resultat := coordonneesRestaurantValides(restaurant)

			if resultat != test.attendu {
				t.Fatalf(
					"Résultat incorrect : obtenu %t, attendu %t",
					resultat,
					test.attendu,
				)
			}
		})
	}
}

// --- restaurants_delai_test.go ---

func TestEspacementRequetesNominatim(t *testing.T) {
	var nombreRequetes int32

	serveur := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&nombreRequetes, 1)

			w.Header().Set("Content-Type", "application/json")

			w.Write([]byte(`[]`))
		},
	))

	defer serveur.Close()

	ancienneAdresse := adresseNominatim
	ancienneRequete := derniereRequeteNominatim

	adresseNominatim = serveur.URL
	derniereRequeteNominatim = time.Time{}

	t.Cleanup(func() {
		adresseNominatim = ancienneAdresse
		derniereRequeteNominatim = ancienneRequete
	})

	reponse1, err := interrogerNominatim("Lille")

	if err != nil {
		t.Fatalf("Erreur première requête : %v", err)
	}

	reponse1.Body.Close()

	if !reponseNominatimValide(reponse1) {
		t.Fatal("Première réponse HTTP invalide")
	}

	instant1 := derniereRequeteNominatim

	reponse2, err := interrogerNominatim("Nantes")

	if err != nil {
		t.Fatalf("Erreur deuxième requête : %v", err)
	}

	reponse2.Body.Close()

	if !reponseNominatimValide(reponse2) {
		t.Fatal("Deuxième réponse HTTP invalide")
	}

	instant2 := derniereRequeteNominatim

	intervalle := instant2.Sub(instant1)

	if intervalle < time.Second {
		t.Fatalf("Intervalle trop court : %v", intervalle)
	}

	total := atomic.LoadInt32(&nombreRequetes)

	if total != 2 {
		t.Fatalf("Deux requêtes attendues, obtenu : %d", total)
	}

	t.Logf("Nombre de requêtes : %d", total)
	t.Logf("Intervalle entre les requêtes : %v", intervalle)
}

// --- restaurants_distance_test.go ---

func TestDegresEnRadians180(t *testing.T) {
	resultat := degresEnRadians(180)

	attendu := math.Pi

	tolerance := 0.000001

	if math.IsNaN(resultat) || math.Abs(resultat-attendu) > tolerance {
		t.Fatalf(
			"Conversion incorrecte : obtenu %f, attendu %f",
			resultat,
			attendu,
		)
	}
}

func TestDegresEnRadiansZero(t *testing.T) {
	resultat := degresEnRadians(0)

	if resultat != 0 {
		t.Fatalf(
			"Conversion incorrecte : obtenu %f, attendu 0",
			resultat,
		)
	}
}

func TestDegresEnRadians90(t *testing.T) {
	resultat := degresEnRadians(90)

	attendu := math.Pi / 2

	tolerance := 0.000001

	if math.IsNaN(resultat) || math.Abs(resultat-attendu) > tolerance {
		t.Fatalf(
			"Conversion incorrecte : obtenu %f, attendu %f",
			resultat,
			attendu,
		)
	}
}

func TestDegresEnRadiansNegatif(t *testing.T) {
	resultat := degresEnRadians(-90)

	attendu := -math.Pi / 2

	tolerance := 0.000001

	if math.IsNaN(resultat) || math.Abs(resultat-attendu) > tolerance {
		t.Fatalf(
			"Conversion incorrecte : obtenu %f, attendu %f",
			resultat,
			attendu,
		)
	}
}

func TestDistanceMetresPointsIdentiques(t *testing.T) {
	resultat := distanceMetres(
		48.8566, 2.3522,
		48.8566, 2.3522,
	)

	if resultat != 0 {
		t.Fatalf(
			"Distance incorrecte : obtenu %f, attendu 0",
			resultat,
		)
	}
}

func TestDistanceMetresPointsDifferents(t *testing.T) {
	resultat := distanceMetres(
		0, 2,
		0, 3,
	)

	attendu := 111195.0

	tolerance := 1.0

	if math.IsNaN(resultat) || math.Abs(resultat-attendu) > tolerance {
		t.Fatalf(
			"Distance incorrecte : obtenu %f, attendu %f",
			resultat,
			attendu,
		)
	}
}

func TestDistanceMetresSymetrie(t *testing.T) {
	aller := distanceMetres(
		48.8566, 2.3522,
		45.7640, 4.8357,
	)

	retour := distanceMetres(
		45.7640, 4.8357,
		48.8566, 2.3522,
	)

	tolerance := 0.000001

	if math.IsNaN(aller) || math.IsNaN(retour) ||
		math.Abs(aller-retour) > tolerance {
		t.Fatalf(
			"Distance non symétrique : aller %f, retour %f",
			aller,
			retour,
		)
	}
}

func TestDistanceMetresAntipodes(t *testing.T) {
	resultat := distanceMetres(
		0, 0,
		0, 180,
	)

	attendu := 20015087.0

	tolerance := 1.0

	if math.IsNaN(resultat) || math.Abs(resultat-attendu) > tolerance {
		t.Fatalf(
			"Distance incorrecte : obtenu %f, attendu %f",
			resultat,
			attendu,
		)
	}
}

func TestCalculerDistanceRestaurantValide(t *testing.T) {
	restaurant := Restaurant{
		Latitude:  0,
		Longitude: 3,
	}

	calculerDistanceRestaurant(&restaurant, 0, 2)

	if restaurant.DistanceMetres == nil {
		t.Fatal("La distance du restaurant doit être renseignée")
	}

	resultat := *restaurant.DistanceMetres

	attendu := 111195.0

	tolerance := 1.0

	if math.IsNaN(resultat) || math.Abs(resultat-attendu) > tolerance {
		t.Fatalf(
			"Distance incorrecte : obtenu %f, attendu %f",
			resultat,
			attendu,
		)
	}
}

func TestCalculerDistanceRestaurantInvalide(t *testing.T) {
	restaurant := Restaurant{
		Latitude:  120,
		Longitude: 2.3522,
	}

	calculerDistanceRestaurant(&restaurant, 48.8566, 2.3522)

	if restaurant.DistanceMetres != nil {
		t.Fatal("La distance doit rester nil si les coordonnées sont invalides")
	}
}

func TestCalculerDistanceRestaurantZero(t *testing.T) {
	restaurant := Restaurant{
		Latitude:  48.8566,
		Longitude: 2.3522,
	}

	calculerDistanceRestaurant(&restaurant, 48.8566, 2.3522)

	if restaurant.DistanceMetres == nil {
		t.Fatal("La distance nulle doit être renseignée")
	}

	if *restaurant.DistanceMetres != 0 {
		t.Fatalf(
			"Distance incorrecte : obtenu %f, attendu 0",
			*restaurant.DistanceMetres,
		)
	}
}

func TestCalculerDistanceRestaurantNil(t *testing.T) {
	calculerDistanceRestaurant(nil, 48.8566, 2.3522)
}
func TestCalculerDistanceRestaurantReinitialisation(t *testing.T) {
	ancienneDistance := 450.0

	restaurant := Restaurant{
		Latitude:       120,
		Longitude:      2.3522,
		DistanceMetres: &ancienneDistance,
	}

	calculerDistanceRestaurant(&restaurant, 48.8566, 2.3522)

	if restaurant.DistanceMetres != nil {
		t.Fatal("L'ancienne distance doit être supprimée")
	}
}
func TestCalculerDistancesRestaurants(t *testing.T) {
	restaurants := []Restaurant{
		{Latitude: 0, Longitude: 2},
		{Latitude: 0, Longitude: 3},
		{Latitude: 0, Longitude: 4},
	}

	calculerDistancesRestaurants(restaurants, 0, 2)

	distancesAttendues := []float64{
		0,
		111195,
		222390,
	}

	tolerance := 1.0

	for i := range restaurants {
		if restaurants[i].DistanceMetres == nil {
			t.Fatalf("Distance absente pour le restaurant %d", i)
		}

		resultat := *restaurants[i].DistanceMetres

		attendu := distancesAttendues[i]

		if math.IsNaN(resultat) || math.Abs(resultat-attendu) > tolerance {
			t.Fatalf(
				"Restaurant %d : obtenu %f, attendu %f",
				i,
				resultat,
				attendu,
			)
		}
	}
}
func TestCalculerDistancesRestaurantsMixtes(t *testing.T) {
	restaurants := []Restaurant{
		{Latitude: 0, Longitude: 3},
		{Latitude: 120, Longitude: 3},
		{Latitude: 0, Longitude: 4},
	}

	calculerDistancesRestaurants(restaurants, 0, 2)

	if restaurants[0].DistanceMetres == nil {
		t.Fatal("La distance du premier restaurant doit être renseignée")
	}

	if restaurants[1].DistanceMetres != nil {
		t.Fatal("La distance du restaurant invalide doit rester nil")
	}

	if restaurants[2].DistanceMetres == nil {
		t.Fatal("La distance du troisième restaurant doit être renseignée")
	}
}
func TestCalculerDistancesRestaurantsVide(t *testing.T) {
	restaurants := []Restaurant{}

	calculerDistancesRestaurants(restaurants, 48.8566, 2.3522)

	if len(restaurants) != 0 {
		t.Fatal("La liste des restaurants doit rester vide")
	}
}

// --- restaurants_filtres_test.go ---

func restaurantsPourTestsFiltres() []Restaurant {
	return []Restaurant{
		{
			ID: 1,
			Tags: TagsRestaurant{
				Nom:     "Bella Italia",
				Cuisine: "italian;pizza",
			},
		},
		{
			ID: 2,
			Tags: TagsRestaurant{
				Nom:     "Pizza Roma",
				Cuisine: "pizza",
			},
		},
		{
			ID: 3,
			Tags: TagsRestaurant{
				Nom:     "Sakura",
				Cuisine: "japanese",
			},
		},
		{
			ID: 4,
			Tags: TagsRestaurant{
				Nom:     "Le Gourmet",
				Cuisine: "french",
			},
		},
		{
			ID: 5,
			Tags: TagsRestaurant{
				Nom:     "Chez Marcel",
				Cuisine: "french",
			},
		},
		{
			ID: 6,
			Tags: TagsRestaurant{
				Nom: "Restaurant du Campus",
			},
		},
	}
}

func verifierRestaurantsFiltres(t *testing.T, resultat []Restaurant, ids []int64) {
	t.Helper()

	if len(resultat) != len(ids) {
		t.Fatalf(
			"Nombre incorrect : obtenu %d, attendu %d",
			len(resultat),
			len(ids),
		)
	}

	for i := range resultat {
		if resultat[i].ID != ids[i] {
			t.Fatalf(
				"ID incorrect à l'indice %d : obtenu %d, attendu %d",
				i,
				resultat[i].ID,
				ids[i],
			)
		}
	}
}

func TestFiltrerRestaurantsParNom(t *testing.T) {
	restaurants := restaurantsPourTestsFiltres()

	resultat := filtrerRestaurantsParNom(restaurants, "Bella")

	verifierRestaurantsFiltres(t, resultat, []int64{1})
}

func TestFiltrerRestaurantsParNomSansCasse(t *testing.T) {
	restaurants := restaurantsPourTestsFiltres()

	resultat := filtrerRestaurantsParNom(restaurants, "  SAKURA  ")

	verifierRestaurantsFiltres(t, resultat, []int64{3})
}

func TestFiltrerRestaurantsParNomVide(t *testing.T) {
	restaurants := restaurantsPourTestsFiltres()

	resultat := filtrerRestaurantsParNom(restaurants, "")

	verifierRestaurantsFiltres(t, resultat, []int64{1, 2, 3, 4, 5, 6})
}

func TestFiltrerRestaurantsParNomIntrouvable(t *testing.T) {
	restaurants := restaurantsPourTestsFiltres()

	resultat := filtrerRestaurantsParNom(restaurants, "Inexistant")

	verifierRestaurantsFiltres(t, resultat, []int64{})
}

func TestFiltrerRestaurantsParCuisine(t *testing.T) {
	restaurants := restaurantsPourTestsFiltres()

	resultat := filtrerRestaurantsParCuisine(restaurants, "french")

	verifierRestaurantsFiltres(t, resultat, []int64{4, 5})
}

func TestFiltrerRestaurantsParCuisineMultiple(t *testing.T) {
	restaurants := restaurantsPourTestsFiltres()

	resultat := filtrerRestaurantsParCuisine(restaurants, "pizza")

	verifierRestaurantsFiltres(t, resultat, []int64{1, 2})
}

func TestFiltrerRestaurantsParCuisineSansCasse(t *testing.T) {
	restaurants := restaurantsPourTestsFiltres()

	resultat := filtrerRestaurantsParCuisine(restaurants, "  ITALIAN  ")

	verifierRestaurantsFiltres(t, resultat, []int64{1})
}

func TestFiltrerRestaurantsParCuisineVide(t *testing.T) {
	restaurants := restaurantsPourTestsFiltres()

	resultat := filtrerRestaurantsParCuisine(restaurants, "")

	verifierRestaurantsFiltres(t, resultat, []int64{1, 2, 3, 4, 5, 6})
}

func TestFiltrerRestaurantsParCuisineIntrouvable(t *testing.T) {
	restaurants := restaurantsPourTestsFiltres()

	resultat := filtrerRestaurantsParCuisine(restaurants, "mexican")

	verifierRestaurantsFiltres(t, resultat, []int64{})
}

func TestFiltrerRestaurantsCombines(t *testing.T) {
	restaurants := restaurantsPourTestsFiltres()

	resultat := filtrerRestaurants(restaurants, "Bella", "pizza")

	verifierRestaurantsFiltres(t, resultat, []int64{1})
}

// --- restaurants_graphique_test.go ---

func TestGenererGraphiqueCuisines(t *testing.T) {
	restaurants := []Restaurant{
		{Tags: TagsRestaurant{Cuisine: "italian;pizza"}},
		{Tags: TagsRestaurant{Cuisine: "pizza"}},
		{Tags: TagsRestaurant{Cuisine: "french"}},
		{Tags: TagsRestaurant{Cuisine: "italian;pizza"}},
	}

	graphique := genererGraphiqueCuisines(restaurants)

	cuisinesAttendues := []string{"pizza", "italian", "french"}
	nombresAttendus := []int{3, 2, 1}
	largeursAttendues := []int{420, 280, 140}

	if len(graphique.Barres) != 3 {
		t.Fatal("Nombre de barres incorrect")
	}

	for i, barre := range graphique.Barres {
		if barre.Cuisine != cuisinesAttendues[i] {
			t.Fatalf("Cuisine incorrecte : %s", barre.Cuisine)
		}

		if barre.Nombre != nombresAttendus[i] {
			t.Fatalf("Nombre incorrect : %d", barre.Nombre)
		}

		if barre.Largeur != largeursAttendues[i] {
			t.Fatalf("Largeur incorrecte : %d", barre.Largeur)
		}

		if barre.Y != 12+i*36 {
			t.Fatal("Position verticale incorrecte")
		}

		if barre.TexteY != barre.Y+18 {
			t.Fatal("Position du texte incorrecte")
		}
	}

	if graphique.Largeur != 720 {
		t.Fatal("Largeur du graphique incorrecte")
	}

	if graphique.Hauteur != 132 {
		t.Fatal("Hauteur du graphique incorrecte")
	}
}

func TestGenererGraphiqueCuisinesSansCasse(t *testing.T) {
	restaurants := []Restaurant{
		{Tags: TagsRestaurant{Cuisine: " PIZZA "}},
		{Tags: TagsRestaurant{Cuisine: "Pizza"}},
		{Tags: TagsRestaurant{Cuisine: "pizza"}},
	}

	graphique := genererGraphiqueCuisines(restaurants)

	if len(graphique.Barres) != 1 {
		t.Fatal("Une seule cuisine est attendue")
	}

	if graphique.Barres[0].Cuisine != "pizza" ||
		graphique.Barres[0].Nombre != 3 {
		t.Fatal("Normalisation des cuisines incorrecte")
	}
}

func TestGenererGraphiqueCuisinesDoublons(t *testing.T) {
	restaurants := []Restaurant{
		{Tags: TagsRestaurant{Cuisine: "pizza;PIZZA;pizza"}},
	}

	graphique := genererGraphiqueCuisines(restaurants)

	if len(graphique.Barres) != 1 {
		t.Fatal("Une seule barre est attendue")
	}

	if graphique.Barres[0].Nombre != 1 {
		t.Fatal("Un restaurant ne doit pas être compté plusieurs fois pour la même cuisine")
	}
}

func TestGenererGraphiqueCuisinesEgalite(t *testing.T) {
	restaurants := []Restaurant{
		{Tags: TagsRestaurant{Cuisine: "pizza"}},
		{Tags: TagsRestaurant{Cuisine: "italian"}},
		{Tags: TagsRestaurant{Cuisine: "french"}},
	}

	graphique := genererGraphiqueCuisines(restaurants)

	attendu := []string{"french", "italian", "pizza"}

	if len(graphique.Barres) != len(attendu) {
		t.Fatal("Nombre de barres incorrect")
	}

	for i, barre := range graphique.Barres {
		if barre.Cuisine != attendu[i] {
			t.Fatal("Ordre alphabétique incorrect")
		}
	}
}

func TestGenererGraphiqueCuisinesLimite(t *testing.T) {
	cuisines := []string{
		"pizza",
		"italian",
		"french",
		"japanese",
		"chinese",
		"indian",
		"african",
		"burger",
		"kebab",
		"mexican",
	}

	restaurants := []Restaurant{}

	for _, cuisine := range cuisines {
		restaurants = append(restaurants, Restaurant{
			Tags: TagsRestaurant{
				Cuisine: cuisine,
			},
		})
	}

	graphique := genererGraphiqueCuisines(restaurants)

	if len(graphique.Barres) != 8 {
		t.Fatal("Le graphique doit contenir au maximum huit barres")
	}

	attendu := []string{
		"african",
		"burger",
		"chinese",
		"french",
		"indian",
		"italian",
		"japanese",
		"kebab",
	}

	for i, barre := range graphique.Barres {
		if barre.Cuisine != attendu[i] {
			t.Fatal("Sélection des cuisines incorrecte")
		}
	}
}

func TestGenererGraphiqueCuisinesAbsentes(t *testing.T) {
	restaurants := []Restaurant{
		{Tags: TagsRestaurant{Cuisine: ""}},
		{Tags: TagsRestaurant{Cuisine: "   "}},
		{Tags: TagsRestaurant{Cuisine: ";;"}},
	}

	graphique := genererGraphiqueCuisines(restaurants)

	if len(graphique.Barres) != 0 {
		t.Fatal("Aucune barre ne doit être générée")
	}
}

func TestGenererGraphiqueCuisinesVide(t *testing.T) {
	graphique := genererGraphiqueCuisines(nil)

	if len(graphique.Barres) != 0 {
		t.Fatal("Le graphique doit être vide")
	}

	if graphique.Largeur != 720 {
		t.Fatal("Largeur incorrecte")
	}

	if graphique.Hauteur != 24 {
		t.Fatal("Hauteur incorrecte")
	}
}

// --- restaurants_handler_test.go ---

type transportRestaurantsHandlerTest struct {
	Statut int
	Corps  string
}

func (transport transportRestaurantsHandlerTest) RoundTrip(
	requete *http.Request,
) (*http.Response, error) {

	if requete.URL.String() != adresseOverpass {
		return nil, fmt.Errorf("Adresse API inattendue")
	}

	if requete.Method != http.MethodPost {
		return nil, fmt.Errorf("Méthode HTTP inattendue")
	}

	return &http.Response{
		StatusCode: transport.Statut,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(transport.Corps)),
		Request:    requete,
	}, nil
}

func preparerRestaurantsHandlerTest(t *testing.T, statut int) {
	t.Helper()

	ville := "VilleTestHandler"

	ancienneValeur, existait := lireCacheNominatim(ville)

	enregistrerCacheNominatim(ville, 48.8566, 2.3522)

	ancienTransport := http.DefaultTransport

	t.Cleanup(func() {
		http.DefaultTransport = ancienTransport

		if existait {
			enregistrerCacheNominatim(
				ville,
				ancienneValeur.Latitude,
				ancienneValeur.Longitude,
			)
		} else {
			mutexCacheNominatim.Lock()
			delete(cacheNominatim, normaliserVille(ville))
			mutexCacheNominatim.Unlock()
		}
	})

	restaurants := []Restaurant{}

	for i := 12; i >= 1; i-- {
		restaurants = append(restaurants, Restaurant{
			ID:        int64(i),
			Latitude:  48.8566,
			Longitude: 2.3522,
			Tags: TagsRestaurant{
				Nom:     fmt.Sprintf("Pizza %02d", i),
				Cuisine: "italian;pizza",
			},
		})
	}

	restaurants = append(restaurants, Restaurant{
		ID:        13,
		Latitude:  48.8566,
		Longitude: 2.3522,
		Tags: TagsRestaurant{
			Nom:     "Le Gourmet",
			Cuisine: "french",
		},
	})

	donnees, err := json.Marshal(ReponseRestaurants{
		Elements: restaurants,
	})

	if err != nil {
		t.Fatal(err)
	}

	http.DefaultTransport = transportRestaurantsHandlerTest{
		Statut: statut,
		Corps:  string(donnees),
	}
}

func TestRestaurantsHandlerAccueil(t *testing.T) {
	requete := httptest.NewRequest(
		http.MethodGet,
		"/restaurants",
		nil,
	)

	reponse := httptest.NewRecorder()

	restaurantsHandler(reponse, requete)

	if reponse.Code != http.StatusOK {
		t.Fatalf("Statut HTTP incorrect : %d", reponse.Code)
	}

	if !strings.Contains(
		reponse.Body.String(),
		"Explorez les restaurants",
	) {
		t.Fatal("Le message de bienvenue est absent")
	}

	if !strings.Contains(
		reponse.Header().Get("Content-Type"),
		"text/html",
	) {
		t.Fatal("Type de contenu incorrect")
	}
}

func TestRestaurantsHandlerMethodeInterdite(t *testing.T) {
	requete := httptest.NewRequest(
		http.MethodPost,
		"/restaurants",
		nil,
	)

	reponse := httptest.NewRecorder()

	restaurantsHandler(reponse, requete)

	if reponse.Code != http.StatusMethodNotAllowed {
		t.Fatalf("Statut HTTP incorrect : %d", reponse.Code)
	}

	if reponse.Header().Get("Allow") != http.MethodGet {
		t.Fatal("En-tête Allow incorrect")
	}
}

func TestRestaurantsHandlerRecherche(t *testing.T) {
	preparerRestaurantsHandlerTest(t, http.StatusOK)

	requete := httptest.NewRequest(
		http.MethodGet,
		"/restaurants?ville=VilleTestHandler",
		nil,
	)

	reponse := httptest.NewRecorder()

	restaurantsHandler(reponse, requete)

	if reponse.Code != http.StatusOK {
		t.Fatalf("Statut HTTP incorrect : %d", reponse.Code)
	}

	contenu := reponse.Body.String()

	if !strings.Contains(contenu, "Résultats à VilleTestHandler") {
		t.Fatal("Titre des résultats absent")
	}

	nombreCartes := strings.Count(
		contenu,
		`<article class="restaurant-carte">`,
	)

	if nombreCartes != 10 {
		t.Fatalf("Nombre de cartes incorrect : %d", nombreCartes)
	}

	if !strings.Contains(contenu, "<svg") {
		t.Fatal("Graphique SVG absent")
	}

	if !strings.Contains(contenu, "Suivant") {
		t.Fatal("Bouton de pagination absent")
	}
}

func TestRestaurantsHandlerFiltresTriPagination(t *testing.T) {
	preparerRestaurantsHandlerTest(t, http.StatusOK)

	requete := httptest.NewRequest(
		http.MethodGet,
		"/restaurants?ville=VilleTestHandler&nom=Pizza&cuisine=pizza&tri=nom&page=2",
		nil,
	)

	reponse := httptest.NewRecorder()

	restaurantsHandler(reponse, requete)

	if reponse.Code != http.StatusOK {
		t.Fatalf("Statut HTTP incorrect : %d", reponse.Code)
	}

	contenu := reponse.Body.String()

	nombreCartes := strings.Count(
		contenu,
		`<article class="restaurant-carte">`,
	)

	if nombreCartes != 2 {
		t.Fatalf("Deux cartes attendues, obtenu %d", nombreCartes)
	}

	position11 := strings.Index(contenu, "<h3>Pizza 11</h3>")
	position12 := strings.Index(contenu, "<h3>Pizza 12</h3>")

	if position11 == -1 || position12 == -1 ||
		position11 >= position12 {
		t.Fatal("Tri alphabétique incorrect")
	}

	if strings.Contains(contenu, "<h3>Le Gourmet</h3>") {
		t.Fatal("Le filtre est incorrect")
	}

	if !strings.Contains(contenu, "Précédent") {
		t.Fatal("Bouton précédent absent")
	}

	if !strings.Contains(contenu, "pizza : 12 restaurant(s)") {
		t.Fatal("Le graphique doit représenter tous les résultats filtrés")
	}
}

func TestRestaurantsHandlerAucunResultat(t *testing.T) {
	preparerRestaurantsHandlerTest(t, http.StatusOK)

	requete := httptest.NewRequest(
		http.MethodGet,
		"/restaurants?ville=VilleTestHandler&nom=Inexistant",
		nil,
	)

	reponse := httptest.NewRecorder()

	restaurantsHandler(reponse, requete)

	if reponse.Code != http.StatusOK {
		t.Fatalf("Statut HTTP incorrect : %d", reponse.Code)
	}

	contenu := reponse.Body.String()

	if !strings.Contains(contenu, "Aucun restaurant") {
		t.Fatal("Message d'absence de résultats manquant")
	}

	if strings.Contains(contenu, "<svg") {
		t.Fatal("Aucun graphique ne doit être affiché")
	}
}

func TestRestaurantsHandlerErreurAPI(t *testing.T) {
	preparerRestaurantsHandlerTest(
		t,
		http.StatusInternalServerError,
	)

	requete := httptest.NewRequest(
		http.MethodGet,
		"/restaurants?ville=VilleTestHandler",
		nil,
	)

	reponse := httptest.NewRecorder()

	restaurantsHandler(reponse, requete)

	if reponse.Code != http.StatusBadGateway {
		t.Fatalf("Statut HTTP incorrect : %d", reponse.Code)
	}

	if !strings.Contains(
		reponse.Body.String(),
		"Impossible de récupérer les restaurants",
	) {
		t.Fatal("Message d'erreur absent")
	}
}

func TestDistanceRestaurantAffichee(t *testing.T) {
	distanceZero := 0.0
	distanceCourte := 450.0
	distanceLongue := 1500.0

	tests := []struct {
		nom      string
		distance *float64
		attendu  string
	}{
		{"Inconnue", nil, "Distance inconnue"},
		{"Zero", &distanceZero, "0 m"},
		{"Metres", &distanceCourte, "450 m"},
		{"Kilometres", &distanceLongue, "1.5 km"},
	}

	for _, test := range tests {
		t.Run(test.nom, func(t *testing.T) {
			restaurant := Restaurant{
				DistanceMetres: test.distance,
			}

			resultat := distanceRestaurantAffichee(restaurant)

			if resultat != test.attendu {
				t.Fatalf(
					"Distance incorrecte : obtenu %s, attendu %s",
					resultat,
					test.attendu,
				)
			}
		})
	}
}

// --- restaurants_integration_test.go ---

type transportOverpassDistanceTest struct{}

func (transportOverpassDistanceTest) RoundTrip(requete *http.Request) (*http.Response, error) {
	if requete.URL.String() != adresseOverpass {
		return nil, fmt.Errorf("Adresse Overpass inattendue")
	}

	if requete.Method != http.MethodPost {
		return nil, fmt.Errorf("Méthode HTTP inattendue")
	}

	donnees := `{
        "elements": [
            {
                "id": 1,
                "lat": 0,
                "lon": 2,
                "tags": {
                    "name": "Restaurant A"
                }
            },
            {
                "id": 2,
                "lat": 0,
                "lon": 3,
                "tags": {
                    "name": "Restaurant B"
                }
            },
            {
                "id": 3,
                "tags": {
                    "name": "Restaurant C"
                }
            }
        ]
    }`

	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(donnees)),
		Request:    requete,
	}, nil
}

func TestIntegrationDistancesRestaurants(t *testing.T) {
	ancienTransport := http.DefaultTransport

	t.Cleanup(func() {
		http.DefaultTransport = ancienTransport
	})

	http.DefaultTransport = transportOverpassDistanceTest{}

	resultat, err := recupererRestaurantsParCoordonnees(0, 2, 150000)

	if err != nil {
		t.Fatalf("Erreur de récupération : %v", err)
	}

	if len(resultat.Elements) != 3 {
		t.Fatalf(
			"Nombre de restaurants incorrect : obtenu %d, attendu 3",
			len(resultat.Elements),
		)
	}

	premier := resultat.Elements[0]

	if premier.DistanceMetres == nil {
		t.Fatal("La distance du premier restaurant est absente")
	}

	if *premier.DistanceMetres != 0 {
		t.Fatal("La distance du premier restaurant doit être égale à 0")
	}

	deuxieme := resultat.Elements[1]

	if deuxieme.DistanceMetres == nil {
		t.Fatal("La distance du deuxième restaurant est absente")
	}

	distance := *deuxieme.DistanceMetres

	if math.IsNaN(distance) || math.Abs(distance-111195.0) > 1.0 {
		t.Fatalf("Distance incorrecte : %f", distance)
	}

	troisieme := resultat.Elements[2]

	if troisieme.DistanceMetres != nil {
		t.Fatal("La distance du troisième restaurant doit rester nil")
	}
}

// --- restaurants_json_test.go ---

func TestDecoderRestaurantsInformations(t *testing.T) {
	donnees := []byte(`{
        "elements": [
            {
                "type": "node",
                "id": 123456,
                "lat": 48.8566,
                "lon": 2.3522,
                "tags": {
                    "name": "Le Gourmet",
                    "cuisine": "french",
                    "opening_hours": "Mo-Su 12:00-22:00",
                    "addr:housenumber": "12",
                    "addr:street": "Rue de la République",
                    "addr:postcode": "75001",
                    "addr:city": "Paris",
                    "phone": "+33 1 XX XX XX XX",
                    "contact:phone": "+33 6 XX XX XX XX",
                    "website": "https://restaurant.example",
                    "contact:website": "https://contact.example"
                }
            }
        ]
    }`)

	var resultat ReponseRestaurants

	err := decoderRestaurants(donnees, &resultat)

	if err != nil {
		t.Fatal(err)
	}

	if len(resultat.Elements) != 1 {
		t.Fatal("Un seul restaurant est attendu")
	}

	restaurant := resultat.Elements[0]

	attendu := TagsRestaurant{
		Nom:              "Le Gourmet",
		Cuisine:          "french",
		Horaires:         "Mo-Su 12:00-22:00",
		NumeroRue:        "12",
		Rue:              "Rue de la République",
		CodePostal:       "75001",
		Ville:            "Paris",
		Telephone:        "+33 1 XX XX XX XX",
		TelephoneContact: "+33 6 XX XX XX XX",
		SiteWeb:          "https://restaurant.example",
		SiteWebContact:   "https://contact.example",
	}

	if restaurant.Tags != attendu {
		t.Fatalf(
			"Informations incorrectes : obtenu %+v, attendu %+v",
			restaurant.Tags,
			attendu,
		)
	}
}
func TestDecoderRestaurantsInformationsAbsentes(t *testing.T) {
	donnees := []byte(`{
        "elements": [
            {
                "type": "node",
                "id": 123456,
                "lat": 48.8566,
                "lon": 2.3522,
                "tags": {
                    "name": "Le Gourmet"
                }
            }
        ]
    }`)

	var resultat ReponseRestaurants

	err := decoderRestaurants(donnees, &resultat)

	if err != nil {
		t.Fatal(err)
	}

	if len(resultat.Elements) != 1 {
		t.Fatal("Un seul restaurant est attendu")
	}

	restaurant := resultat.Elements[0]

	attendu := TagsRestaurant{
		Nom: "Le Gourmet",
	}

	if restaurant.Tags != attendu {
		t.Fatalf(
			"Informations incorrectes : obtenu %+v, attendu %+v",
			restaurant.Tags,
			attendu,
		)
	}
}

// --- restaurants_nominatim_direct_test.go ---

func TestGeocoderVilleEnDirect(t *testing.T) {
	if os.Getenv("TEST_NOMINATIM") != "1" {
		t.Skip("Test Internet Nominatim désactivé")
	}

	ville := "Lyon"

	if _, existe := lireCacheNominatim(ville); existe {
		t.Fatal("Lyon doit être absent du cache avant le test")
	}

	t.Cleanup(func() {
		mutexCacheNominatim.Lock()
		defer mutexCacheNominatim.Unlock()

		delete(cacheNominatim, normaliserVille(ville))
	})

	latitude, longitude, err := geocoderVille(ville)

	if err != nil {
		t.Fatalf("Erreur Nominatim : %v", err)
	}

	if !(latitude >= 45.6 && latitude <= 45.9 &&
		longitude >= 4.7 && longitude <= 5.0) {
		t.Fatalf(
			"Coordonnées inattendues : %f, %f",
			latitude,
			longitude,
		)
	}

	t.Logf("Ville recherchée : %s", ville)
	t.Logf("Latitude : %f", latitude)
	t.Logf("Longitude : %f", longitude)
	t.Log("Géocodage réussi")

	t.Log("Données © contributeurs OpenStreetMap")
	t.Log("https://www.openstreetmap.org/copyright")
}

// --- restaurants_pagination_test.go ---

func restaurantsPourTestsPagination(nombre int) []Restaurant {
	var restaurants []Restaurant

	for i := 0; i < nombre; i++ {
		restaurants = append(restaurants, Restaurant{
			ID: int64(i + 1),
		})
	}

	return restaurants
}

func TestPaginerRestaurants(t *testing.T) {
	tests := []struct {
		nom          string
		total        int
		page         int
		taille       int
		pageAttendue int
		totalPages   int
		nombre       int
		premierID    int64
		precedente   int
		suivante     int
	}{
		{"PremierePage", 23, 1, 10, 1, 3, 10, 1, 0, 2},
		{"DeuxiemePage", 23, 2, 10, 2, 3, 10, 11, 1, 3},
		{"DernierePage", 23, 3, 10, 3, 3, 3, 21, 2, 0},
		{"PageNegative", 23, -2, 10, 1, 3, 10, 1, 0, 2},
		{"PageTropGrande", 23, 99, 10, 3, 3, 3, 21, 2, 0},
		{"TailleZero", 23, 1, 0, 1, 3, 10, 1, 0, 2},
		{"TailleNegative", 23, 1, -5, 1, 3, 10, 1, 0, 2},
		{"ListeVide", 0, 1, 10, 1, 1, 0, 0, 0, 0},
		{"DivisionExacte", 20, 2, 10, 2, 2, 10, 11, 1, 0},
		{"PageUnique", 5, 1, 10, 1, 1, 5, 1, 0, 0},
	}

	for _, test := range tests {
		t.Run(test.nom, func(t *testing.T) {
			restaurants := restaurantsPourTestsPagination(test.total)

			resultat := paginerRestaurants(
				restaurants,
				test.page,
				test.taille,
			)

			if resultat.PageActuelle != test.pageAttendue {
				t.Fatalf(
					"Page incorrecte : obtenu %d, attendu %d",
					resultat.PageActuelle,
					test.pageAttendue,
				)
			}

			if resultat.TotalPages != test.totalPages {
				t.Fatalf(
					"Total des pages incorrect : obtenu %d, attendu %d",
					resultat.TotalPages,
					test.totalPages,
				)
			}

			if resultat.TotalResultats != test.total {
				t.Fatal("Nombre total de résultats incorrect")
			}

			if len(resultat.Restaurants) != test.nombre {
				t.Fatalf(
					"Nombre de restaurants incorrect : obtenu %d, attendu %d",
					len(resultat.Restaurants),
					test.nombre,
				)
			}

			for i, restaurant := range resultat.Restaurants {
				idAttendu := test.premierID + int64(i)

				if restaurant.ID != idAttendu {
					t.Fatalf(
						"ID incorrect : obtenu %d, attendu %d",
						restaurant.ID,
						idAttendu,
					)
				}
			}

			if resultat.PagePrecedente != test.precedente {
				t.Fatal("Page précédente incorrecte")
			}

			if resultat.PageSuivante != test.suivante {
				t.Fatal("Page suivante incorrecte")
			}

			if resultat.APrecedente != (test.precedente != 0) {
				t.Fatal("APrecedente incorrect")
			}

			if resultat.ASuivante != (test.suivante != 0) {
				t.Fatal("ASuivante incorrect")
			}
		})
	}
}

// --- restaurants_siteweb_test.go ---

func TestSiteWebValideHTTPS(t *testing.T) {
	site := "https://restaurant.example"

	resultat := siteWebValide(site)

	if !resultat {
		t.Fatal("Une URL HTTPS valide doit être acceptée")
	}
}

func TestSiteWebValideHTTP(t *testing.T) {
	site := "http://restaurant.example"

	resultat := siteWebValide(site)

	if !resultat {
		t.Fatal("Une URL HTTP valide doit être acceptée")
	}
}

func TestSiteWebValideFTP(t *testing.T) {
	site := "ftp://restaurant.example"

	resultat := siteWebValide(site)

	if resultat {
		t.Fatal("Une URL FTP doit être rejetée")
	}
}

func TestSiteWebValideJavaScript(t *testing.T) {
	site := "javascript:alert(1)"

	resultat := siteWebValide(site)

	if resultat {
		t.Fatal("Une URL JavaScript doit être rejetée")
	}
}

func TestSiteWebValideSansHote(t *testing.T) {
	site := "https://"

	resultat := siteWebValide(site)

	if resultat {
		t.Fatal("Une URL sans nom d'hôte doit être rejetée")
	}
}

func TestSiteWebValideAvecIdentifiants(t *testing.T) {
	site := "https://admin:secret@restaurant.example"

	resultat := siteWebValide(site)

	if resultat {
		t.Fatal("Une URL contenant des identifiants doit être rejetée")
	}
}

func TestSiteWebValideVide(t *testing.T) {
	site := ""

	resultat := siteWebValide(site)

	if resultat {
		t.Fatal("Une URL vide doit être rejetée")
	}
}

func TestSiteWebRestaurantPrincipal(t *testing.T) {
	restaurant := Restaurant{
		Tags: TagsRestaurant{
			SiteWeb:        "https://restaurant.example",
			SiteWebContact: "https://contact.example",
		},
	}

	resultat := siteWebRestaurant(restaurant)

	attendu := "https://restaurant.example"

	if resultat != attendu {
		t.Fatalf(
			"Site Internet incorrect : obtenu %q, attendu %q",
			resultat,
			attendu,
		)
	}
}

func TestSiteWebRestaurantAlternatif(t *testing.T) {
	restaurant := Restaurant{
		Tags: TagsRestaurant{
			SiteWebContact: "https://contact.example",
		},
	}

	resultat := siteWebRestaurant(restaurant)

	attendu := "https://contact.example"

	if resultat != attendu {
		t.Fatalf(
			"Site Internet incorrect : obtenu %q, attendu %q",
			resultat,
			attendu,
		)
	}
}

func TestSiteWebRestaurantPrincipalInvalide(t *testing.T) {
	restaurant := Restaurant{
		Tags: TagsRestaurant{
			SiteWeb:        "ftp://restaurant.example",
			SiteWebContact: "https://contact.example",
		},
	}

	resultat := siteWebRestaurant(restaurant)

	attendu := "https://contact.example"

	if resultat != attendu {
		t.Fatalf(
			"Site Internet incorrect : obtenu %q, attendu %q",
			resultat,
			attendu,
		)
	}
}

func TestSiteWebRestaurantDeuxInvalides(t *testing.T) {
	restaurant := Restaurant{
		Tags: TagsRestaurant{
			SiteWeb:        "ftp://restaurant.example",
			SiteWebContact: "javascript:alert(1)",
		},
	}

	resultat := siteWebRestaurant(restaurant)

	if resultat != "" {
		t.Fatalf(
			"Un site Internet vide est attendu, obtenu %q",
			resultat,
		)
	}
}

func TestSiteWebRestaurantAbsent(t *testing.T) {
	restaurant := Restaurant{}

	resultat := siteWebRestaurant(restaurant)

	if resultat != "" {
		t.Fatalf(
			"Un site Internet vide est attendu, obtenu %q",
			resultat,
		)
	}
}

func TestSiteWebRestaurantAvecEspaces(t *testing.T) {
	restaurant := Restaurant{
		Tags: TagsRestaurant{
			SiteWeb:        "   ",
			SiteWebContact: "  https://contact.example  ",
		},
	}

	resultat := siteWebRestaurant(restaurant)

	attendu := "https://contact.example"

	if resultat != attendu {
		t.Fatalf(
			"Site Internet incorrect : obtenu %q, attendu %q",
			resultat,
			attendu,
		)
	}
}

// --- restaurants_telephone_test.go ---

func TestTelephoneRestaurantPrincipal(t *testing.T) {
	restaurant := Restaurant{
		Tags: TagsRestaurant{
			Telephone: "+33 1 XX XX XX XX",
		},
	}

	resultat := telephoneRestaurant(restaurant)

	attendu := "+33 1 XX XX XX XX"

	if resultat != attendu {
		t.Fatalf(
			"Téléphone incorrect : obtenu %q, attendu %q",
			resultat,
			attendu,
		)
	}
}

func TestTelephoneRestaurantAlternatif(t *testing.T) {
	restaurant := Restaurant{
		Tags: TagsRestaurant{
			TelephoneContact: "+33 4 XX XX XX XX",
		},
	}

	resultat := telephoneRestaurant(restaurant)

	attendu := "+33 4 XX XX XX XX"

	if resultat != attendu {
		t.Fatalf(
			"Téléphone incorrect : obtenu %q, attendu %q",
			resultat,
			attendu,
		)
	}
}

func TestTelephoneRestaurantPriorite(t *testing.T) {
	restaurant := Restaurant{
		Tags: TagsRestaurant{
			Telephone:        "+33 1 XX XX XX XX",
			TelephoneContact: "+33 4 XX XX XX XX",
		},
	}

	resultat := telephoneRestaurant(restaurant)

	attendu := "+33 1 XX XX XX XX"

	if resultat != attendu {
		t.Fatalf(
			"Téléphone incorrect : obtenu %q, attendu %q",
			resultat,
			attendu,
		)
	}
}

func TestTelephoneRestaurantAbsent(t *testing.T) {
	restaurant := Restaurant{}

	resultat := telephoneRestaurant(restaurant)

	if resultat != "" {
		t.Fatalf(
			"Un téléphone vide est attendu, obtenu %q",
			resultat,
		)
	}
}

func TestTelephoneRestaurantAvecEspaces(t *testing.T) {
	restaurant := Restaurant{
		Tags: TagsRestaurant{
			Telephone:        "   ",
			TelephoneContact: "  +33 4 XX XX XX XX  ",
		},
	}

	resultat := telephoneRestaurant(restaurant)

	attendu := "+33 4 XX XX XX XX"

	if resultat != attendu {
		t.Fatalf(
			"Téléphone incorrect : obtenu %q, attendu %q",
			resultat,
			attendu,
		)
	}
}

// --- restaurants_test.go ---

func TestDecoderRestaurants(t *testing.T) {
	donnees, err := os.ReadFile("export.json")

	if err != nil {
		t.Fatal(err)
	}

	var resultat ReponseRestaurants

	err = decoderRestaurants(donnees, &resultat)

	if err != nil {
		t.Fatal(err)
	}

	if len(resultat.Elements) == 0 {
		t.Fatal("Aucun restaurant trouvé")
	}

	if resultat.Elements[0].Tags.Nom != "Uno" {
		t.Fatalf("Nom incorrect : %s", resultat.Elements[0].Tags.Nom)
	}

	if resultat.Elements[0].Tags.Cuisine != "italian;pizza" {
		t.Fatalf("Cuisine incorrecte : %s", resultat.Elements[0].Tags.Cuisine)
	}

	if resultat.Elements[0].Tags.Horaires != "Mo-Su 12:00-00:00" {
		t.Fatalf("Horaires incorrects : %s", resultat.Elements[0].Tags.Horaires)
	}
	if resultat.Elements[0].Latitude != 48.8618492 {
		t.Fatalf("Latitude incorrecte : %.7f", resultat.Elements[0].Latitude)
	}

	if resultat.Elements[0].Longitude != 2.3434997 {
		t.Fatalf("Longitude incorrecte : %.7f", resultat.Elements[0].Longitude)
	}
}

func TestReponseOverpassSansReponse(t *testing.T) {
	if reponseOverpassValide(nil) {
		t.Fatal("Une réponse absente ne doit pas être valide")
	}
}

func TestReponseOverpassOK(t *testing.T) {
	reponse := &http.Response{
		StatusCode: http.StatusOK,
	}

	if !reponseOverpassValide(reponse) {
		t.Fatal("Une réponse HTTP 200 doit être valide")
	}
}

func TestReponseOverpassErreur500(t *testing.T) {
	reponse := &http.Response{
		StatusCode: http.StatusInternalServerError,
	}

	if reponseOverpassValide(reponse) {
		t.Fatal("Une réponse HTTP 500 ne doit pas être valide")
	}
}

func TestRecupererRestaurantsEnDirect(t *testing.T) {
	if os.Getenv("TEST_OVERPASS") != "1" {
		t.Skip("Test Internet désactivé")
	}

	resultat, err := recupererRestaurantsOverpass()

	if err != nil {
		t.Fatalf("Erreur Overpass API : %v", err)
	}

	if len(resultat.Elements) == 0 {
		t.Fatal("Aucun restaurant récupéré depuis Overpass")
	}
}

func TestConstruireRequeteOverpass(t *testing.T) {
	requete := construireRequeteOverpass(48.8566, 2.3522, 5000)

	attendu := "around:5000,48.856600,2.352200"

	if !strings.Contains(requete, attendu) {
		t.Fatalf("Requête incorrecte : %s", requete)
	}
}

func TestConstruireURLNominatim(t *testing.T) {
	ancienneAdresse := adresseNominatim

	t.Cleanup(func() {
		adresseNominatim = ancienneAdresse
	})

	adresseNominatim = "https://nominatim.openstreetmap.org/search"

	adresse := construireURLNominatim("Lyon")

	attendu := "https://nominatim.openstreetmap.org/search?city=Lyon&countrycodes=fr&format=json&limit=1"

	if adresse != attendu {
		t.Fatalf("URL incorrecte : %s", adresse)
	}
}

func TestReponseNominatimOK(t *testing.T) {
	reponse := &http.Response{
		StatusCode: http.StatusOK,
	}

	if !reponseNominatimValide(reponse) {
		t.Fatal("Une réponse Nominatim HTTP 200 doit être valide")
	}
}

func TestReponseNominatimErreur429(t *testing.T) {
	reponse := &http.Response{
		StatusCode: http.StatusTooManyRequests,
	}

	if reponseNominatimValide(reponse) {
		t.Fatal("Une réponse Nominatim HTTP 429 ne doit pas être valide")
	}
}
func TestReponseNominatimSansReponse(t *testing.T) {
	if reponseNominatimValide(nil) {
		t.Fatal("Une réponse Nominatim absente ne doit pas être valide")
	}
}

func TestDecoderNominatim(t *testing.T) {
	donnees := []byte(`[
        {
            "lat": "45.7640",
            "lon": "4.8357",
            "display_name": "Lyon, France"
        }
    ]`)

	var resultat []ResultatNominatim

	err := decoderNominatim(donnees, &resultat)

	if err != nil {
		t.Fatal(err)
	}

	if len(resultat) != 1 {
		t.Fatal("Un seul résultat est attendu")
	}

	if resultat[0].Latitude != "45.7640" {
		t.Fatal("Latitude incorrecte")
	}

	if resultat[0].Longitude != "4.8357" {
		t.Fatal("Longitude incorrecte")
	}

	if resultat[0].Nom != "Lyon, France" {
		t.Fatal("Nom incorrect")
	}
}

func TestVilleIntrouvable(t *testing.T) {
	resultat := []ResultatNominatim{}

	if villeTrouvee(resultat) {
		t.Fatal("Une liste vide ne doit pas correspondre à une ville trouvée")
	}
}

func TestVilleTrouvee(t *testing.T) {
	resultat := []ResultatNominatim{
		{
			Latitude:  "45.7640",
			Longitude: "4.8357",
			Nom:       "Lyon, France",
		},
	}

	if !villeTrouvee(resultat) {
		t.Fatal("Une liste non vide doit correspondre à une ville trouvée")
	}
}

func TestConvertirCoordonnees(t *testing.T) {
	resultat := ResultatNominatim{
		Latitude:  "45.7640",
		Longitude: "4.8357",
		Nom:       "Lyon, France",
	}

	latitude, longitude, err := convertirCoordonnees(resultat)

	if err != nil {
		t.Fatal(err)
	}

	if latitude != 45.7640 {
		t.Fatal("Latitude incorrecte")
	}

	if longitude != 4.8357 {
		t.Fatal("Longitude incorrecte")
	}
}

func TestConvertirLatitudeInvalide(t *testing.T) {
	resultat := ResultatNominatim{
		Latitude:  "Lyon",
		Longitude: "4.8357",
		Nom:       "Lyon, France",
	}

	_, _, err := convertirCoordonnees(resultat)

	if err == nil {
		t.Fatal("Une latitude invalide doit provoquer une erreur")
	}
}

func TestConvertirLongitudeInvalide(t *testing.T) {
	resultat := ResultatNominatim{
		Latitude:  "45.7640",
		Longitude: "incorrecte",
		Nom:       "Lyon, France",
	}

	_, _, err := convertirCoordonnees(resultat)

	if err == nil {
		t.Fatal("Une longitude invalide doit provoquer une erreur")
	}
}

func TestLatitudeHorsLimites(t *testing.T) {
	resultat := ResultatNominatim{
		Latitude:  "120",
		Longitude: "4.8357",
		Nom:       "Ville test",
	}

	_, _, err := convertirCoordonnees(resultat)

	if err == nil {
		t.Fatal("Une latitude supérieure à 90 doit provoquer une erreur")
	}
}

func TestLongitudeHorsLimites(t *testing.T) {
	resultat := ResultatNominatim{
		Latitude:  "45.7640",
		Longitude: "200",
		Nom:       "Ville test",
	}

	_, _, err := convertirCoordonnees(resultat)

	if err == nil {
		t.Fatal("Une longitude supérieure à 180 doit provoquer une erreur")
	}
}

func TestGeocoderVilleVide(t *testing.T) {
	_, _, err := geocoderVille("   ")

	if err == nil {
		t.Fatal("Un nom de ville vide doit provoquer une erreur")
	}
}

func TestNormaliserVille(t *testing.T) {
	resultat := normaliserVille("   LYON   ")

	attendu := "lyon"

	if resultat != attendu {
		t.Fatalf("Normalisation incorrecte : %q", resultat)
	}
}

func TestCacheNominatim(t *testing.T) {
	enregistrerCacheNominatim("Lyon", 45.7640, 4.8357)

	t.Cleanup(func() {
		mutexCacheNominatim.Lock()
		defer mutexCacheNominatim.Unlock()

		delete(cacheNominatim, "lyon")
	})

	coordonnees, existe := lireCacheNominatim("LYON")

	if !existe {
		t.Fatal("Lyon doit être présent dans le cache")
	}

	if coordonnees.Latitude != 45.7640 {
		t.Fatal("Latitude incorrecte dans le cache")
	}

	if coordonnees.Longitude != 4.8357 {
		t.Fatal("Longitude incorrecte dans le cache")
	}
}

func TestCacheNominatimVilleAbsente(t *testing.T) {
	coordonnees, existe := lireCacheNominatim("VilleInconnueTest")

	if existe {
		t.Fatal("Cette ville ne doit pas être présente dans le cache")
	}

	if coordonnees.Latitude != 0 || coordonnees.Longitude != 0 {
		t.Fatal("Les coordonnées doivent être égales à zéro")
	}
}

func TestGeocoderVilleAvecCache(t *testing.T) {
	enregistrerCacheNominatim("Paris", 48.8566, 2.3522)

	t.Cleanup(func() {
		mutexCacheNominatim.Lock()
		defer mutexCacheNominatim.Unlock()

		delete(cacheNominatim, "paris")
	})

	latitude, longitude, err := geocoderVille("   PARIS   ")

	if err != nil {
		t.Fatalf("Erreur inattendue : %v", err)
	}

	if latitude != 48.8566 {
		t.Fatal("Latitude incorrecte")
	}

	if longitude != 2.3522 {
		t.Fatal("Longitude incorrecte")
	}
}

func TestCalculerAttenteNominatim(t *testing.T) {
	resultat := calculerAttenteNominatim(400 * time.Millisecond)

	attendu := 600 * time.Millisecond

	if resultat != attendu {
		t.Fatalf("Attente incorrecte : obtenu %v, attendu %v", resultat, attendu)
	}
}
func TestCalculerAttenteNominatimUneSeconde(t *testing.T) {
	resultat := calculerAttenteNominatim(time.Second)

	if resultat != 0 {
		t.Fatalf("Aucune attente nécessaire : obtenu %v", resultat)
	}
}
func TestCalculerAttenteNominatimDeuxSecondes(t *testing.T) {
	resultat := calculerAttenteNominatim(2 * time.Second)

	if resultat != 0 {
		t.Fatalf("Aucune attente nécessaire : obtenu %v", resultat)
	}
}
func TestInterrogerNominatimServeurSimule(t *testing.T) {
	serveur := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			w.Write([]byte(`[
                {
                    "lat": "45.7640",
                    "lon": "4.8357",
                    "display_name": "Lyon, France"
                }
            ]`))
		},
	))

	defer serveur.Close()

	ancienneAdresse := adresseNominatim
	ancienneRequete := derniereRequeteNominatim

	adresseNominatim = serveur.URL

	t.Cleanup(func() {
		adresseNominatim = ancienneAdresse
		derniereRequeteNominatim = ancienneRequete
	})

	reponse, err := interrogerNominatim("Lyon")

	if err != nil {
		t.Fatalf("Erreur inattendue : %v", err)
	}

	defer reponse.Body.Close()

	if !reponseNominatimValide(reponse) {
		t.Fatal("La réponse du serveur simulé doit être valide")
	}
}
func TestGeocoderVilleEnregistrementCache(t *testing.T) {
	serveur := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			w.Write([]byte(`[
                {
                    "lat": "44.8378",
                    "lon": "-0.5792",
                    "display_name": "Bordeaux, France"
                }
            ]`))
		},
	))

	defer serveur.Close()

	ancienneAdresse := adresseNominatim
	ancienneRequete := derniereRequeteNominatim

	adresseNominatim = serveur.URL

	if _, existe := lireCacheNominatim("Bordeaux"); existe {
		adresseNominatim = ancienneAdresse
		t.Fatal("Bordeaux doit être absent du cache avant le test")
	}

	t.Cleanup(func() {
		adresseNominatim = ancienneAdresse
		derniereRequeteNominatim = ancienneRequete

		mutexCacheNominatim.Lock()
		defer mutexCacheNominatim.Unlock()

		delete(cacheNominatim, "bordeaux")
	})

	latitude, longitude, err := geocoderVille("Bordeaux")

	if err != nil {
		t.Fatalf("Erreur inattendue : %v", err)
	}

	if latitude != 44.8378 || longitude != -0.5792 {
		t.Fatal("Coordonnées retournées incorrectes")
	}

	coordonnees, existe := lireCacheNominatim("Bordeaux")

	if !existe {
		t.Fatal("Bordeaux doit être enregistré dans le cache")
	}

	if coordonnees.Latitude != latitude ||
		coordonnees.Longitude != longitude {
		t.Fatal("Coordonnées enregistrées incorrectes")
	}
}
func TestGeocoderVilleUneSeuleRequete(t *testing.T) {
	var nombreRequetes int32

	serveur := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&nombreRequetes, 1)

			w.Header().Set("Content-Type", "application/json")

			w.Write([]byte(`[
                {
                    "lat": "43.2965",
                    "lon": "5.3698",
                    "display_name": "Marseille, France"
                }
            ]`))
		},
	))

	defer serveur.Close()

	if _, existe := lireCacheNominatim("Marseille"); existe {
		t.Fatal("Marseille doit être absent du cache avant le test")
	}

	ancienneAdresse := adresseNominatim
	ancienneRequete := derniereRequeteNominatim

	adresseNominatim = serveur.URL

	t.Cleanup(func() {
		adresseNominatim = ancienneAdresse
		derniereRequeteNominatim = ancienneRequete

		mutexCacheNominatim.Lock()
		defer mutexCacheNominatim.Unlock()

		delete(cacheNominatim, "marseille")
	})

	latitude1, longitude1, err := geocoderVille("Marseille")

	if err != nil {
		t.Fatalf("Erreur première recherche : %v", err)
	}

	latitude2, longitude2, err := geocoderVille("MARSEILLE")

	if err != nil {
		t.Fatalf("Erreur deuxième recherche : %v", err)
	}

	if latitude1 != latitude2 || longitude1 != longitude2 {
		t.Fatal("Les coordonnées doivent être identiques")
	}

	total := atomic.LoadInt32(&nombreRequetes)

	if total != 1 {
		t.Fatalf("Une seule requête attendue, obtenu : %d", total)
	}

	t.Logf("Deux recherches, %d requête HTTP", total)
}

// --- restaurants_tri_test.go ---

func TestTrierRestaurantsParDistance(t *testing.T) {
	distanceA := 850.0
	distanceB := 150.0
	distanceC := 450.0

	restaurants := []Restaurant{
		{
			ID:             1,
			DistanceMetres: &distanceA,
		},
		{
			ID:             2,
			DistanceMetres: &distanceB,
		},
		{
			ID:             3,
			DistanceMetres: &distanceC,
		},
	}

	trierRestaurantsParDistance(restaurants)

	ordreAttendu := []int64{2, 3, 1}

	for i := range restaurants {
		if restaurants[i].ID != ordreAttendu[i] {
			t.Fatalf(
				"Restaurant incorrect à l'indice %d : obtenu %d, attendu %d",
				i,
				restaurants[i].ID,
				ordreAttendu[i],
			)
		}
	}
}
func TestTrierRestaurantsParDistanceInconnue(t *testing.T) {
	distanceB := 850.0
	distanceD := 150.0

	restaurants := []Restaurant{
		{ID: 1, DistanceMetres: nil},
		{ID: 2, DistanceMetres: &distanceB},
		{ID: 3, DistanceMetres: nil},
		{ID: 4, DistanceMetres: &distanceD},
	}

	trierRestaurantsParDistance(restaurants)

	ordreAttendu := []int64{4, 2, 1, 3}

	for i := range restaurants {
		if restaurants[i].ID != ordreAttendu[i] {
			t.Fatalf(
				"Restaurant incorrect à l'indice %d : obtenu %d, attendu %d",
				i,
				restaurants[i].ID,
				ordreAttendu[i],
			)
		}
	}
}
func TestTrierRestaurantsParDistanceStable(t *testing.T) {
	distanceA := 450.0
	distanceB := 850.0
	distanceC := 450.0
	distanceD := 150.0

	restaurants := []Restaurant{
		{ID: 1, DistanceMetres: &distanceA},
		{ID: 2, DistanceMetres: &distanceB},
		{ID: 3, DistanceMetres: &distanceC},
		{ID: 4, DistanceMetres: &distanceD},
	}

	trierRestaurantsParDistance(restaurants)

	ordreAttendu := []int64{4, 1, 3, 2}

	for i := range restaurants {
		if restaurants[i].ID != ordreAttendu[i] {
			t.Fatalf(
				"Restaurant incorrect à l'indice %d : obtenu %d, attendu %d",
				i,
				restaurants[i].ID,
				ordreAttendu[i],
			)
		}
	}
}
func TestTrierRestaurantsParDistanceZero(t *testing.T) {
	distanceA := 450.0
	distanceC := 0.0
	distanceD := 150.0

	restaurants := []Restaurant{
		{ID: 1, DistanceMetres: &distanceA},
		{ID: 2, DistanceMetres: nil},
		{ID: 3, DistanceMetres: &distanceC},
		{ID: 4, DistanceMetres: &distanceD},
	}

	trierRestaurantsParDistance(restaurants)

	ordreAttendu := []int64{3, 4, 1, 2}

	for i := range restaurants {
		if restaurants[i].ID != ordreAttendu[i] {
			t.Fatalf(
				"Restaurant incorrect à l'indice %d : obtenu %d, attendu %d",
				i,
				restaurants[i].ID,
				ordreAttendu[i],
			)
		}
	}
}
func TestTrierRestaurantsParNom(t *testing.T) {
	restaurants := []Restaurant{
		{ID: 1, Tags: TagsRestaurant{Nom: "Sakura"}},
		{ID: 2, Tags: TagsRestaurant{Nom: "Abidjan Saveurs"}},
		{ID: 3, Tags: TagsRestaurant{Nom: "Bella Italia"}},
		{ID: 4, Tags: TagsRestaurant{Nom: "Chez Marcel"}},
	}

	trierRestaurantsParNom(restaurants)

	ordreAttendu := []int64{2, 3, 4, 1}

	for i := range restaurants {
		if restaurants[i].ID != ordreAttendu[i] {
			t.Fatalf(
				"Restaurant incorrect à l'indice %d : obtenu %d, attendu %d",
				i,
				restaurants[i].ID,
				ordreAttendu[i],
			)
		}
	}
}
func TestTrierRestaurantsParNomSansCasse(t *testing.T) {
	restaurants := []Restaurant{
		{ID: 1, Tags: TagsRestaurant{Nom: "SAKURA"}},
		{ID: 2, Tags: TagsRestaurant{Nom: "abidjan Saveurs"}},
		{ID: 3, Tags: TagsRestaurant{Nom: "Bella Italia"}},
		{ID: 4, Tags: TagsRestaurant{Nom: "chez Marcel"}},
	}

	trierRestaurantsParNom(restaurants)

	ordreAttendu := []int64{2, 3, 4, 1}

	for i := range restaurants {
		if restaurants[i].ID != ordreAttendu[i] {
			t.Fatalf(
				"Restaurant incorrect à l'indice %d : obtenu %d, attendu %d",
				i,
				restaurants[i].ID,
				ordreAttendu[i],
			)
		}
	}
}
func TestTrierRestaurantsParNomStable(t *testing.T) {
	restaurants := []Restaurant{
		{ID: 1, Tags: TagsRestaurant{Nom: "Sakura"}},
		{ID: 2, Tags: TagsRestaurant{Nom: "Bella Italia"}},
		{ID: 3, Tags: TagsRestaurant{Nom: "SAKURA"}},
		{ID: 4, Tags: TagsRestaurant{Nom: "Abidjan Saveurs"}},
	}

	trierRestaurantsParNom(restaurants)

	ordreAttendu := []int64{4, 2, 1, 3}

	for i := range restaurants {
		if restaurants[i].ID != ordreAttendu[i] {
			t.Fatalf(
				"Restaurant incorrect à l'indice %d : obtenu %d, attendu %d",
				i,
				restaurants[i].ID,
				ordreAttendu[i],
			)
		}
	}
}

// --- restaurants_ville_test.go ---

func TestRecupererRestaurantsParVilleEnDirect(t *testing.T) {
	if os.Getenv("TEST_RESTAURANTS_VILLE") != "1" {
		t.Skip("Test Internet de recherche par ville désactivé")
	}

	ville := "Lille"
	rayonMetres := 1500

	resultat, err := recupererRestaurantsParVille(
		ville,
		rayonMetres,
	)

	if err != nil {
		t.Fatalf("Erreur de recherche : %v", err)
	}

	if len(resultat.Elements) == 0 {
		t.Fatal("Aucun restaurant trouvé")
	}

	t.Logf("Ville recherchée : %s", ville)
	t.Logf("Rayon de recherche : %d mètres", rayonMetres)
	t.Logf("Nombre de restaurants : %d", len(resultat.Elements))

	for i, restaurant := range resultat.Elements {
		if i >= 5 {
			break
		}

		t.Logf(
			"Restaurant %d : %s",
			i+1,
			restaurant.Tags.Nom,
		)
	}

	t.Log("Recherche par ville réussie")
	t.Log("Données © contributeurs OpenStreetMap")
	t.Log("https://www.openstreetmap.org/copyright")
}

// ==================================================
// TESTS DU CACHE OVERPASS
// ==================================================

type transportCacheRestaurantsTest struct {
	Base   http.RoundTripper
	Appels int32
	Delai  time.Duration
}

func (transport *transportCacheRestaurantsTest) RoundTrip(
	requete *http.Request,
) (*http.Response, error) {

	atomic.AddInt32(&transport.Appels, 1)

	if transport.Delai > 0 {
		time.Sleep(transport.Delai)
	}

	return transport.Base.RoundTrip(requete)
}

func preparerCacheRestaurantsTest(
	t *testing.T,
	statut int,
) *transportCacheRestaurantsTest {

	t.Helper()

	mutexCacheRestaurants.Lock()

	ancienCache := cacheRechercheRestaurants
	anciennesRecherches := recherchesRestaurantsEnCours

	cacheRechercheRestaurants = make(
		map[CleCacheRestaurants]EntreeCacheRestaurants,
	)

	recherchesRestaurantsEnCours = make(
		map[CleCacheRestaurants]*RechercheRestaurantsEnCours,
	)

	mutexCacheRestaurants.Unlock()

	t.Cleanup(func() {
		mutexCacheRestaurants.Lock()

		cacheRechercheRestaurants = ancienCache
		recherchesRestaurantsEnCours = anciennesRecherches

		mutexCacheRestaurants.Unlock()
	})

	preparerRestaurantsHandlerTest(t, statut)

	transport := &transportCacheRestaurantsTest{
		Base: http.DefaultTransport,
	}

	http.DefaultTransport = transport

	return transport
}

func TestCacheRestaurantsReutilisation(t *testing.T) {
	transport := preparerCacheRestaurantsTest(
		t,
		http.StatusOK,
	)

	premier, err := recupererRestaurantsAvecCache(
		"VilleTestHandler",
		1500,
	)

	if err != nil {
		t.Fatal(err)
	}

	second, err := recupererRestaurantsAvecCache(
		"  VILLETESTHANDLER  ",
		1500,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(premier.Elements) != 13 ||
		len(second.Elements) != 13 {
		t.Fatal("Nombre de restaurants incorrect")
	}

	if atomic.LoadInt32(&transport.Appels) != 1 {
		t.Fatal("Une seule requête API est attendue")
	}
}

func TestCacheRestaurantsIsolation(t *testing.T) {
	preparerCacheRestaurantsTest(t, http.StatusOK)

	premier, err := recupererRestaurantsAvecCache(
		"VilleTestHandler",
		1500,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(premier.Elements) == 0 {
		t.Fatal("Aucun restaurant récupéré")
	}

	nomOriginal := premier.Elements[0].Tags.Nom

	premier.Elements[0].Tags.Nom = "Nom modifié"

	second, err := recupererRestaurantsAvecCache(
		"VilleTestHandler",
		1500,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(second.Elements) == 0 {
		t.Fatal("Cache vide")
	}

	if second.Elements[0].Tags.Nom != nomOriginal {
		t.Fatal("Les données du cache ont été modifiées")
	}
}

func TestCacheRestaurantsExpiration(t *testing.T) {
	transport := preparerCacheRestaurantsTest(
		t,
		http.StatusOK,
	)

	_, err := recupererRestaurantsAvecCache(
		"VilleTestHandler",
		1500,
	)

	if err != nil {
		t.Fatal(err)
	}

	cle := CleCacheRestaurants{
		Ville: normaliserVille("VilleTestHandler"),
		Rayon: 1500,
	}

	mutexCacheRestaurants.Lock()

	entree := cacheRechercheRestaurants[cle]

	entree.Expiration = time.Now().Add(-time.Second)

	cacheRechercheRestaurants[cle] = entree

	mutexCacheRestaurants.Unlock()

	_, err = recupererRestaurantsAvecCache(
		"VilleTestHandler",
		1500,
	)

	if err != nil {
		t.Fatal(err)
	}

	if atomic.LoadInt32(&transport.Appels) != 2 {
		t.Fatal("Une nouvelle requête doit être effectuée")
	}
}

func TestCacheRestaurantsRayon(t *testing.T) {
	transport := preparerCacheRestaurantsTest(
		t,
		http.StatusOK,
	)

	for _, rayon := range []int{1500, 3000, 1500} {
		_, err := recupererRestaurantsAvecCache(
			"VilleTestHandler",
			rayon,
		)

		if err != nil {
			t.Fatal(err)
		}
	}

	if atomic.LoadInt32(&transport.Appels) != 2 {
		t.Fatal("Deux requêtes API sont attendues")
	}
}

func TestCacheRestaurantsErreur(t *testing.T) {
	transport := preparerCacheRestaurantsTest(
		t,
		http.StatusBadGateway,
	)

	for i := 0; i < 2; i++ {
		_, err := recupererRestaurantsAvecCache(
			"VilleTestHandler",
			1500,
		)

		if err == nil {
			t.Fatal("Une erreur API est attendue")
		}
	}

	if atomic.LoadInt32(&transport.Appels) != 2 {
		t.Fatal("Les erreurs API ne doivent pas être conservées")
	}
}

func TestCacheRestaurantsConcurrence(t *testing.T) {
	transport := preparerCacheRestaurantsTest(
		t,
		http.StatusOK,
	)

	transport.Delai = 50 * time.Millisecond

	const nombreRecherches = 10

	depart := make(chan struct{})
	resultats := make(chan error, nombreRecherches)

	for i := 0; i < nombreRecherches; i++ {
		go func() {
			<-depart

			_, err := recupererRestaurantsAvecCache(
				"VilleTestHandler",
				1500,
			)

			resultats <- err
		}()
	}

	close(depart)

	for i := 0; i < nombreRecherches; i++ {
		if err := <-resultats; err != nil {
			t.Error(err)
		}
	}

	if atomic.LoadInt32(&transport.Appels) != 1 {
		t.Fatal("Une seule requête simultanée est attendue")
	}
}

func TestCacheRestaurantsCapacite(t *testing.T) {
	preparerCacheRestaurantsTest(t, http.StatusOK)

	for i := 0; i < tailleMaxCacheRestaurants+5; i++ {
		_, err := recupererRestaurantsAvecCache(
			"VilleTestHandler",
			500+i*100,
		)

		if err != nil {
			t.Fatal(err)
		}
	}

	mutexCacheRestaurants.Lock()

	taille := len(cacheRechercheRestaurants)

	mutexCacheRestaurants.Unlock()

	if taille != tailleMaxCacheRestaurants {
		t.Fatalf("Taille du cache incorrecte : %d", taille)
	}
}

// --- TESTS DU BASCULEMENT OVERPASS ---

type transportBasculementTest func(
	*http.Request,
) (*http.Response, error)

func (f transportBasculementTest) RoundTrip(
	r *http.Request,
) (*http.Response, error) {
	return f(r)
}

func TestBasculementOverpass(t *testing.T) {

	const valide = `{"elements":[{"id":1,"lat":48.85,"lon":2.35,"tags":{"name":"Restaurant Test"}}]}`

	cas := []struct {
		nom             string
		statutPrincipal int
		corpsPrincipal  string
		statutSecours   int
		appelsSecours   int
		erreur          bool
	}{
		{"PrincipalOK", 200, valide, 200, 0, false},
		{"Erreur502", 502, "", 200, 1, false},
		{"Erreur503", 503, "", 200, 1, false},
		{"Erreur504", 504, "", 200, 1, false},
		{"Limitation429", 429, "", 200, 0, true},
		{"Erreur400", 400, "", 200, 0, true},
		{"ResultatsIncomplets", 200,
			`{"elements":[],"remark":"timeout"}`,
			200, 1, false},
		{"JSONInvalide", 200, `{`, 200, 1, false},
		{"ErreurReseau", 0, "", 200, 1, false},
		{"DeuxEchecs", 502, "", 503, 1, true},
	}

	for _, c := range cas {

		t.Run(c.nom, func(t *testing.T) {

			ancien := http.DefaultTransport

			t.Cleanup(func() {
				http.DefaultTransport = ancien
			})

			principal, secours := 0, 0

			http.DefaultTransport = transportBasculementTest(
				func(r *http.Request) (*http.Response, error) {

					statut := c.statutPrincipal
					corps := c.corpsPrincipal

					switch r.URL.Host {

					case "principal.test":
						principal++

					case "secours.test":
						secours++
						statut = c.statutSecours
						corps = valide

					default:
						return nil, fmt.Errorf(
							"Serveur inattendu : %s",
							r.URL.Host,
						)
					}

					if statut == 0 {
						return nil, fmt.Errorf(
							"Erreur réseau simulée",
						)
					}

					return &http.Response{
						StatusCode: statut,
						Body: io.NopCloser(
							strings.NewReader(corps),
						),
						Header: make(http.Header),
					}, nil
				},
			)

			resultat, err := recupererRestaurantsAvecBasculement(
				48.85,
				2.35,
				1500,
				"https://principal.test",
				"https://secours.test",
				time.Second,
			)

			if (err != nil) != c.erreur {
				t.Fatalf("Erreur inattendue : %v", err)
			}

			if principal != 1 || secours != c.appelsSecours {
				t.Fatalf(
					"Appels principal=%d secours=%d",
					principal,
					secours,
				)
			}

			if !c.erreur &&
				(len(resultat.Elements) != 1 ||
					resultat.Elements[0].DistanceMetres == nil) {

				t.Fatal("Résultats ou distance invalides")
			}
		})
	}
}
