package main

import (
	"sync"

	"github.com/gorilla/websocket"
)

// ─── Messages ──────────────────────────────────────────────────────────────────

// ActionRequest représente une action du client
type ActionRequest struct {
	Type string
	Src  int
	Dst  int
	Qty  float64
	Camp int
	J_id int
}

// StateUpdate représente l'état du jeu à envoyer au client
type StateUpdate struct {
	Camps     map[int]map[string]interface{} `json:"camps"`
	Joueurs   map[int]map[string]interface{} `json:"joueurs"`
	Timestamp int                            `json:"timestamp"`
}

// ClientPageData pour le rendu du template HTML
type ClientPageData struct {
	JoueurLocalID int
}

// ConfigResponse pour /api/config
type ConfigResponse struct {
	Camps         map[int]map[string]interface{} `json:"camps"`
	Joueurs       map[int]map[string]interface{} `json:"joueurs"`
	JoueurLocalId int                            `json:"joueurLocalId"`
	SiteID        int                            `json:"siteID"`
	Timestamp     int                            `json:"timestamp"`
}

// ConfigRequest pour demander la config au moteur
type ConfigRequest struct {
	ResponseChan chan ConfigResponse
}

// ─── Server (HTTP/WebSocket layer) ────────────────────────────────────────────

type Server struct {
	joueurID int
	port     int

	// WebSocket clients
	wsMu      sync.RWMutex
	wsClients map[*websocket.Conn]bool
	upgrader  websocket.Upgrader

	// Communication avec MoteurJeu
	// actionChan pour envoyer les actions du client au moteur
	actionChan chan ActionRequest

	// updateChan pour recevoir les mises à jour d'état du moteur
	updateChan chan StateUpdate

	// configReqChan pour demander la config du moteur
	configReqChan chan ConfigRequest
}

// ─── MoteurJeu (Game logic + Controller) ───────────────────────────────────────

type MoteurJeu struct {
	joueurID int
	siteID   int // 1..4

	// Canaux de communication avec Server
	actionChan    chan ActionRequest
	updateChan    chan StateUpdate
	configReqChan chan ConfigRequest

	// État du jeu
	mu    sync.RWMutex
	etat  interface{} // *etat.EtatJeu (type réel du package internal/jeu/etat)

	// Contrôleur distribué
	ctrlStdinWriter  interface{} // *os.File
	ctrlStdoutReader interface{} // *os.File
	debutSCChan      chan struct{}
}
