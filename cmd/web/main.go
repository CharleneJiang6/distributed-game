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
	}

	// Goroutine qui lit la sortie du contrôleur et la dispatche
	go s.traiterSortieController()

	// Goroutine qui exécute séquentiellement les actions (avec demande SC)
	go m.traiterActions()

	time.Sleep(10000 * time.Millisecond) // attendre que le contrôleur soit prêt
	// Goroutine de génération automatique de soldats
	go s.genererSoldatsAuto()

	// Goroutine de respawn automatique
	go s.respawnAuto()

	return s
}

// ─── Démarrage ────────────────────────────────────────────────────────────────

func (s *Server) Demarrer(port int) {
	affichage.AffichageI("web", fmt.Sprintf("Démarrage — site=%d joueur=%d port=%d", s.siteID, s.joueurID, port))

	http.HandleFunc("/", s.serveHTML)
	http.HandleFunc("/api/config", s.handleConfig)
	http.HandleFunc("/ws", s.traiterWs)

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