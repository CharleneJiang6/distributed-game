package web

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"sync"
	"time"

	types "sr05_projet/internal/types"
	"sr05_projet/pkg/affichage"

	"github.com/gorilla/websocket"
)

// ─── Server (HTTP/WebSocket layer) ────────────────────────────────────────────

// Server gère l'interface web et la communication avec les clients
type Server struct {
	joueurID int
	port     int

	// WebSocket clients
	wsMu      sync.RWMutex
	wsClients map[*websocket.Conn]bool // clients connectés
	upgrader  websocket.Upgrader       // pour l'upgrade HTTP->WS

	// Communication avec MoteurJeu
	actionChan    chan types.ActionRequest // actions client → moteur
	updateChan    chan types.StateUpdate   // updates moteur → clients
	configReqChan chan types.ConfigRequest // requêtes de config
}

// ─── Serveur HTTP/WebSocket (aucune logique métier) ──────────────────────────

// NewServer crée une instance du serveur
func NewServer(joueurID, port int, actionChan chan types.ActionRequest, updateChan chan types.StateUpdate, configReqChan chan types.ConfigRequest) *Server {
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

// Demarrer lance le serveur HTTP et ses goroutines
func (s *Server) Demarrer() {
	// Lance le broadcast des updates en arrière-plan
	go s.broadcastUpdates()

	http.HandleFunc("/", s.serveHTML)
	http.HandleFunc("/api/config", s.handleConfig)
	http.HandleFunc("/ws", s.handleWebSocket)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("cmd/client/static"))))

	addr := fmt.Sprintf(":%d", s.port)
	affichage.AffichageS("web", fmt.Sprintf("Serveur HTTP sur %s", addr))
	if err := http.ListenAndServe(addr, nil); err != nil {
		affichage.AffichageE("web", fmt.Sprintf("Erreur serveur: %v", err))
	}
}

// ─── HTTP Handlers ────────────────────────────────────────────────────────────

// serveHTML sert la page d'accueil
func (s *Server) serveHTML(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("cmd/client/index.html")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	tmpl.Execute(w, types.ClientPageData{JoueurLocalID: s.joueurID})
}

// handleConfig retourne la config du jeu (carte, joueurs, etc.)
func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// On demande la config et on attend la réponse
	respChan := make(chan types.ConfigResponse, 1)

	select {
	case s.configReqChan <- types.ConfigRequest{ResponseChan: respChan}:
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

// handleWebSocket gère la connexion WebSocket d'un client
func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		affichage.AffichageE("web", fmt.Sprintf("Erreur WS upgrade: %v", err))
		return
	}

	s.wsRegister(conn)
	defer s.wsUnregister(conn)

	fullState, err := s.getFullState()
	if err != nil {
		affichage.AffichageW("web", fmt.Sprintf("Impossible d'obtenir l'état initial: %v", err))
	} else {
		if err := conn.WriteJSON(fullState); err != nil {
			affichage.AffichageW("web", fmt.Sprintf("Erreur envoi état initial: %v", err))
		} else {
			affichage.AffichageI("web", "État initial envoyé au nouveau client")
		}
	}

	affichage.AffichageI("web", "Client WS connecté, en attente de messages...")

	// Boucle de lecture des messages du client
	for {
		var msg map[string]interface{}
		// Lit un message JSON du client via la connexion WebSocket
		if err := conn.ReadJSON(&msg); err != nil {
			break
		}
		s.handleClientAction(msg)
	}
}

// wsRegister ajoute un client à la liste
func (s *Server) wsRegister(conn *websocket.Conn) {
	s.wsMu.Lock()
	defer s.wsMu.Unlock()
	s.wsClients[conn] = true
	affichage.AffichageI("web", fmt.Sprintf("WS client enregistré (total: %d)", len(s.wsClients)))
}

// wsUnregister retire un client de la liste
func (s *Server) wsUnregister(conn *websocket.Conn) {
	s.wsMu.Lock()
	defer s.wsMu.Unlock()
	delete(s.wsClients, conn)
	conn.Close()
	affichage.AffichageI("web", fmt.Sprintf("WS client désenregistré (total: %d)", len(s.wsClients)))
}

// handleClientAction reçoit une action du client et la renvoie au moteur
func (s *Server) handleClientAction(msg map[string]interface{}) {
	// Récupère le type d'action et la parse
	actType, _ := msg["type"].(string)

	var req types.ActionRequest
	switch actType {
	case "EnvoyerSoldats":
		req = types.ActionRequest{
			Type: "EnvoyerSoldats",
			J_id: s.joueurID,
			Src:  int(msg["campSourceID"].(float64)),
			Dst:  int(msg["campDestinationID"].(float64)),
			Qty:  float64(int(msg["nombreSoldats"].(float64))),
		}
	case "DeplacerJoueur":
		req = types.ActionRequest{
			Type: "DeplacerJoueur",
			J_id: s.joueurID,
			Src:  int(msg["campSourceID"].(float64)),
			Dst:  int(msg["campDestinationID"].(float64)),
		}
	case "Snapshot":
		req = types.ActionRequest{
			Type: "Snapshot",
		}
	case "SUPPRIMER":
		req = types.ActionRequest{
			Type: "demandeSuppression",
			J_id: s.joueurID,
		}
	case "AJOUTER":
		req = types.ActionRequest{
			Type: "demandeAjout",
			J_id: s.joueurID,
		}
	case "LoadSnapshot":
		snapshotBrut, ok := msg["snapshot"]
		if !ok {
			affichage.AffichageW("web", "LoadSnapshot sans champ snapshot")
			return
		}

		donnees, err := json.Marshal(snapshotBrut)
		if err != nil {
			affichage.AffichageE("web", fmt.Sprintf("LoadSnapshot invalide: %v", err))
			return
		}

		req = types.ActionRequest{
			Type:     "LoadSnapshot",
			J_id:     s.joueurID,
			Snapshot: donnees,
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
	// Boucle infinie qui reçoit les updates et les propage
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

// getFullState interroge le moteur pour obtenir l'état complet du jeu.
func (s *Server) getFullState() (types.StateUpdate, error) {
	respChan := make(chan types.ConfigResponse, 1)
	select {
	case s.configReqChan <- types.ConfigRequest{ResponseChan: respChan}:
	case <-time.After(5 * time.Second):
		return types.StateUpdate{}, fmt.Errorf("timeout requesting config from engine")
	}

	select {
	case config := <-respChan:
		update := types.StateUpdate{
			Camps:     config.Camps,
			Joueurs:   config.Joueurs,
			Timestamp: config.Timestamp,
		}
		return update, nil
	case <-time.After(5 * time.Second):
		return types.StateUpdate{}, fmt.Errorf("timeout waiting for config response")
	}
}
