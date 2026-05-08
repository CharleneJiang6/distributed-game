package web

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"sync"
	"time"

	"sr05_projet/pkg/affichage"

	"github.com/gorilla/websocket"
)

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

// ─── Serveur HTTP/WebSocket (aucune logique métier) ──────────────────────────

func NewServer(joueurID, port int, actionChan chan ActionRequest, updateChan chan StateUpdate, configReqChan chan ConfigRequest) *Server {
	return &Server{
		joueurID:      joueurID,
		port:          port,
		wsClients:     make(map[*websocket.Conn]bool),
		upgrader:      websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }},
		actionChan:    actionChan,
		updateChan:    updateChan,
		configReqChan: configReqChan,
	}
}

// ─── Démarrage ────────────────────────────────────────────────────────────────

func (s *Server) Demarrer() {
	// Goroutine qui écoute les updates du moteur et les pousse aux clients WS
	go s.broadcastUpdates()

	http.HandleFunc("/", s.serveHTML)
	http.HandleFunc("/api/config", s.handleConfig)
	http.HandleFunc("/ws", s.handleWebSocket)

	addr := fmt.Sprintf(":%d", s.port)
	affichage.AffichageS("web", fmt.Sprintf("Serveur HTTP sur %s", addr))
	if err := http.ListenAndServe(addr, nil); err != nil {
		affichage.AffichageE("web", fmt.Sprintf("Erreur serveur: %v", err))
	}
}

// ─── HTTP Handlers ────────────────────────────────────────────────────────────

func (s *Server) serveHTML(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("cmd/app/client.html")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	tmpl.Execute(w, ClientPageData{JoueurLocalID: s.joueurID})
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	respChan := make(chan ConfigResponse, 1)

	select {
	case s.configReqChan <- ConfigRequest{ResponseChan: respChan}:
	case <-time.After(5 * time.Second):
		http.Error(w, `{"error":"timeout moteur"}`, 500)
		return
	}

	select {
	case config := <-respChan:
		json.NewEncoder(w).Encode(config)
	case <-time.After(5 * time.Second):
		http.Error(w, `{"error":"timeout reponse"}`, 500)
	}
}

// ─── WebSocket ────────────────────────────────────────────────────────────────

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		affichage.AffichageE("web", fmt.Sprintf("Erreur WS upgrade: %v", err))
		return
	}

	s.wsRegister(conn)
	defer s.wsUnregister(conn)

	affichage.AffichageI("web", "Client WS connecté, en attente de messages...")

	for {
		var msg map[string]interface{}
		if err := conn.ReadJSON(&msg); err != nil {
			break
		}
		s.handleClientAction(msg)
	}
}

func (s *Server) wsRegister(conn *websocket.Conn) {
	s.wsMu.Lock()
	defer s.wsMu.Unlock()
	s.wsClients[conn] = true
	affichage.AffichageI("web", fmt.Sprintf("WS client enregistré (total: %d)", len(s.wsClients)))
}

func (s *Server) wsUnregister(conn *websocket.Conn) {
	s.wsMu.Lock()
	defer s.wsMu.Unlock()
	delete(s.wsClients, conn)
	conn.Close()
	affichage.AffichageI("web", fmt.Sprintf("WS client désenregistré (total: %d)", len(s.wsClients)))
}

// handleClientAction reçoit une action du client et la renvoie au moteur
func (s *Server) handleClientAction(msg map[string]interface{}) {
	actType, _ := msg["type"].(string)

	var req ActionRequest
	switch actType {
	case "EnvoyerSoldats":
		req = ActionRequest{
			Type: "EnvoyerSoldats",
			J_id: s.joueurID,
			Src:  int(msg["campSourceID"].(float64)),
			Dst:  int(msg["campDestinationID"].(float64)),
			Qty:  float64(int(msg["nombreSoldats"].(float64))),
		}
	case "DeplacerJoueur":
		req = ActionRequest{
			Type: "DeplacerJoueur",
			J_id: s.joueurID,
			Src:  int(msg["campSourceID"].(float64)),
			Dst:  int(msg["campDestinationID"].(float64)),
		}
	default:
		affichage.AffichageW("web", fmt.Sprintf("Action inconnue: %s", actType))
		return
	}

	// Envoyer au moteur via le canal
	select {
	case s.actionChan <- req:
		affichage.AffichageI("web", fmt.Sprintf("Action envoyée au moteur: %s", actType))
	default:
		affichage.AffichageW("web", "Canal actionChan plein, action ignorée")
	}
}

// broadcastUpdates écoute les mises à jour du moteur et les envoie à tous les clients WS
func (s *Server) broadcastUpdates() {
	for update := range s.updateChan {
		s.wsMu.RLock()
		clientsCopy := make([]*websocket.Conn, 0, len(s.wsClients))
		for conn := range s.wsClients {
			clientsCopy = append(clientsCopy, conn)
		}
		s.wsMu.RUnlock()

		for _, conn := range clientsCopy {
			if err := conn.WriteJSON(update); err != nil {
				s.wsUnregister(conn)
			}
		}
	}
}
