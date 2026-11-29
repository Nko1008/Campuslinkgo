package main

import (
	"encoding/json"
	"html"
	"html/template"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

type LigneVue struct {
	Code   string
	Arret  string
	Lien   string
	Active bool
}

type ArretVue struct {
	Nom      string
	Distance string
	Modes    []string
	Lignes   []LigneVue
}

type StationVue struct {
	Nom    string
	Lien   string
	Active bool
}

type PassageVue struct {
	Ligne     string
	Direction string
	Heure     string
}

type HorairesVue struct {
	Titre      string
	Arret      string
	Erreur     string
	LienRATP   string
	LienFermer string
	Auto       bool
	Passages   []PassageVue
}

type PerturbationVue struct {
	Type   string
	Classe string
	Cibles []string
	Titre  string
	Detail string
	Proche bool
}

type VuePage struct {
	Q              string
	Mode           string
	DistanceMax    string
	Tri            string
	ParPage        string
	TotalArrets    int
	Page           int
	Pages          int
	LienPrecedent  string
	LienSuivant    string
	AUnePageAvant  bool
	AUnePageApres  bool
	Recherche      bool
	Message        string
	Stations       []StationVue
	LignesTrouvees []LigneVue
	Titre          string

	NbArrets  int
	NbLignes  int
	NbAlertes int
	Graphique template.HTML
	Arrets    []ArretVue
	Trains    []LigneVue

	NbBus      int
	GroupesBus []ArretVue

	NbPerturbations int
	Perturbations   []PerturbationVue

	HorairesBus    *HorairesVue
	HorairesTrains *HorairesVue
}

var (
	reSauts   = regexp.MustCompile(`(?i)<\s*/?\s*(br|p|li|ul|ol|div|h[1-6]|tr|td|table)\b[^>]*>`)
	reBalises = regexp.MustCompile(`<[^>]*>`)
	reEspaces = regexp.MustCompile(`\s+`)
)

func nettoyerTexte(s string) string {
	s = html.UnescapeString(s)
	s = reSauts.ReplaceAllString(s, " ")
	s = reBalises.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = reEspaces.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func tronquer(s string, max int) string {
	r := []rune(s)

	if len(r) <= max {
		return s
	}

	c := string(r[:max])

	if i := strings.LastIndex(c, " "); i > len(c)/2 {
		c = c[:i]
	}

	return strings.TrimRight(c, " ,;:.-") + "…"
}

func modeDeLigne(l Ligne) string {
	t := strings.ToLower(l.CommercialMode.Name)

	for _, m := range l.PhysicalModes {
		t += " " + strings.ToLower(m.Name)
	}

	switch {
	case strings.Contains(t, "tram"):
		return "Tramway"
	case strings.Contains(t, "bus"):
		return "Bus"
	case strings.Contains(t, "métro"), strings.Contains(t, "metro"):
		return "Métro"
	case strings.Contains(t, "rer"),
		strings.Contains(t, "train"),
		strings.Contains(t, "transilien"):
		return "Train"
	}

	return "Autre"
}

func estBus(l Ligne) bool {
	m := modeDeLigne(l)
	return m == "Bus" || m == "Tramway"
}

func libelleMode(m string) string {
	switch m {
	case "Train":
		return "RER / train"
	case "Tramway":
		return "Tram"
	}
	return m
}

func distanceTexte(p ArretProximite) string {
	m, err := strconv.Atoi(p.Distance)

	if err != nil || m <= 0 {
		return ""
	}

	return strconv.Itoa(m) + " m"
}

func graphiqueModes(arrets []ArretProximite) template.HTML {
	categories := []struct {
		nom   string
		mode  string
		color string
	}{
		{"Bus", "Bus", "#00e5ff"},
		{"Tramway", "Tramway", "#ff4fd8"},
		{"RER / train", "Train", "#8bff85"},
		{"Métro", "Métro", "#b58cff"},
	}

	vus := make(map[string]map[string]bool)

	for _, arret := range arrets {
		for _, ligne := range arret.StopArea.Lines {
			mode := modeDeLigne(ligne)

			if mode == "Autre" {
				continue
			}

			cle := ligne.ID

			if cle == "" {
				cle = ligne.Code
			}

			if cle == "" {
				continue
			}

			if vus[mode] == nil {
				vus[mode] = make(map[string]bool)
			}

			vus[mode][cle] = true
		}
	}

	maximum := 0

	for _, categorie := range categories {
		if nombre := len(vus[categorie.mode]); nombre > maximum {
			maximum = nombre
		}
	}

	var svg strings.Builder

	svg.WriteString(`<svg viewBox="0 0 520 205" role="img" aria-label="Répartition des lignes de transport" xmlns="http://www.w3.org/2000/svg">`)

	for i, categorie := range categories {
		nombre := len(vus[categorie.mode])
		largeur := 0

		if maximum > 0 {
			largeur = nombre * 270 / maximum
		}

		y := 30 + i*42

		svg.WriteString(`<text x="5" y="`)
		svg.WriteString(strconv.Itoa(y + 17))
		svg.WriteString(`" fill="#eaf2ff" font-size="13">`)
		svg.WriteString(categorie.nom)
		svg.WriteString(`</text>`)

		svg.WriteString(`<rect x="140" y="`)
		svg.WriteString(strconv.Itoa(y))
		svg.WriteString(`" width="270" height="23" rx="6" fill="#252d46"/>`)

		svg.WriteString(`<rect x="140" y="`)
		svg.WriteString(strconv.Itoa(y))
		svg.WriteString(`" width="`)
		svg.WriteString(strconv.Itoa(largeur))
		svg.WriteString(`" height="23" rx="6" fill="`)
		svg.WriteString(categorie.color)
		svg.WriteString(`"/>`)

		svg.WriteString(`<text x="425" y="`)
		svg.WriteString(strconv.Itoa(y + 17))
		svg.WriteString(`" fill="#ffffff" font-size="14">`)
		svg.WriteString(strconv.Itoa(nombre))
		svg.WriteString(`</text>`)
	}

	svg.WriteString(`</svg>`)

	return template.HTML(svg.String())
}

func lienLigne(q, station, bloc, idArret, code string) string {
	v := url.Values{}

	if q != "" {
		v.Set("q", q)

		if station != "" {
			v.Set("station", station)
		}
	}

	v.Set("bloc", bloc)
	v.Set("arret", idArret)
	v.Set("ligne", code)

	return "/transports.html?" + v.Encode() + "#carte-" + bloc
}

func lienRATP(l Ligne, idArret, nom string) string {
	ligneID := strings.TrimPrefix(l.ID, "line:")

	if ligneID == "" {
		return ""
	}

	v := url.Values{}
	v.Set("line", ligneID)

	parties := strings.Split(idArret, ":")
	num := parties[len(parties)-1]

	if _, err := strconv.Atoi(num); err == nil {
		v.Set("s1", "STIF:StopArea:SP:"+num+":")
		v.Set("a1", strings.ToUpper(nom))
	}

	v.Set("cur", "1")

	return "https://www.maligneratp.fr/s?" + v.Encode()
}

func chercherStations(q string) ([]Lieu, error) {
	params := url.Values{}
	params.Set("q", q)
	params.Add("type[]", "stop_area")

	body, err := effectuerRequete("/places?" + params.Encode())

	if err != nil {
		return nil, err
	}

	var rep Reponse

	if err := json.Unmarshal(body, &rep); err != nil {
		return nil, err
	}

	if len(rep.Places) > 6 {
		rep.Places = rep.Places[:6]
	}

	return rep.Places, nil
}

func lignesStation(id string) ([]Ligne, error) {
	body, err := effectuerRequete(
		"/stop_areas/" + url.PathEscape(id) + "/lines?depth=2",
	)

	if err != nil {
		return nil, err
	}

	var rep ReponseLignes

	if err := json.Unmarshal(body, &rep); err != nil {
		return nil, err
	}

	return rep.Lines, nil
}

func horairesLigne(idArret, code string, max int) ([]PassageVue, error) {
	endpoint := "/stop_areas/" + url.PathEscape(idArret) +
		"/departures?from_datetime=" + time.Now().Format("20060102T150405") +
		"&count=60&duration=7200"

	body, err := effectuerRequete(endpoint)

	if err != nil {
		return nil, err
	}

	var rep ReponseHoraires

	if err := json.Unmarshal(body, &rep); err != nil {
		return nil, err
	}

	var passages []PassageVue

	for _, d := range rep.Departures {
		if code != "" && !strings.EqualFold(d.Informations.Code, code) {
			continue
		}

		heure := "--h--"
		t := d.Passage.DepartureDateTime

		if len(t) >= 13 {
			heure = t[9:11] + "h" + t[11:13]
		}

		passages = append(passages, PassageVue{
			Ligne:     d.Informations.CommercialMode + " " + d.Informations.Code,
			Direction: d.Informations.Direction,
			Heure:     heure,
		})

		if len(passages) >= max {
			break
		}
	}

	return passages, nil
}

func construireHoraires(idArret, code, nomArret, ratp, fermer string, auto bool) *HorairesVue {
	h := &HorairesVue{
		Titre:      code,
		Arret:      nomArret,
		LienRATP:   ratp,
		LienFermer: fermer,
		Auto:       auto,
	}

	passages, err := horairesLigne(idArret, code, 6)

	if err != nil {
		log.Printf("ERREUR HORAIRES : %v", err)
		h.Erreur = "Impossible de récupérer les horaires pour le moment."
	} else {
		h.Passages = passages
	}

	return h
}

func chercherLignesCampus(arrets []ArretProximite, q string) []LigneVue {
	ql := strings.ToLower(q)

	var res []LigneVue
	vus := map[string]bool{}

	for _, p := range arrets {
		for _, l := range p.StopArea.Lines {
			code := strings.ToLower(l.Code)

			if code == "" {
				continue
			}

			if code != ql && !(len(ql) >= 2 && strings.HasPrefix(code, ql)) {
				continue
			}

			cle := l.ID

			if cle == "" {
				cle = l.Code
			}

			if vus[cle] {
				continue
			}

			vus[cle] = true

			bloc := "trains"

			if estBus(l) {
				bloc = "bus"
			}

			res = append(res, LigneVue{
				Code:  l.Code,
				Arret: p.Name,
				Lien:  lienLigne("", "", bloc, p.ID, l.Code),
			})

			if len(res) >= 12 {
				return res
			}
		}
	}

	return res
}

type disruptionJSON struct {
	Status string `json:"status"`
	Cause  string `json:"cause"`

	Severity struct {
		Name   string `json:"name"`
		Effect string `json:"effect"`
	} `json:"severity"`

	Messages []struct {
		Text    string `json:"text"`
		Channel struct {
			Types []string `json:"types"`
		} `json:"channel"`
	} `json:"messages"`

	ImpactedObjects []struct {
		PtObject struct {
			ID           string `json:"id"`
			Name         string `json:"name"`
			EmbeddedType string `json:"embedded_type"`
			Line         struct {
				Code           string `json:"code"`
				CommercialMode Mode   `json:"commercial_mode"`
			} `json:"line"`
		} `json:"pt_object"`
	} `json:"impacted_objects"`
}

func typePerturbation(effet, texte string) (string, string) {
	t := strings.ToLower(texte)

	switch {
	case strings.Contains(t, "ascenseur"), strings.Contains(t, "escalator"):
		return "Ascenseur", "ascenseur"
	case strings.Contains(t, "travaux"):
		return "Travaux", "travaux"
	case effet == "DETOUR", strings.Contains(t, "dévi"), strings.Contains(t, "devia"):
		return "Déviation", "deviation"
	case effet == "NO_SERVICE", strings.Contains(t, "interrompu"):
		return "Trafic interrompu", "interruption"
	case effet == "SIGNIFICANT_DELAYS", effet == "REDUCED_SERVICE",
		strings.Contains(t, "retard"), strings.Contains(t, "ralenti"):
		return "Ralentissement", "retard"
	}

	return "Info trafic", "info"
}

func lirePerturbations(raws []json.RawMessage, lignesProches map[string]bool) []PerturbationVue {
	var liste []PerturbationVue
	vues := map[string]bool{}

	for _, raw := range raws {
		var d disruptionJSON

		if json.Unmarshal(raw, &d) != nil || d.Status == "past" {
			continue
		}

		titre, detail := "", ""

		for _, m := range d.Messages {
			t := nettoyerTexte(m.Text)

			if t == "" {
				continue
			}

			if slices.Contains(m.Channel.Types, "title") {
				if titre == "" {
					titre = t
				}
			} else if detail == "" {
				detail = t
			}
		}

		if titre == "" {
			titre = nettoyerTexte(d.Cause)
		}

		if titre == "" {
			titre = nettoyerTexte(d.Severity.Name)
		}

		if titre == "" && detail != "" {
			titre, detail = tronquer(detail, 90), ""
		}

		if titre == "" {
			titre = "Perturbation signalée"
		}

		if detail == titre {
			detail = ""
		}

		var cibles []string
		deja := map[string]bool{}
		proche := false

		for _, o := range d.ImpactedObjects {
			if lignesProches[o.PtObject.ID] {
				proche = true
			}

			nom := ""

			switch o.PtObject.EmbeddedType {
			case "line":
				if o.PtObject.Line.Code != "" {
					nom = o.PtObject.Line.CommercialMode.Name + " " + o.PtObject.Line.Code
				} else {
					nom = o.PtObject.Name
				}
			case "stop_area", "stop_point":
				nom = o.PtObject.Name
			}

			nom = nettoyerTexte(nom)

			if nom != "" && !deja[nom] {
				deja[nom] = true
				cibles = append(cibles, nom)
			}
		}

		if len(cibles) > 3 {
			reste := len(cibles) - 3
			cibles = append(cibles[:3], "+"+strconv.Itoa(reste))
		}

		cle := titre + "|" + strings.Join(cibles, ",")

		if vues[cle] {
			continue
		}

		vues[cle] = true

		typeP, classe := typePerturbation(d.Severity.Effect, titre+" "+detail+" "+d.Cause)

		liste = append(liste, PerturbationVue{
			Type:   typeP,
			Classe: classe,
			Cibles: cibles,
			Titre:  tronquer(titre, 110),
			Detail: tronquer(detail, 200),
			Proche: proche,
		})
	}

	sort.SliceStable(liste, func(i, j int) bool {
		return liste[i].Proche && !liste[j].Proche
	})

	return liste
}

func distanceEnMetres(p ArretProximite) int {
	m, err := strconv.Atoi(p.Distance)

	if err != nil {
		return -1
	}

	return m
}

func arretAvecMode(p ArretProximite, mode string) bool {
	for _, l := range p.StopArea.Lines {
		if modeDeLigne(l) == mode {
			return true
		}
	}

	return false
}

func lienPageTransports(q, mode, distance, tri, par string, page int) string {
	v := url.Values{}

	if q != "" {
		v.Set("q", q)
	}

	if mode != "" {
		v.Set("mode", mode)
	}

	if distance != "" {
		v.Set("distance", distance)
	}

	v.Set("tri", tri)
	v.Set("par", par)
	v.Set("page", strconv.Itoa(page))

	return "/transports.html?" + v.Encode() + "#liste-arrets"
}

func pageTransports(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	station := strings.TrimSpace(r.URL.Query().Get("station"))
	arretID := strings.TrimSpace(r.URL.Query().Get("arret"))
	ligne := strings.TrimSpace(r.URL.Query().Get("ligne"))
	bloc := r.URL.Query().Get("bloc")
	mode := strings.TrimSpace(r.URL.Query().Get("mode"))
	distanceMax := strings.TrimSpace(r.URL.Query().Get("distance"))
	tri := strings.TrimSpace(r.URL.Query().Get("tri"))
	parPage := strings.TrimSpace(r.URL.Query().Get("par"))
	pageTexte := strings.TrimSpace(r.URL.Query().Get("page"))

	if tri == "" {
		tri = "distance"
	}

	if parPage == "" {
		parPage = "10"
	}

	if pageTexte == "" {
		pageTexte = "1"
	}

	page, errPage := strconv.Atoi(pageTexte)

	if len(q) > 100 || len(ligne) > 30 ||
		len(station) > 100 || len(arretID) > 100 ||
		(station != "" && !strings.HasPrefix(station, "stop_area:")) ||
		(arretID != "" && !strings.HasPrefix(arretID, "stop_area:")) ||
		(bloc != "" && bloc != "bus" && bloc != "trains") ||
		(mode != "" && mode != "Bus" && mode != "Tramway" && mode != "Train" && mode != "Métro") ||
		(distanceMax != "" && distanceMax != "500" && distanceMax != "1000" && distanceMax != "1500" && distanceMax != "3000") ||
		(tri != "distance" && tri != "nom") ||
		(parPage != "10" && parPage != "20" && parPage != "30") || errPage != nil || page < 1 {

		http.Error(w, "Paramètre invalide", http.StatusBadRequest)
		return
	}

	rec := httptest.NewRecorder()
	transportsProximite(rec, r)

	var data ReponseProximite

	if rec.Code != http.StatusOK ||
		json.Unmarshal(rec.Body.Bytes(), &data) != nil {

		log.Printf("ERREUR TRANSPORTS : statut %d, réponse : %s",
			rec.Code, rec.Body.String())

		if q == "" {
			http.Error(w, "Le service de transports est indisponible",
				http.StatusBadGateway)
			return
		}

		data = ReponseProximite{}
	}

	vue := VuePage{
		Q:           q,
		Mode:        mode,
		DistanceMax: distanceMax,
		Tri:         tri,
		ParPage:     parPage,
		Page:        page,
	}

	arrets := data.PlacesNearby
	vue.Titre = "Autour du campus Ynov Nanterre"

	stationChoisie := ""
	stationTrouvee := false

	if q != "" {
		vue.Recherche = true
		vue.LignesTrouvees = chercherLignesCampus(data.PlacesNearby, q)

		lieux, err := chercherStations(q)

		switch {
		case err != nil:
			log.Printf("ERREUR RECHERCHE : %v", err)
			vue.Message = "La recherche de stations est momentanément indisponible."

		case len(lieux) == 0:
			if len(vue.LignesTrouvees) > 0 {
				vue.Message = "Aucune station trouvée, mais des lignes correspondent."
			} else {
				vue.Message = "Aucun résultat : affichage des transports autour du campus."
			}

		default:
			choisi := lieux[0]

			for _, l := range lieux {
				if l.ID == station {
					choisi = l
				}
			}

			for _, l := range lieux {
				v := url.Values{}
				v.Set("q", q)
				v.Set("station", l.ID)

				vue.Stations = append(vue.Stations, StationVue{
					Nom:    l.Name,
					Lien:   "/transports.html?" + v.Encode(),
					Active: l.ID == choisi.ID,
				})
			}

			lignes, err := lignesStation(choisi.ID)

			if err != nil {
				log.Printf("ERREUR LIGNES STATION : %v", err)
				vue.Message = "Impossible de récupérer les lignes de cette station."
			} else {
				stationChoisie = choisi.ID
				stationTrouvee = true

				arrets = []ArretProximite{{
					ID:       choisi.ID,
					Name:     choisi.Name,
					StopArea: StopArea{Lines: lignes},
				}}

				vue.Titre = choisi.Name
			}
		}
	}

	lien := func(bloc, idArret, code string) string {
		return lienLigne(q, stationChoisie, bloc, idArret, code)
	}

	fermer := "/transports.html"

	if q != "" {
		v := url.Values{}
		v.Set("q", q)

		if stationChoisie != "" {
			v.Set("station", stationChoisie)
		}

		fermer += "?" + v.Encode()
	}

	lignesProches := map[string]bool{}
	lignesDistinctes := map[string]bool{}

	for _, p := range arrets {
		for _, l := range p.StopArea.Lines {
			if l.ID != "" {
				lignesProches[l.ID] = true
			}

			if l.Code == "" {
				continue
			}

			cle := l.ID

			if cle == "" {
				cle = l.Code
			}

			lignesDistinctes[cle] = true
		}
	}

	vue.NbArrets = len(arrets)
	vue.NbLignes = len(lignesDistinctes)
	vue.Graphique = graphiqueModes(arrets)

	if !stationTrouvee {
		arretsFiltres := make([]ArretProximite, 0, len(arrets))

		for _, p := range arrets {
			if mode != "" && !arretAvecMode(p, mode) {
				continue
			}

			if distanceMax != "" {
				m := distanceEnMetres(p)
				limite, _ := strconv.Atoi(distanceMax)

				if m < 0 || m > limite {
					continue
				}
			}

			arretsFiltres = append(arretsFiltres, p)
		}

		if tri == "nom" {
			sort.SliceStable(arretsFiltres, func(i, j int) bool {
				return strings.ToLower(arretsFiltres[i].Name) < strings.ToLower(arretsFiltres[j].Name)
			})
		} else {
			sort.SliceStable(arretsFiltres, func(i, j int) bool {
				a, b := distanceEnMetres(arretsFiltres[i]), distanceEnMetres(arretsFiltres[j])

				if a < 0 {
					return false
				}

				if b < 0 {
					return true
				}

				return a < b
			})
		}

		vue.TotalArrets = len(arretsFiltres)
		par, _ := strconv.Atoi(parPage)
		vue.Pages = (len(arretsFiltres) + par - 1) / par

		if vue.Pages == 0 {
			vue.Pages = 1
		}

		if page > vue.Pages {
			page = vue.Pages
			vue.Page = page
		}

		debut := (page - 1) * par
		fin := debut + par

		if debut > len(arretsFiltres) {
			debut = len(arretsFiltres)
		}

		if fin > len(arretsFiltres) {
			fin = len(arretsFiltres)
		}

		for _, p := range arretsFiltres[debut:fin] {
			a := ArretVue{
				Nom:      p.Name,
				Distance: distanceTexte(p),
			}

			modes := map[string]bool{}

			for _, l := range p.StopArea.Lines {
				if m := modeDeLigne(l); m != "Autre" {
					modes[libelleMode(m)] = true
				}
			}

			for m := range modes {
				a.Modes = append(a.Modes, m)
			}

			sort.Strings(a.Modes)
			vue.Arrets = append(vue.Arrets, a)
		}

		vue.AUnePageAvant = page > 1
		vue.AUnePageApres = page < vue.Pages

		if vue.AUnePageAvant {
			vue.LienPrecedent = lienPageTransports(q, mode, distanceMax, tri, parPage, page-1)
		}

		if vue.AUnePageApres {
			vue.LienSuivant = lienPageTransports(q, mode, distanceMax, tri, parPage, page+1)
		}
	}

	busArret, busCode, busAuto := "", "", false
	trainArret, trainCode := "", ""

	if arretID != "" && bloc == "bus" {
		busArret, busCode = arretID, ligne
	} else if arretID != "" && bloc == "trains" {
		trainArret, trainCode = arretID, ligne
	}

	if busArret == "" {
	cherche:
		for _, p := range arrets {
			for _, l := range p.StopArea.Lines {
				if l.Code != "" && estBus(l) {
					busArret, busCode, busAuto = p.ID, l.Code, true
					break cherche
				}
			}
		}
	}

	nomBus, nomTrain := "", ""
	ratpBus, ratpTrain := "", ""
	trainsVus := map[string]bool{}
	busDistincts := map[string]bool{}

	for _, p := range arrets {
		if p.ID == busArret {
			nomBus = p.Name
		}

		if p.ID == trainArret {
			nomTrain = p.Name
		}

		groupe := ArretVue{
			Nom:      p.Name,
			Distance: distanceTexte(p),
		}

		for _, l := range p.StopArea.Lines {
			if l.Code == "" {
				continue
			}

			cle := l.ID

			if cle == "" {
				cle = l.Code
			}

			switch modeDeLigne(l) {
			case "Bus", "Tramway":
				active := p.ID == busArret && strings.EqualFold(l.Code, busCode)

				if active && ratpBus == "" {
					ratpBus = lienRATP(l, p.ID, p.Name)
				}

				busDistincts[cle] = true

				groupe.Lignes = append(groupe.Lignes, LigneVue{
					Code:   l.Code,
					Arret:  p.Name,
					Lien:   lien("bus", p.ID, l.Code),
					Active: active,
				})

			case "Train", "Métro":
				if trainsVus[cle] {
					continue
				}

				trainsVus[cle] = true

				active := p.ID == trainArret && strings.EqualFold(l.Code, trainCode)

				if active && ratpTrain == "" {
					ratpTrain = lienRATP(l, p.ID, p.Name)
				}

				vue.Trains = append(vue.Trains, LigneVue{
					Code:   l.Code,
					Arret:  p.Name,
					Lien:   lien("trains", p.ID, l.Code),
					Active: active,
				})
			}
		}

		if len(groupe.Lignes) > 0 {
			vue.GroupesBus = append(vue.GroupesBus, groupe)
		}
	}

	vue.NbBus = len(busDistincts)

	toutes := lirePerturbations(data.Disruptions, lignesProches)
	vue.NbPerturbations = len(toutes)

	for _, p := range toutes {
		if p.Proche {
			vue.NbAlertes++
		}
	}

	if len(toutes) > 12 {
		toutes = toutes[:12]
	}

	vue.Perturbations = toutes

	if busArret != "" {
		vue.HorairesBus = construireHoraires(busArret, busCode, nomBus, ratpBus, fermer, busAuto)
	}

	if trainArret != "" {
		vue.HorairesTrains = construireHoraires(trainArret, trainCode, nomTrain, ratpTrain, fermer, false)
	}

	tpl, err := template.ParseFiles("transports.html")

	if err != nil {
		log.Printf("ERREUR CHARGEMENT TEMPLATE : %v", err)

		http.Error(w, "Erreur lors du chargement de la page",
			http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := tpl.Execute(w, vue); err != nil {
		log.Printf("ERREUR AFFICHAGE TEMPLATE : %v", err)
	}
}
