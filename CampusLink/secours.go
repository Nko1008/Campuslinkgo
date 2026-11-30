package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)


const fichierSecours = "data/proximite.json"

var secoursMu sync.Mutex


func estDelaiDepasse(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	var ne net.Error

	return errors.As(err, &ne) && ne.Timeout()
}


func statutErreurAPI(err error) int {
	if estDelaiDepasse(err) {
		return http.StatusGatewayTimeout
	}

	return http.StatusBadGateway
}


func sauvegarderSecours(contenu []byte) error {
	secoursMu.Lock()
	defer secoursMu.Unlock()

	if err := os.MkdirAll(filepath.Dir(fichierSecours), 0o755); err != nil {
		return err
	}

	temporaire := fichierSecours + ".tmp"

	if err := os.WriteFile(temporaire, contenu, 0o644); err != nil {
		return err
	}

	return os.Rename(temporaire, fichierSecours)
}


func lireSecours() (ReponseProximite, string, error) {
	secoursMu.Lock()
	defer secoursMu.Unlock()

	var data ReponseProximite

	info, err := os.Stat(fichierSecours)
	if err != nil {
		return data, "", err
	}

	contenu, err := os.ReadFile(fichierSecours)
	if err != nil {
		return data, "", err
	}

	if err := json.Unmarshal(contenu, &data); err != nil {
		return ReponseProximite{}, "", err
	}

	if len(data.PlacesNearby) == 0 {
		return ReponseProximite{}, "", errors.New("la copie de secours est vide")
	}

	return data, info.ModTime().Format("02/01/2006 à 15h04"), nil
}