package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"math"
	"net/http"
	"time"
)

// Structure des données reçues depuis Open-Meteo.
type ReponseMeteo struct {
	Current struct {
		Time        string  `json:"time"`
		Temperature float64 `json:"temperature_2m"`
		Ressenti    float64 `json:"apparent_temperature"`
		Humidite    int     `json:"relative_humidity_2m"`
		Vent        float64 `json:"wind_speed_10m"`
		Code        int     `json:"weather_code"`
	} `json:"current"`

	Daily struct {
		Dates []string  `json:"time"`
		Codes []int     `json:"weather_code"`
		Max   []float64 `json:"temperature_2m_max"`
		Min   []float64 `json:"temperature_2m_min"`
	} `json:"daily"`
}

// Prévision météo pour une journée.
type PrevisionMeteo struct {
	Jour        string
	Icone       string
	Description string
	Max         int
	Min         int
}

// Données envoyées au template HTML.
type PageMeteo struct {
	Temperature float64
	Ressenti    float64
	Humidite    int
	Vent        float64
	Description string
	Icone       string
	Heure       string
	Previsions  []PrevisionMeteo
	Erreur      string
	Graphique   GraphiqueMeteo
}

// Convertit un code météo en description et en icône.
func decrireMeteo(code int) (string, string) {
	switch {
	case code == 0:
		return "Ciel dégagé", "☀️"
	case code >= 1 && code <= 2:
		return "Ciel partiellement nuageux", "⛅"
	case code == 3:
		return "Ciel couvert", "☁️"
	case code == 45 || code == 48:
		return "Brouillard", "🌫️"
	case code >= 51 && code <= 67:
		return "Pluie ou bruine", "🌧️"
	case code >= 71 && code <= 77:
		return "Neige", "❄️"
	case code >= 80 && code <= 82:
		return "Averses", "🌦️"
	case code >= 85 && code <= 86:
		return "Averses de neige", "🌨️"
	case code >= 95 && code <= 99:
		return "Orage", "⛈️"
	default:
		return "Météo variable", "🌤️"
	}
}

// Convertit une date en jour de la semaine en français.
func formaterJourMeteo(date string) string {
	jour, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}

	jours := []string{
		"Dimanche", "Lundi", "Mardi",
		"Mercredi", "Jeudi", "Vendredi", "Samedi",
	}

	return fmt.Sprintf("%s %d", jours[jour.Weekday()], jour.Day())
}

// Récupère les données de l'API météo.
func recupererMeteo(r *http.Request) (ReponseMeteo, int, error) {
	var donnees ReponseMeteo

	adresseAPI := "https://api.open-meteo.com/v1/forecast?" +
		"latitude=48.8924&longitude=2.2067" +
		"&current=temperature_2m,apparent_temperature,relative_humidity_2m,weather_code,wind_speed_10m" +
		"&daily=weather_code,temperature_2m_max,temperature_2m_min" +
		"&forecast_days=5" +
		"&timezone=Europe%2FParis"

	requete, err := http.NewRequestWithContext(
		r.Context(), http.MethodGet, adresseAPI, nil,
	)
	if err != nil {
		return donnees, http.StatusInternalServerError, err
	}

	reponse, err := client.Do(requete)
	if err != nil {
		return donnees, statutErreurAPI(err), err
	}
	defer reponse.Body.Close()

	if reponse.StatusCode != http.StatusOK {
		return donnees, http.StatusBadGateway,
			fmt.Errorf("erreur du service météo")
	}

	err = json.NewDecoder(reponse.Body).Decode(&donnees)
	if err != nil {
		return donnees, http.StatusBadGateway, err
	}

	// Vérification des données reçues.
	n := len(donnees.Daily.Dates)

	if donnees.Current.Time == "" ||
		n == 0 ||
		len(donnees.Daily.Codes) != n ||
		len(donnees.Daily.Max) != n ||
		len(donnees.Daily.Min) != n {
		return donnees, http.StatusBadGateway,
			fmt.Errorf("données météo incomplètes")
	}

	return donnees, http.StatusOK, nil
}

// Prépare les données et affiche la page météo.
func afficherPageMeteo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	donnees, statut, err := recupererMeteo(r)

	var page PageMeteo

	if err != nil {
		page.Erreur = "La météo est momentanément indisponible. Veuillez réessayer."
	} else {
		page.Temperature = donnees.Current.Temperature
		page.Ressenti = donnees.Current.Ressenti
		page.Humidite = donnees.Current.Humidite
		page.Vent = donnees.Current.Vent

		page.Description, page.Icone =
			decrireMeteo(donnees.Current.Code)

		heure, err := time.Parse(
			"2006-01-02T15:04",
			donnees.Current.Time,
		)

		if err == nil {
			page.Heure = heure.Format("02/01/2006 à 15:04")
		} else {
			page.Heure = donnees.Current.Time
		}

		// Préparation des prévisions.
		for i, date := range donnees.Daily.Dates {
			description, icone :=
				decrireMeteo(donnees.Daily.Codes[i])

			page.Previsions = append(page.Previsions, PrevisionMeteo{
				Jour:        formaterJourMeteo(date),
				Icone:       icone,
				Description: description,
				Max:         int(math.Round(donnees.Daily.Max[i])),
				Min:         int(math.Round(donnees.Daily.Min[i])),
			})
		}
	}
	page.Graphique = creerGraphiqueMeteo(page.Previsions)
	// Chargement du template HTML.
	tmpl, err := template.ParseFiles("meteo.html")
	if err != nil {
		http.Error(w, "Erreur du template météo", http.StatusInternalServerError)
		return
	}

	var contenu bytes.Buffer

	if err := tmpl.Execute(&contenu, page); err != nil {
		http.Error(w, "Erreur d'affichage", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statut)
	w.Write(contenu.Bytes())
}

// Coordonnées et températures d'un point du graphique.
type PointMeteo struct {
	X    int
	YMax int
	YMin int
	Max  int
	Min  int
	Jour string
}

// Graduation de l'axe vertical.
type GraduationMeteo struct {
	Y      int
	Valeur int
}

// Données nécessaires à la construction du SVG.
type GraphiqueMeteo struct {
	Points      []PointMeteo
	Graduations []GraduationMeteo
	CourbeMax   string
	CourbeMin   string
}

// Calcule les coordonnées du graphique à partir des prévisions.
func creerGraphiqueMeteo(previsions []PrevisionMeteo) GraphiqueMeteo {
	var graphique GraphiqueMeteo

	if len(previsions) == 0 {
		return graphique
	}

	minimum := previsions[0].Min
	maximum := previsions[0].Max

	// Recherche des températures extrêmes.
	for _, p := range previsions {
		if p.Min < minimum {
			minimum = p.Min
		}

		if p.Max > maximum {
			maximum = p.Max
		}
	}

	// Adaptation de l'échelle aux températures.
	bas := int(math.Floor(float64(minimum-1)/5)) * 5
	haut := int(math.Ceil(float64(maximum+1)/5)) * 5

	// Convertit une température en coordonnée verticale.
	calculerY := func(temperature int) int {
		return 240 - (temperature-bas)*180/(haut-bas)
	}

	// Création des graduations.
	for valeur := bas; valeur <= haut; valeur += 5 {
		graphique.Graduations = append(
			graphique.Graduations,
			GraduationMeteo{
				Y:      calculerY(valeur),
				Valeur: valeur,
			},
		)
	}

	diviseur := len(previsions) - 1
	if diviseur == 0 {
		diviseur = 1
	}

	// Calcul des points des deux courbes.
	for i, p := range previsions {
		x := 80 + i*640/diviseur

		point := PointMeteo{
			X:    x,
			YMax: calculerY(p.Max),
			YMin: calculerY(p.Min),
			Max:  p.Max,
			Min:  p.Min,
			Jour: p.Jour,
		}

		graphique.Points = append(graphique.Points, point)

		graphique.CourbeMax += fmt.Sprintf(
			"%d,%d ", point.X, point.YMax,
		)

		graphique.CourbeMin += fmt.Sprintf(
			"%d,%d ", point.X, point.YMin,
		)
	}

	return graphique
}
