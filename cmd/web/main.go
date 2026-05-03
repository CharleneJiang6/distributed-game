package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	constante "sr05_projet/internal/constante"
	"sr05_projet/internal/jeu/action"
	etat "sr05_projet/internal/jeu/etat"
	modele "sr05_projet/internal/jeu/modele"
	constante "sr05_projet/internal/constantes"
	"sr05_projet/internal/jeu"
	"sr05_projet/pkg/affichage"
	"sr05_projet/pkg/controleur/distribue"
)

// ─── Structures ───────────────────────────────────────────────────────────────

type StateUpdate struct {
	Camps     map[int]map[string]interface{} `json:"camps"`
	Joueurs   map[int]map[string]interface{} `json:"joueurs"`
	Timestamp int                            `json:"timestamp"`
}

type ClientPageData struct {
	JoueurLocalID int
}

// MoteurJeu encapsule l'état du jeu avec mutex
type MoteurJeu struct {
	mu    sync.RWMutex
	etat  *etat.EtatJeu
}

func NewMoteurJeu(camps map[int]*modele.Camp, joueurs map[int]*modele.Joueur) *MoteurJeu {
	// Copie profonde des camps
	campsCopie := make(map[int]*modele.Camp)
	for id, c := range camps {
		copie := modele.NewCamp(c.GetId(), c.GetNom(), c.GetNbSoldats(), c.GetVoisins(), c.GetProprietaireId())
		campsCopie[id] = copie
	}
	// Copie profonde des joueurs
	joueursCopie := make(map[int]*modele.Joueur)
	for id, j := range joueurs {
		copie := modele.NewJoueur(j.GetId(), j.GetEquipeId(), j.GetCampActuelId(), j.GetBaseApparitionId(), j.GetEstVivant(), j.GetPseudonyme())
		joueursCopie[id] = copie
	}
	return &MoteurJeu{
		etat: etat.NewEtatJeu(campsCopie, joueursCopie),
	}
}

func (m *MoteurJeu) ExecuterAction(act action.Action) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !act.EstValide(m.etat) {
		return false
	}
	act.Executer(m.etat)
	return true
}

func (m *MoteurJeu) GetEtat() *etat.EtatJeu {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.etat
}

// ─── Serveur ──────────────────────────────────────────────────────────────────

type Server struct {
	joueurID   int
	siteID     int
	moteur     *MoteurJeu
	estampille *distribue.Estampille

	// WebSocket clients
	wsMu      sync.RWMutex
	wsClients map[*websocket.Conn]bool
	upgrader  websocket.Upgrader

	// Peers TCP
	peersMu sync.RWMutex
	peers   map[int]net.Conn
}

// Ports TCP par site (pour le réseau peer-to-peer)
var sitePorts = map[int]int{1: 9001, 2: 9002, 3: 9003, 4: 9004}

func NewServer(joueurID, siteID int) *Server {
	affichage.Init("web")
	return &Server{
		joueurID:   joueurID,
		siteID:     siteID,
		moteur:     NewMoteurJeu(constante.Camps, constante.Joueurs),
		estampille: distribue.NewEstampille(),
		wsClients:  make(map[*websocket.Conn]bool),
		upgrader:   websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }},
		peers:      make(map[int]net.Conn),
	}
}

// ─── WebSocket ────────────────────────────────────────────────────────────────

func (s *Server) wsRegister(conn *websocket.Conn) {
	s.wsMu.Lock()
	s.wsClients[conn] = true
	s.wsMu.Unlock()
	affichage.AffichageI("web", fmt.Sprintf("WS client connecté (total: %d)", len(s.wsClients)))
}

func (s *Server) wsUnregister(conn *websocket.Conn) {
	s.wsMu.Lock()
	delete(s.wsClients, conn)
	conn.Close()
	s.wsMu.Unlock()
}

// pushState envoie l'état courant à tous les clients WebSocket locaux
func (s *Server) pushState() {
	e := s.moteur.GetEtat()

	campsJSON := make(map[int]map[string]interface{})
	for id, c := range e.GetCamps() {
		campsJSON[id] = map[string]interface{}{
			"id":           c.GetId(),
			"nom":          c.GetNom(),
			"nbSoldats":    c.GetNbSoldats(),
			"proprietaire": c.GetProprietaireId(),
			"voisins":      c.GetVoisins(),
		}
	}

	joueursJSON := make(map[int]map[string]interface{})
	for id, j := range e.GetJoueurs() {
		joueursJSON[id] = map[string]interface{}{
			"id":         j.GetId(),
			"pseudonyme": j.GetPseudonyme(),
			"equipe":     j.GetEquipeId(),
			"campActuel": j.GetCampActuelId(),
			"vivant":     j.GetEstVivant(),
			"elimine":    j.GetEstElimine(),
		}
	}

	update := StateUpdate{
		Camps:     campsJSON,
		Joueurs:   joueursJSON,
		Timestamp: s.estampille.GetValeur(),
	}

	s.wsMu.RLock()
	defer s.wsMu.RUnlock()
	for conn := range s.wsClients {
		if err := conn.WriteJSON(update); err != nil {
			go s.wsUnregister(conn)
		}
	}
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		affichage.AffichageE("web", fmt.Sprintf("Erreur WS upgrade: %v", err))
		return
	}
	s.wsRegister(conn)
	defer s.wsUnregister(conn)

	// Envoyer l'état initial
	s.pushState()

	// Boucle de réception des actions du navigateur
	for {
		var msg map[string]interface{}
		if err := conn.ReadJSON(&msg); err != nil {
			break
		}
		s.handleActionFromClient(msg)
	}
}

// ─── Actions ──────────────────────────────────────────────────────────────────

// handleActionFromClient traite une action reçue du navigateur local
func (s *Server) handleActionFromClient(msg map[string]interface{}) {
	actType, _ := msg["type"].(string)

	switch actType {
	case "envoyer_soldats":
		src := int(msg["campSourceID"].(float64))
		dst := int(msg["campDestinationID"].(float64))
		qty := int(msg["nombreSoldats"].(float64))

		act := &action.ActionEnvoyerSoldats{
			JoueurID:          s.joueurID,
			CampSourceID:      src,
			CampDestinationID: dst,
			NombreSoldats:     float64(qty),
		}
		if !s.moteur.ExecuterAction(act) {
			affichage.AffichageE("web", fmt.Sprintf("Action envoyer_soldats invalide: src=%d dst=%d qty=%d", src, dst, qty))
			return
		}
		s.estampille.Incrementer()
		actionMsg := fmt.Sprintf("action=envoyer_soldats src=%d dst=%d qty=%d joueur=%d hlg=%d", src, dst, qty, s.joueurID, s.estampille.GetValeur())
		s.broadcastToPeers(actionMsg, -1)
		affichage.AffichageS("web", fmt.Sprintf("envoyer_soldats exécuté et propagé: %s", actionMsg))

	case "deplacer_joueur":
		src := int(msg["campSourceID"].(float64))
		dst := int(msg["campDestinationID"].(float64))

		act := &action.ActionDeplacerJoueur{
			JoueurID:          s.joueurID,
			CampSourceID:      src,
			CampDestinationID: dst,
		}
		if !s.moteur.ExecuterAction(act) {
			affichage.AffichageE("web", fmt.Sprintf("Action deplacer_joueur invalide: src=%d dst=%d", src, dst))
			return
		}
		s.estampille.Incrementer()
		actionMsg := fmt.Sprintf("action=deplacer_joueur src=%d dst=%d joueur=%d hlg=%d", src, dst, s.joueurID, s.estampille.GetValeur())
		s.broadcastToPeers(actionMsg, -1)
		affichage.AffichageS("web", fmt.Sprintf("deplacer_joueur exécuté et propagé: %s", actionMsg))

	default:
		affichage.AffichageW("web", fmt.Sprintf("Action inconnue: %s", actType))
		return
	}

	s.pushState()
}

// parseAndExecuteAction parse un message d'action texte et l'exécute sur le moteur local
func (s *Server) parseAndExecuteAction(msg string) bool {
	parts := strings.Fields(msg)
	vals := make(map[string]string)
	for _, p := range parts {
		kv := strings.SplitN(p, "=", 2)
		if len(kv) == 2 {
			vals[kv[0]] = kv[1]
		}
	}

	hlg, _ := strconv.Atoi(vals["hlg"])
	s.estampille.Recaler(hlg)

	src, _ := strconv.Atoi(vals["src"])
	dst, _ := strconv.Atoi(vals["dst"])
	joueurID, _ := strconv.Atoi(vals["joueur"])

	var act action.Action
	switch vals["action"] {
	case "envoyer_soldats":
		qty, _ := strconv.Atoi(vals["qty"])
		act = &action.ActionEnvoyerSoldats{
			JoueurID:          joueurID,
			CampSourceID:      src,
			CampDestinationID: dst,
			NombreSoldats:     float64(qty),
		}
	case "deplacer_joueur":
		act = &action.ActionDeplacerJoueur{
			JoueurID:          joueurID,
			CampSourceID:      src,
			CampDestinationID: dst,
		}
	default:
		affichage.AffichageW("web", fmt.Sprintf("Action peer inconnue: %s", vals["action"]))
		return false
	}

	if s.moteur.ExecuterAction(act) {
		affichage.AffichageS("web", fmt.Sprintf("Action peer '%s' exécutée: joueur=%d src=%d dst=%d", vals["action"], joueurID, src, dst))
		s.pushState()
		return true
	}

	affichage.AffichageE("web", fmt.Sprintf("Action peer '%s' invalide: joueur=%d src=%d dst=%d", vals["action"], joueurID, src, dst))
	return false
}

// ─── Réseau TCP peer-to-peer ──────────────────────────────────────────────────

func (s *Server) broadcastToPeers(msg string, exceptID int) {
	s.peersMu.RLock()
	defer s.peersMu.RUnlock()
	if len(s.peers) == 0 {
		affichage.AffichageW("web", "Aucun peer connecté — message non propagé !")
		return
	}
	for id, conn := range s.peers {
		if id == exceptID {
			continue
		}
		affichage.AffichageI("web", fmt.Sprintf("→ Envoi action au peer %d", id))
		if _, err := fmt.Fprintln(conn, msg); err != nil {
			affichage.AffichageE("web", fmt.Sprintf("Erreur envoi peer %d: %v", id, err))
		}
	}
}

func (s *Server) handlePeerMessage(msg string, fromID int) {
	affichage.AffichageI("web", fmt.Sprintf("← Message reçu du peer %d: %s", fromID, msg))
	if !strings.HasPrefix(msg, "action=") {
		affichage.AffichageW("web", fmt.Sprintf("Message peer ignoré (pas une action): %s", msg))
		return
	}
	s.parseAndExecuteAction(msg)
}

func (s *Server) connectToPeers() {
	go s.listenPeers()
	time.Sleep(500 * time.Millisecond)

	for peerID, port := range sitePorts {
		if peerID >= s.siteID {
			continue
		}
		go s.dialPeer(peerID, fmt.Sprintf("localhost:%d", port))
	}

	// Log périodique des peers connectés
	go func() {
		for {
			time.Sleep(5 * time.Second)
			s.peersMu.RLock()
			ids := make([]int, 0, len(s.peers))
			for id := range s.peers {
				ids = append(ids, id)
			}
			s.peersMu.RUnlock()
			affichage.AffichageI("web", fmt.Sprintf("Peers connectés: %v (site=%d)", ids, s.siteID))
		}
	}()
}

func (s *Server) dialPeer(peerID int, addr string) {
	for {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			affichage.AffichageW("web", fmt.Sprintf("Peer %d inaccessible, retry dans 2s: %v", peerID, err))
			time.Sleep(2 * time.Second)
			continue
		}

		// Handshake : envoyer notre ID
		fmt.Fprintf(conn, "HELLO siteID=%d\n", s.siteID)

		s.peersMu.Lock()
		s.peers[peerID] = conn
		s.peersMu.Unlock()

		affichage.AffichageS("web", fmt.Sprintf("Connecté au peer %d", peerID))

		s.readPeerMessages(conn, peerID)

		s.peersMu.Lock()
		delete(s.peers, peerID)
		s.peersMu.Unlock()

		affichage.AffichageW("web", fmt.Sprintf("Peer %d déconnecté, retry dans 2s", peerID))
		time.Sleep(2 * time.Second)
	}
}

func (s *Server) listenPeers() {
	port := sitePorts[s.siteID]
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		affichage.AffichageE("web", fmt.Sprintf("Impossible d'écouter sur le port %d: %v", port, err))
		return
	}
	defer ln.Close()
	affichage.AffichageS("web", fmt.Sprintf("Écoute peers sur :%d", port))

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go s.handleIncomingPeer(conn)
	}
}

func (s *Server) handleIncomingPeer(conn net.Conn) {
	scanner := bufio.NewScanner(conn)

	var peerID int
	if scanner.Scan() {
		line := scanner.Text()
		fmt.Sscanf(line, "HELLO siteID=%d", &peerID)
	}

	if peerID == 0 {
		affichage.AffichageE("web", "Peer inconnu (handshake échoué), connexion fermée")
		conn.Close()
		return
	}

	s.peersMu.Lock()
	s.peers[peerID] = conn
	s.peersMu.Unlock()

	affichage.AffichageS("web", fmt.Sprintf("Peer %d enregistré (entrant) — peers total: %d", peerID, func() int {
		s.peersMu.RLock(); defer s.peersMu.RUnlock(); return len(s.peers)
	}()))

	s.readPeerMessages(conn, peerID)

	s.peersMu.Lock()
	delete(s.peers, peerID)
	s.peersMu.Unlock()
	affichage.AffichageW("web", fmt.Sprintf("Peer %d déconnecté", peerID))
}

func (s *Server) readPeerMessages(conn net.Conn, peerID int) {
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		msg := scanner.Text()
		if msg != "" {
			s.handlePeerMessage(msg, peerID)
		}
	}
}

// ─── HTTP handlers ────────────────────────────────────────────────────────────

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	e := s.moteur.GetEtat()

	var campsResp []map[string]interface{}
	for _, c := range e.GetCamps() {
		campsResp = append(campsResp, map[string]interface{}{
			"id":           c.GetId(),
			"nom":          c.GetNom(),
			"nbSoldats":    c.GetNbSoldats(),
			"voisins":      c.GetVoisins(),
			"proprietaire": c.GetProprietaireId(),
		})
	}

	var joueursResp []map[string]interface{}
	for _, j := range e.GetJoueurs() {
		joueursResp = append(joueursResp, map[string]interface{}{
			"id":         j.GetId(),
			"pseudo":     j.GetPseudonyme(),
			"equipe":     j.GetEquipeId(),
			"campActuel": j.GetCampActuelId(),
		})
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"camps":         campsResp,
		"joueurs":       joueursResp,
		"joueurLocalId": s.joueurID,
		"siteID":        s.siteID,
		"timestamp":     s.estampille.GetValeur(),
	})
}

func (s *Server) serveHTML(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("cmd/web/client.html")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	tmpl.Execute(w, ClientPageData{JoueurLocalID: s.joueurID})
}

// ─── Démarrage ────────────────────────────────────────────────────────────────

func (s *Server) Demarrer(port int) {
	affichage.AffichageI("web", fmt.Sprintf("Démarrage — site=%d joueur=%d port=%d", s.siteID, s.joueurID, port))

	go s.connectToPeers()

	http.HandleFunc("/", s.serveHTML)
	http.HandleFunc("/api/config", s.handleConfig)
	http.HandleFunc("/ws", s.handleWebSocket)

	addr := fmt.Sprintf(":%d", port)
	affichage.AffichageS("web", fmt.Sprintf("Serveur HTTP sur %s", addr))
	if err := http.ListenAndServe(addr, nil); err != nil {
		affichage.AffichageE("web", fmt.Sprintf("Erreur serveur: %v", err))
	}
}

func main() {
	port   := flag.Int("port", 8080, "Port HTTP du serveur")
	joueur := flag.Int("joueur", 1, "ID du joueur (1-4)")
	site   := flag.Int("site", 1, "ID du site (1-4)")
	flag.Parse()

	s := NewServer(*joueur, *site)
	s.Demarrer(*port)
}