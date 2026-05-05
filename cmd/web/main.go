package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"net/url"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"sr05_projet/internal/jeu/action"
	etat "sr05_projet/internal/jeu/etat"
	//jeu "sr05_projet/internal/jeu/action"
	modele "sr05_projet/internal/jeu/modeles"
	constante "sr05_projet/internal/constantes"
	"sr05_projet/pkg/affichage"
	"sr05_projet/pkg/controleur"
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
	mu   sync.RWMutex
	etat *etat.EtatJeu
}

func NewMoteurJeu(camps map[int]*modele.Camp, joueurs map[int]*modele.Joueur) *MoteurJeu {
	campsCopie := make(map[int]*modele.Camp)
	for id, c := range camps {
		copie := modele.NewCamp(c.GetId(), c.GetNom(), c.GetNbSoldats(), c.GetVoisins(), c.GetProprietaireId())
		campsCopie[id] = copie
	}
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

// ActionRequest représente une action à exécuter localement (après obtention de la SC)
type ActionRequest struct {
	Type string
	Src  int
	Dst  int
	Qty  float64
	Camp    int
	j_id  int
}

// ─── Serveur ──────────────────────────────────────────────────────────────────

type Server struct {
	joueurID int
	siteID   int // 1..4
	moteur   *MoteurJeu

	// Contrôleur distribué
	orchestrateur    *controleur.Orchestrateur
	ctrlStdinWriter  *os.File // écriture vers stdin du contrôleur
	ctrlStdoutReader *os.File // lecture depuis stdout du contrôleur

	// Canal pour récupérer l'autorisation debutSC
	debutSCChan chan struct{}

	// Canal pour les actions à exécuter (sérialise l’accès SC)
	actionReqChan chan ActionRequest

	// WebSocket clients
	wsMu      sync.RWMutex
	wsClients map[*websocket.Conn]bool
	upgrader  websocket.Upgrader

	// Peers TCP
	peersMu sync.RWMutex
	peers   map[int]net.Conn // peerID (1..4) -> connexion
}

var sitePorts = map[int]int{1: 9001, 2: 9002, 3: 9003, 4: 9004}

func NewServer(joueurID, siteID int) *Server {
	affichage.Init("web")

	// ID pour le contrôleur : 0‑based
	ctrlSiteID := siteID - 1
	orch := controleur.NouvelOrchestateur(ctrlSiteID, controleur.NombreSites)

	// Création des pipes pour rediriger stdin/stdout du contrôleur
	stdinR, stdinW, err := os.Pipe()
	if err != nil {
		panic(fmt.Sprintf("création pipe stdin: %v", err))
	}
	stdoutR, stdoutW, err := os.Pipe()
	if err != nil {
		panic(fmt.Sprintf("création pipe stdout: %v", err))
	}

	// Remplacement des flux standard pour le contrôleur
	os.Stdin = stdinR
	os.Stdout = stdoutW

	// Lancement de la boucle du contrôleur
	go orch.Demarrer()

	s := &Server{
		joueurID:         joueurID,
		siteID:           siteID,
		moteur:           NewMoteurJeu(constante.Camps, constante.Joueurs),
		orchestrateur:    orch,
		ctrlStdinWriter:  stdinW,
		ctrlStdoutReader: stdoutR,
		debutSCChan:      make(chan struct{}),
		actionReqChan:    make(chan ActionRequest, 50),
		wsClients:        make(map[*websocket.Conn]bool),
		upgrader:         websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }},
		peers:            make(map[int]net.Conn),
	}

	// Goroutine qui lit la sortie du contrôleur et la dispatche
	go s.processControllerOutput()

	// Goroutine qui exécute séquentiellement les actions (avec demande SC)
	go s.processActions()

	time.Sleep(10000 * time.Millisecond) // attendre que le contrôleur soit prêt
	// Goroutine de génération automatique de soldats
	go s.generateSoldiersAutomatically()

	// Goroutine de respawn automatique
	go s.respawnAutomatically()

	return s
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
		Timestamp: int(time.Now().UnixMilli()),
	}

	s.wsMu.Lock()
	defer s.wsMu.Unlock()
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

	s.pushState()

	for {
		var msg map[string]interface{}
		if err := conn.ReadJSON(&msg); err != nil {
			break
		}
		s.handleActionFromClient(msg)
	}
}

// ─── Actions du client Web ────────────────────────────────────────────────────

func (s *Server) handleActionFromClient(msg map[string]interface{}) {
	affichage.AffichageE("web", fmt.Sprintf("Action reçue du client: %v", msg))
	actType, _ := msg["type"].(string)

	var req ActionRequest
	switch actType {
	case "EnvoyerSoldats":
		req = ActionRequest{
			Type:   "EnvoyerSoldats",
			j_id:   s.joueurID,
			Src:    int(msg["campSourceID"].(float64)),
			Dst:    int(msg["campDestinationID"].(float64)),
			Qty:    float64(int(msg["nombreSoldats"].(float64))),
		}
	case "DeplacerJoueur":
		req = ActionRequest{
			Type:   "DeplacerJoueur",
			j_id:   s.joueurID,
			Src:    int(msg["campSourceID"].(float64)),
			Dst:    int(msg["campDestinationID"].(float64)),
		}
	default:
		affichage.AffichageW("web", fmt.Sprintf("Action inconnue: %s", actType))
		return
	}

	s.actionReqChan <- req
}

// ─── Exécution séquentielle avec SC ──────────────────────────────────────────

func (s *Server) processActions() {
	for req := range s.actionReqChan {
		// Demander la section critique
		s.ecrireControleur(controleur.DemandeSC)
		affichage.AffichageI("web", "attente debutSC...")

		// Attendre l’autorisation
		<-s.debutSCChan
		affichage.AffichageS("web", "debutSC reçu")

		// Exécution locale
		var act action.Action
		var err error
		
		switch req.Type {
		case "EnvoyerSoldats":
			// Format pour TransformerMsgEnAction: "env,qty,site"
			msg := fmt.Sprintf("env,%d,%d", int(req.Qty), req.Dst)
			act, err = action.TransformerMsgEnAction(msg, s.moteur.GetEtat(), req.j_id)
		case "DeplacerJoueur":
			// Format pour TransformerMsgEnAction: "dep,site"
			msg := fmt.Sprintf("dep,%d", req.Dst)
			act, err = action.TransformerMsgEnAction(msg, s.moteur.GetEtat(), req.j_id)
		case "GenererSoldats":
			act = &action.ActionGenererSoldats{
				JoueurID: req.j_id,
				CampID:   req.Camp,
				Quantite: int(req.Qty),
			}
		case "VerifierRespawn":
			act = &action.ActionVerifierRespawn{
				JoueurID: req.j_id,
			}
		default:
			affichage.AffichageW("web", fmt.Sprintf("Type d'action inconnu: %s", req.Type))
			s.ecrireControleur(controleur.FinSC)
			continue
		}
		
		if err != nil {
			affichage.AffichageW("web", fmt.Sprintf("Création action échouée: %v", err))
			s.ecrireControleur(controleur.FinSC)
			continue
		}

		donneesJSON, err := action.TraiterAction(act, s.moteur.GetEtat())
		if err != nil {
			affichage.AffichageE("web", fmt.Sprintf("échec sérialisation réseau: %v", err))
			s.ecrireControleur(controleur.FinSC) // ne pas oublier de libérer la SC
			continue
		}
		act.Executer(s.moteur.GetEtat())
		s.pushState()
		encoded := url.QueryEscape(string(donneesJSON))
		s.ecrireControleur(controleur.Update + encoded)
		s.ecrireControleur(controleur.FinSC)
		affichage.AffichageI("web", "finSC envoyé")
	}
}

// generateSoldiersAutomatically génère automatiquement des soldats toutes les 5 secondes
// La quantité générée = nombre de camps possédés par l'équipe du joueur
func (s *Server) generateSoldiersAutomatically() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		e := s.moteur.GetEtat()

		// Trouver le joueur actuel
		joueur := e.GetJoueurById(s.joueurID)
		if joueur == nil {
			continue
		}

		// Compter les camps possédés par l'équipe du joueur
		equipeID := joueur.GetEquipeId()
		campsPossedes := 0
		for _, camp := range e.GetCamps() {
			proprioID := camp.GetProprietaireId()
			if proprioID != -1 {
				proprio := e.GetJoueurById(proprioID)
				if proprio != nil && proprio.GetEquipeId() == equipeID {
					campsPossedes++
				}
			}
		}

		// Générer des soldats pour le camp de spawn du joueur
		campApparition := joueur.GetBaseApparitionId()
		affichage.AffichageI("DEBUG", fmt.Sprintf("Génération auto: joueur %d possède %d camps → +%d soldats au camp %d", s.joueurID, campsPossedes, campsPossedes, campApparition))
		if campApparition != -1 && campsPossedes > 0 {
			req := ActionRequest{
				Type: "GenererSoldats",
				j_id: s.joueurID,
				Camp: campApparition,
				Qty:  float64(campsPossedes),
			}
			select {
			case s.actionReqChan <- req:
				affichage.AffichageI("web", fmt.Sprintf("génération auto: +%d soldats au camp %d", campsPossedes, campApparition))
			default:
				affichage.AffichageW("web", "canal actionReqChan plein, génération auto ignorée")
			}
		}
	}
}

// respawnAutomatically respawns automatically every 5 seconds
// The quantity generated = number of camps owned by the player's team
func (s *Server) respawnAutomatically() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		e := s.moteur.GetEtat()

		// Trouver le joueur actuel
		joueur := e.GetJoueurById(s.joueurID)
		if joueur == nil || joueur.GetEstVivant() || joueur.GetEstElimine() {
			continue
		}
		if (time.Now().Unix() > joueur.GetTimerRespawn()) {
			req := ActionRequest{
				Type: "VerifierRespawn",
				j_id: s.joueurID,
			}
			select {
			case s.actionReqChan <- req:
				affichage.AffichageI("web", fmt.Sprintf("vérification respawn pour joueur %d", s.joueurID))
			default:
				affichage.AffichageW("web", "canal actionReqChan plein, vérification respawn ignorée")
			}
		}
	}
}


// ecrireControleur écrit une ligne dans le stdin du contrôleur
func (s *Server) ecrireControleur(msg string) {
	fmt.Fprintln(s.ctrlStdinWriter, msg)
}

// formatActionMessage transforme une ActionRequest en chaîne propagation
func formatActionMessage(req ActionRequest) string {
	switch req.Type {
	case "EnvoyerSoldats":
		return fmt.Sprintf("envoyer_soldats j_id=%d src=%d dst=%d qty=%d ",
			req.Src, req.Dst, int(req.Qty), req.j_id)
	case "DeplacerJoueur":
		return fmt.Sprintf("deplacer_joueur j_id=%d src=%d dst=%d ",
			req.j_id, req.Src, req.Dst)
	default:
		return ""
	}
}

// ─── Lecture de la sortie du contrôleur ──────────────────────────────────────

func (s *Server) processControllerOutput() {
    scanner := bufio.NewScanner(s.ctrlStdoutReader)
    for scanner.Scan() {
        line := scanner.Text()
        if line == "" {
            continue
        }

        switch {
        case line == controleur.DebutSC:
            select {
            case s.debutSCChan <- struct{}{}:
            default:
                affichage.AffichageW("web", "debutSC reçu mais personne en attente")
            }

        case strings.HasPrefix(line, controleur.SepChamps+controleur.SepCleVal):
            netMsg := convertCtrlIDsToNet(line)
            s.broadcastToPeers(netMsg, -1)

        default:
			s.applyRemoteUpdate(line)
        }
    }
}

// applyRemoteUpdate traite le payload applicatif renvoyé par le contrôleur.
func (s *Server) applyRemoteUpdate(msg string) {
	if strings.HasPrefix(msg, ",=") {
		affichage.AffichageW("web", fmt.Sprintf("payload applicatif inattendu: %s", msg))
		return
	}

	jsonData, err := url.QueryUnescape(msg)
	if err != nil {
		affichage.AffichageE("web", fmt.Sprintf("décodage URL échec: %v", err))
		return
	}

	act, err := action.DecoderActionReseau([]byte(jsonData))
	if err != nil {
		affichage.AffichageE("web", fmt.Sprintf("décodage action échec: %v", err))
		return
	}

	affichage.AffichageI("web", fmt.Sprintf("UPDATE appliqué depuis ctrl: %s", act))
	if s.moteur.ExecuterAction(act) {
		s.pushState()
		affichage.AffichageS("web", "action distante appliquée")
	} else {
		affichage.AffichageE("web", "action distante invalide")
	}
}

// ─── Conversion d'identifiants réseau ↔ contrôleur ──────────────────────────

// convertCtrlIDsToNet convertit les IDs 0‑based → 1‑based (src, dest)
func convertCtrlIDsToNet(msg string) string {
	return replaceIDs(msg, +1)
}

// convertNetIDsToCtrl convertit les IDs 1‑based → 0‑based (src, dest)
func convertNetIDsToCtrl(msg string) string {
	return replaceIDs(msg, -1)
}

func replaceIDs(msg string, delta int) string {
	replacer := func(field string) string {
		kv := strings.SplitN(field, "=", 2)
		if len(kv) != 2 {
			return field
		}
		val, err := strconv.Atoi(kv[1])
		if err != nil {
			return field
		}
		return kv[0] + "=" + strconv.Itoa(val+delta)
	}

	// Découpage selon ",="
	champs := strings.Split(msg, ",=")
	for i, ch := range champs {
		if i == 0 {
			champs[i] = strings.TrimPrefix(ch, ",")
			if champs[i] == "" {
				continue
			}
		}
		if strings.HasPrefix(ch, "src") || strings.HasPrefix(ch, "dest") {
			champs[i] = replacer(ch)
		}
	}
	return strings.Join(champs, ",=")
}

// ─── Réseau TCP (peers) ──────────────────────────────────────────────────────

func (s *Server) broadcastToPeers(msg string, exceptID int) {
	s.peersMu.RLock()
	defer s.peersMu.RUnlock()
	if len(s.peers) == 0 {
		// Ce n'est pas une erreur bloquante, juste un avertissement
		affichage.AffichageW("web", "Aucun peer connecté — message non propagé !")
		return
	}
	for id, conn := range s.peers {
		if id == exceptID {
			continue
		}
		affichage.AffichageI("web", fmt.Sprintf("→ Envoi message peer %d", id))
		if _, err := fmt.Fprintln(conn, msg); err != nil {
			affichage.AffichageE("web", fmt.Sprintf("Erreur envoi peer %d: %v", id, err))
		}
	}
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

	affichage.AffichageS("web", fmt.Sprintf("Peer %d enregistré (entrant)", peerID))

	s.readPeerMessages(conn, peerID)
}

func (s *Server) readPeerMessages(conn net.Conn, peerID int) {
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		msg := scanner.Text()
		if msg == "" {
			continue
		}

		// Les messages commençant par ",=" sont des messages de contrôle
		if strings.HasPrefix(msg, ",=") {
			s.ecrireControleur(convertNetIDsToCtrl(msg))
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
		"timestamp":     time.Now().UnixMilli(),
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