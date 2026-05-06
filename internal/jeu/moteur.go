package jeu

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	constante "sr05_projet/internal/constantes"
	"sr05_projet/internal/jeu/action"
	"sr05_projet/internal/jeu/etat"
	"sr05_projet/internal/jeu/modeles"
	"sr05_projet/internal/web"
	"sr05_projet/pkg/affichage"
	"sr05_projet/pkg/controleur"
	"strings"
	"sync"
	"time"
)

// MoteurJeu orchestre la logique du jeu : états, actions, modèles
type MoteurJeu struct {
	etatActuel *etat.EtatJeu
	joueurID   int
	equipeID   int

	mutex sync.Mutex // pour protéger l'accès à l'état du jeu

	//Canaux de communication avec Serveur
	inServChan  chan string
	outServChan chan web.ActionRequest

	//Canal pour synchronisation de la section critique
	debutSCChan chan struct{}
}

// Initialiser crée une nouvelle instance du moteur avec l'état initial
func (m *MoteurJeu) Initialiser(camps map[int]*modeles.Camp, joueurs map[int]*modeles.Joueur, joueurID int) {
	m.etatActuel = etat.NewEtatJeu(camps, joueurs)
	m.joueurID = joueurID
	// Récupérer l'équipe du joueur courant
	if j := m.etatActuel.GetJoueurById(joueurID); j != nil {
		m.equipeID = j.GetEquipeId()
	}
	m.inServChan = make(chan string)
	m.outServChan = make(chan web.ActionRequest)
	m.debutSCChan = make(chan struct{})
}

// GetEtatActuel retourne l'état actuel du jeu
func (m *MoteurJeu) GetEtatActuel() *etat.EtatJeu {
	return m.etatActuel
}

// GetJoueurID retourne l'ID du joueur courant
func (m *MoteurJeu) GetJoueurID() int {
	return m.joueurID
}

// GetEquipeID retourne l'ID de l'équipe du joueur
func (m *MoteurJeu) GetEquipeID() int {
	return m.equipeID
}

// ExecuterAction valide et exécute une action si elle est valide
func (m *MoteurJeu) ExecuterAction(a action.Action) bool {
	if a.EstValide(m.etatActuel) {
		a.Executer(m.etatActuel)
		return true
	}
	return false
}

// AfficherEtat affiche l'état actuel du jeu (table et graphique)
func (m *MoteurJeu) AfficherEtat() {
	etat.AfficherCarteTable(m.etatActuel.GetCamps(), m.etatActuel.GetJoueurs())
	//etat.AfficherCarteGraphique(m.etatActuel.GetCamps(), m.etatActuel.GetJoueurs())
}

func (m *MoteurJeu) EnvoiEtatServeur() {
	//Envoi de l'état actuel du jeu au serveur pour mise à jour de l'interface web
	m.mutex.Lock()
	defer m.mutex.Unlock()
	e := m.etatActuel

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

	update := web.StateUpdate{
		Camps:     campsJSON,
		Joueurs:   joueursJSON,
		Timestamp: int(time.Now().UnixMilli()),
	}

	updateBytes, _ := json.Marshal(update)
	m.inServChan <- string(updateBytes)
}

func (m *MoteurJeu) ecrireControleur(msg string) {
	fmt.Println(msg)
}

func (m *MoteurJeu) TraiterActionServeur() {
	for req := range m.outServChan {
		// Demander la section critique
		m.ecrireControleur(controleur.DemandeSC)
		affichage.AffichageI("web", "attente debutSC...")

		// Attendre l’autorisation
		<-m.debutSCChan
		affichage.AffichageS("web", "debutSC reçu")

		m.mutex.Lock() // entrer en section critique
		// Exécution locale
		var act action.Action
		var err error

		switch req.Type {
		case "EnvoyerSoldats":
			// Format pour TransformerMsgEnAction: "env,qty,site"
			msg := fmt.Sprintf("env,%d,%d", int(req.Qty), req.Dst)
			act, err = action.TransformerMsgEnAction(msg, m.etatActuel, req.J_id)
		case "DeplacerJoueur":
			// Format pour TransformerMsgEnAction: "dep,site"
			msg := fmt.Sprintf("dep,%d", req.Dst)
			act, err = action.TransformerMsgEnAction(msg, m.etatActuel, req.J_id)
		case "GenererSoldats":
			act = &action.ActionGenererSoldats{
				JoueurID: req.J_id,
				CampID:   req.Camp,
				Quantite: int(req.Qty),
			}
		case "VerifierRespawn":
			act = &action.ActionVerifierRespawn{
				JoueurID: req.J_id,
			}
		default:
			affichage.AffichageW("web", fmt.Sprintf("Type d'action inconnu: %s", req.Type))
			m.mutex.Unlock()
			m.ecrireControleur(controleur.FinSC)
			continue
		}

		if err != nil {
			affichage.AffichageW("web", fmt.Sprintf("Création action échouée: %v", err))
			m.mutex.Unlock()
			m.ecrireControleur(controleur.FinSC)
			continue
		}

		donneesJSON, err := action.TraiterAction(act, m.etatActuel)
		if err != nil {
			affichage.AffichageE("web", fmt.Sprintf("échec sérialisation réseau: %v", err))
			m.mutex.Unlock()
			m.ecrireControleur(controleur.FinSC) // ne pas oublier de libérer la SC
			continue
		}
		act.Executer(m.etatActuel)
		m.mutex.Unlock()
		m.EnvoiEtatServeur() // Mettre à jour l'état sur le serveur après exécution
		encoded := url.QueryEscape(string(donneesJSON))
		m.ecrireControleur(controleur.Update + encoded)
		m.ecrireControleur(controleur.FinSC)
		affichage.AffichageI("web", "finSC envoyé")
	}
}

func (m *MoteurJeu) GenererSoldatsAutomatiquement() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		m.mutex.Lock()
		e := m.etatActuel

		// Trouver le joueur actuel
		joueur := e.GetJoueurById(m.joueurID)
		if joueur == nil {
			m.mutex.Unlock()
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
		m.mutex.Unlock()
		affichage.AffichageI("DEBUG", fmt.Sprintf("Génération auto: joueur %d possède %d camps → +%d soldats au camp %d", m.joueurID, campsPossedes, campsPossedes, campApparition))
		if campApparition != -1 && campsPossedes > 0 {
			req := web.ActionRequest{
				Type: "GenererSoldats",
				J_id: m.joueurID,
				Camp: campApparition,
				Qty:  float64(campsPossedes),
			}
			select {
			case m.outServChan <- req:
				affichage.AffichageI("web", fmt.Sprintf("génération auto: +%d soldats au camp %d", campsPossedes, campApparition))
			default:
				affichage.AffichageW("web", "canal outServChan plein, génération auto ignorée")
			}
		}
	}
}

func (m *MoteurJeu) ReapparitionJoueur() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		m.mutex.Lock()
		e := m.etatActuel

		// Trouver le joueur actuel
		joueur := e.GetJoueurById(m.joueurID)
		if joueur == nil || joueur.GetEstVivant() || joueur.GetEstElimine() {
			m.mutex.Unlock()
			continue
		}
		if time.Now().Unix() > joueur.GetTimerRespawn() {
			m.mutex.Unlock()
			req := web.ActionRequest{
				Type: "VerifierRespawn",
				J_id: m.joueurID,
			}
			select {
			case m.outServChan <- req:
				affichage.AffichageI("web", fmt.Sprintf("vérification respawn pour joueur %d", m.joueurID))
			default:
				affichage.AffichageW("web", "canal outServChan plein, vérification respawn ignorée")
			}
		}
		m.mutex.Unlock()
	}
}

func formatMessageAction(req web.ActionRequest) string {
	switch req.Type {
	case "EnvoyerSoldats":
		return fmt.Sprintf("envoyer_soldats j_id=%d src=%d dst=%d qty=%d ",
			req.Src, req.Dst, int(req.Qty), req.J_id)
	case "DeplacerJoueur":
		return fmt.Sprintf("deplacer_joueur j_id=%d src=%d dst=%d ",
			req.J_id, req.Src, req.Dst)
	default:
		return ""
	}
}

//  Lecture de la sortie du contrôleur

func (m *MoteurJeu) TraitementMessageControleur() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		switch {
		case line == controleur.DebutSC:
			select {
			case m.debutSCChan <- struct{}{}:
			default:
				affichage.AffichageW("web", "debutSC reçu mais personne en attente")
			}

		case strings.HasPrefix(line, controleur.SepChamps+controleur.SepCleVal):
			affichage.AffichageI("web", fmt.Sprintf("Message du contrôleur à ignorer : %s", line))
			continue

		// Ignorer nos propres messages (demandeSC, finSC...)
		case line == controleur.DemandeSC || line == controleur.FinSC:
			continue

		default:
			m.AppliquerMessageControleur(line)
		}
	}
}

// applyRemoteUpdate traite le payload applicatif renvoyé par le contrôleur.
func (m *MoteurJeu) AppliquerMessageControleur(msg string) {

	if !strings.HasPrefix(msg, controleur.Update) {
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
	m.mutex.Lock() // entrer en section critique pour appliquer la mise à jour
	act.Executer(m.etatActuel)
	m.mutex.Unlock()

	affichage.AffichageI("web", fmt.Sprintf("UPDATE appliqué depuis ctrl: %s", act))
	m.EnvoiEtatServeur() // Envoi de la mise à jour au serveur pour synchronisation avec les autres clients
}

// Demarrer lance la boucle principale du jeu
func (m *MoteurJeu) Demarrer(joueurID int) {
	maCarte := constante.Camps
	mesJoueurs := constante.Joueurs
	m.Initialiser(maCarte, mesJoueurs, joueurID)
	m.AfficherEtat()
	go m.TraitementMessageControleur()
	go m.TraiterActionServeur()
	go m.GenererSoldatsAutomatiquement() // Ticker 1
	go m.ReapparitionJoueur()            // Ticker 2

	affichage.AffichageS("app", "Moteur démarré avec succès. En attente d'événements...")

	select {} // Bloquer indéfiniment
}
