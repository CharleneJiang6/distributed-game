package jeu

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"sr05_projet/internal/constantes"
	"sr05_projet/internal/jeu/action"
	"sr05_projet/internal/jeu/etat"
	"sr05_projet/internal/jeu/modeles"
	types "sr05_projet/internal/types"
	"sr05_projet/pkg/affichage"
	"sr05_projet/pkg/controleur"
)

// Message types are defined centrally in internal/types and reused here.

// ─── MoteurJeu (Game logic + Controller) ───────────────────────────────────────

type MoteurJeu struct {
	joueurID int
	siteID   int // 1..4

	// Canaux de communication avec Server
	actionChan    chan types.ActionRequest
	updateChan    chan types.StateUpdate
	configReqChan chan types.ConfigRequest

	// État du jeu
	etat interface{} // *etat.EtatJeu (type réel du package internal/jeu/etat)

	debutSCChan chan struct{}
}

func NewMoteurJeu(joueurID, siteID int, actionChan chan types.ActionRequest, updateChan chan types.StateUpdate, configReqChan chan types.ConfigRequest) *MoteurJeu {
	//affichage.Init("moteur")

	// Créer l'état du jeu
	campsCopie := make(map[int]*modeles.Camp)
	for id, c := range constantes.Camps {
		copie := modeles.NewCamp(c.GetId(), c.GetNom(), c.GetNbSoldats(), c.GetVoisins(), c.GetProprietaireId())
		campsCopie[id] = copie
	}
	joueursCopie := make(map[int]*modeles.Joueur)
	for id, j := range constantes.Joueurs {
		copie := modeles.NewJoueur(j.GetId(), j.GetEquipeId(), j.GetCampActuelId(), j.GetBaseApparitionId(), j.GetEstVivant(), j.GetPseudonyme())
		joueursCopie[id] = copie
	}
	etatJeu := etat.NewEtatJeu(campsCopie, joueursCopie)

	m := &MoteurJeu{
		joueurID:      joueurID,
		siteID:        siteID,
		actionChan:    actionChan,
		updateChan:    updateChan,
		configReqChan: configReqChan,
		etat:          etatJeu,
		debutSCChan:   make(chan struct{}),
	}

	return m
}

// ─── Démarrage ────────────────────────────────────────────────────────────────

func (m *MoteurJeu) Demarrer() {
	//affichage.AffichageI("moteur", fmt.Sprintf("Démarrage du moteur"))

	// Goroutine qui lit la sortie du contrôleur
	go m.traiterSortieController()

	// Goroutine qui traite les actions du client (avec SC)
	go m.traiterActions()

	// Goroutine qui traite les requêtes de config du serveur
	go m.traiterRequetesConfig()

	time.Sleep(1 * time.Second) // attendre que le contrôleur soit prêt

	// Goroutine de génération automatique de soldats
	go m.genererSoldatsAuto()

	// Goroutine de respawn automatique
	go m.respawnAuto()

	// Goroutine de fin de partie automatique
	go m.finirPartieAuto()

	affichage.AffichageS("moteur", "Moteur démarré et en attente d'actions")
}

// ─── Traitement des actions du client ──────────────────────────────────────────

func (m *MoteurJeu) traiterActions() {
	for req := range m.actionChan {
		affichage.AffichageI("moteur", fmt.Sprintf("Action reçue du client: %s", req.Type))

		// Demander la section critique
		m.ecrireControleur(controleur.DemandeSC)
		affichage.AffichageI("moteur", "Attente debutSC...")

		// Attendre l'autorisation
		<-m.debutSCChan
		affichage.AffichageS("moteur", "debutSC reçu")

		if req.Type == "LoadSnapshot" {
			if len(req.Snapshot) == 0 {
				affichage.AffichageW("moteur", "LoadSnapshot sans données")
				m.ecrireControleur(controleur.FinSC)
				continue
			}

			m.ecrireControleur(controleur.LoadSnapshot + string(req.Snapshot))
			m.ecrireControleur(controleur.FinSC)
			affichage.AffichageI("moteur", "demande de chargement snapshot envoyée au contrôleur")
			continue
		}

		if req.Type == "Snapshot" {
			m.ecrireControleur(controleur.Snapshot)
			m.ecrireControleur(controleur.FinSC)
			affichage.AffichageI("moteur", "finSC envoyé pour snapshot")
			continue
		}

		// Exécuter l'action localement
		m.executerActionLocale(req)

		// Libérer la SC
		m.ecrireControleur(controleur.FinSC)
		affichage.AffichageI("moteur", "finSC envoyé")
	}
}

func (m *MoteurJeu) executerActionLocale(req types.ActionRequest) {
	etatJeu := m.etat.(*etat.EtatJeu)

	var act action.Action
	var err error

	switch req.Type {
	case "EnvoyerSoldats":
		// Format pour TransformerMsgEnAction: "env,qty,site"
		msg := fmt.Sprintf("env,%d,%d", int(req.Qty), req.Dst)
		act, err = action.TransformerMsgEnAction(msg, etatJeu, req.J_id)

	case "DeplacerJoueur":
		// Format pour TransformerMsgEnAction: "dep,site"
		msg := fmt.Sprintf("dep,%d", req.Dst)
		act, err = action.TransformerMsgEnAction(msg, etatJeu, req.J_id)

	case "GenererSoldats":
		act = &action.ActionGenererSoldats{
			JoueurID: req.J_id,
			CampID:   req.Camp,
			Quantite: int(req.Qty),
		}
	case "Snapshot":
		act = &action.ActionSnapshot{}

	case "VerifierRespawn":
		act = &action.ActionVerifierRespawn{
			JoueurID: req.J_id,
		}
	default:
		affichage.AffichageW("moteur", fmt.Sprintf("Type d'action inconnu: %s", req.Type))
		return
	}

	if err != nil {
		affichage.AffichageW("moteur", fmt.Sprintf("Création action échouée: %v", err))
		return
	}

	// Sérialiser pour le réseau
	donneesJSON, err := action.TraiterAction(act, etatJeu)
	if err != nil {
		affichage.AffichageE("moteur", fmt.Sprintf("Sérialisation échouée: %v", err))
		return
	}

	act.Executer(etatJeu)
	affichage.AffichageS("moteur", fmt.Sprintf("Action exécutée: %s", req.Type))

	// Envoyer au contrôleur
	m.ecrireControleur(controleur.Update + string(donneesJSON))

	// Envoyer l'état mis à jour au client
	m.pousserEtat()
}

// ─── Génération automatique ────────────────────────────────────────────────────

func (m *MoteurJeu) genererSoldatsAuto() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		etatJeu := m.etat.(*etat.EtatJeu)

		joueur := etatJeu.GetJoueurById(m.joueurID)
		if joueur == nil {
			continue
		}

		// Compter les camps possédés par l'équipe
		equipeID := joueur.GetEquipeId()
		campsPossedes := 0
		for _, camp := range etatJeu.GetCamps() {
			proprioID := camp.GetProprietaireId()
			if proprioID != -1 {
				proprio := etatJeu.GetJoueurById(proprioID)
				if proprio != nil && proprio.GetEquipeId() == equipeID {
					campsPossedes++
				}
			}
		}

		if campsPossedes > 0 {
			campApparition := joueur.GetBaseApparitionId()
			req := types.ActionRequest{
				Type: "GenererSoldats",
				J_id: m.joueurID,
				Camp: campApparition,
				Qty:  float64(campsPossedes),
			}
			select {
			case m.actionChan <- req:
				affichage.AffichageI("moteur", fmt.Sprintf("Génération auto: +%d soldats", campsPossedes))
			default:
				affichage.AffichageW("moteur", "Canal actionChan plein")
			}
		}
	}
}

func (m *MoteurJeu) respawnAuto() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		etatJeu := m.etat.(*etat.EtatJeu)

		joueur := etatJeu.GetJoueurById(m.joueurID)
		if joueur == nil || joueur.GetEstVivant() || joueur.GetEstElimine() {
			continue
		}

		if time.Now().Unix() > joueur.GetTimerRespawn() {
			// Déclencher respawn via action
			req := types.ActionRequest{
				Type: "VerifierRespawn",
				J_id: m.joueurID,
			}
			select {
			case m.actionChan <- req:
				affichage.AffichageI("moteur", "Vérification respawn déclenchée")
			default:
				affichage.AffichageW("moteur", "Canal actionChan plein, respawn vérification ignorée")
			}

			// affichage.AffichageI("moteur", "Respawn du joueur")
		}
	}
}

func (m *MoteurJeu) finirPartieAuto() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	etatJeu := m.etat.(*etat.EtatJeu)
	for range ticker.C {
		for _, j := range etatJeu.GetJoueurs() {
			for _, j2 := range etatJeu.GetJoueurs() {
				if j.GetId() != j2.GetId() && j.GetEquipeId() == j2.GetEquipeId() {
					if j.GetEstElimine() && j2.GetEstElimine() {
						affichage.AffichageS("moteur", fmt.Sprintf("Fin de partie détectée: L'équipe %d a été vaincue", j.GetEquipeId()))
						return
					}
				}
			}
		}
	}
}

// ─── Lecture de la sortie du contrôleur ────────────────────────────────────────
func (m *MoteurJeu) traiterSortieController() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024), 1024*1024*10)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		//affichage.AffichageI("moteur", fmt.Sprintf("Ligne du contrôleur: %s", line))

		switch {
		case line == controleur.DebutSC:
			select {
			case m.debutSCChan <- struct{}{}:
			default:
				affichage.AffichageW("moteur", "debutSC reçu mais personne en attente")
			}

		case line == controleur.SnapshotStateRequest:
			m.envoyerEtatSnapshotControleur()

		case strings.HasPrefix(line, controleur.LoadSnapshotState):
			etatJSON := strings.TrimPrefix(line, controleur.LoadSnapshotState)
			m.appliquerSnapshotJSON([]byte(etatJSON))

		default:
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "{") {
				m.appliquerMessageControle(trimmed)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		affichage.AffichageE("moteur", fmt.Sprintf("erreur lecture contrôleur: %v", err))
	}
}

func (m *MoteurJeu) appliquerSnapshotJSON(donnees []byte) {
	var config types.ConfigResponse
	if err := json.Unmarshal(donnees, &config); err != nil {
		affichage.AffichageE("moteur", fmt.Sprintf("snapshot JSON invalide: %v", err))
		return
	}

	camps := make(map[int]*modeles.Camp)
	for id, campJSON := range config.Camps {
		nom, _ := campJSON["nom"].(string)

		nbSoldats := intDepuisInterface(campJSON["nbSoldats"])
		proprietaire := intDepuisInterface(campJSON["proprietaire"])

		voisins := []int{}
		if voisinsBruts, ok := campJSON["voisins"].([]interface{}); ok {
			for _, voisin := range voisinsBruts {
				voisins = append(voisins, intDepuisInterface(voisin))
			}
		}

		camps[id] = modeles.NewCamp(id, nom, nbSoldats, voisins, proprietaire)
	}

	joueurs := make(map[int]*modeles.Joueur)
	for id, joueurJSON := range config.Joueurs {
		equipe := intDepuisInterface(joueurJSON["equipe"])
		campActuel := intDepuisInterface(joueurJSON["campActuel"])
		vivant, _ := joueurJSON["vivant"].(bool)
		pseudonyme, _ := joueurJSON["pseudonyme"].(string)

		joueur := modeles.NewJoueur(id, equipe, campActuel, campActuel, vivant, pseudonyme)

		if elimine, ok := joueurJSON["elimine"].(bool); ok {
			joueur.SetEstElimine(elimine)
		}

		joueurs[id] = joueur
	}

	m.etat = etat.NewEtatJeu(camps, joueurs)
	m.pousserEtat()

	affichage.AffichageS("moteur", "snapshot chargé et état local remplacé")
}

func intDepuisInterface(v interface{}) int {
	switch valeur := v.(type) {
	case int:
		return valeur
	case int64:
		return int(valeur)
	case float64:
		return int(valeur)
	case float32:
		return int(valeur)
	default:
		return 0
	}
}

func (m *MoteurJeu) envoyerEtatSnapshotControleur() {
	config := m.construireConfig()

	donnees, err := json.Marshal(config)
	if err != nil {
		affichage.AffichageE("moteur", fmt.Sprintf("erreur sérialisation snapshot local: %v", err))
		return
	}

	m.ecrireControleur(controleur.SnapshotState + string(donnees))
	affichage.AffichageI("moteur", "état snapshot envoyé au contrôleur")
}

func (m *MoteurJeu) appliquerMessageControle(msg string) {
	etatJeu := m.etat.(*etat.EtatJeu)

	//affichage.AffichageI("moteur", fmt.Sprintf("Payload distante reçu: %s", msg))

	act, err := action.DecoderActionReseau([]byte(msg))
	if err != nil {
		affichage.AffichageE("moteur", fmt.Sprintf("Décodage action distante échouée: %v", err))
		return
	}

	if act.EstValide(etatJeu) {
		act.Executer(etatJeu)
		affichage.AffichageS("moteur", "Action distante appliquée")
		m.pousserEtat()
	} else {
		affichage.AffichageE("moteur", "Action distante invalide")
	}
}

// ─── Envoi d'état aux clients ──────────────────────────────────────────────────

func (m *MoteurJeu) pousserEtat() {
	etatJeu := m.etat.(*etat.EtatJeu)

	campsJSON := make(map[int]map[string]interface{})
	for id, c := range etatJeu.GetCamps() {
		campsJSON[id] = map[string]interface{}{
			"id":           c.GetId(),
			"nom":          c.GetNom(),
			"nbSoldats":    c.GetNbSoldats(),
			"proprietaire": c.GetProprietaireId(),
			"voisins":      c.GetVoisins(),
		}
	}

	joueursJSON := make(map[int]map[string]interface{})
	for id, j := range etatJeu.GetJoueurs() {
		joueursJSON[id] = map[string]interface{}{
			"id":         j.GetId(),
			"pseudonyme": j.GetPseudonyme(),
			"equipe":     j.GetEquipeId(),
			"campActuel": j.GetCampActuelId(),
			"vivant":     j.GetEstVivant(),
			"elimine":    j.GetEstElimine(),
		}
	}

	update := types.StateUpdate{
		Camps:     campsJSON,
		Joueurs:   joueursJSON,
		Timestamp: int(time.Now().UnixMilli()),
	}

	select {
	case m.updateChan <- update:
		affichage.AffichageI("moteur", "État poussé aux clients")
	default:
		affichage.AffichageW("moteur", "Canal updateChan plein")
	}
}

// ─── Utilitaires ───────────────────────────────────────────────────────────────

func (m *MoteurJeu) ecrireControleur(msg string) {
	fmt.Fprintln(os.Stdout, msg)
}

func (m *MoteurJeu) construireConfig() types.ConfigResponse {
	etatJeu := m.etat.(*etat.EtatJeu)

	campsJSON := make(map[int]map[string]interface{})
	for id, c := range etatJeu.GetCamps() {
		campsJSON[id] = map[string]interface{}{
			"id":           c.GetId(),
			"nom":          c.GetNom(),
			"nbSoldats":    c.GetNbSoldats(),
			"proprietaire": c.GetProprietaireId(),
			"voisins":      c.GetVoisins(),
		}
	}

	joueursJSON := make(map[int]map[string]interface{})
	for id, j := range etatJeu.GetJoueurs() {
		joueursJSON[id] = map[string]interface{}{
			"id":         j.GetId(),
			"pseudonyme": j.GetPseudonyme(),
			"equipe":     j.GetEquipeId(),
			"campActuel": j.GetCampActuelId(),
			"vivant":     j.GetEstVivant(),
			"elimine":    j.GetEstElimine(),
		}
	}

	return types.ConfigResponse{
		Camps:         campsJSON,
		Joueurs:       joueursJSON,
		JoueurLocalId: m.joueurID,
		SiteID:        m.siteID,
		Timestamp:     int(time.Now().UnixMilli()),
	}
}

// ─── Traitement des requêtes de config ────────────────────────────────────────

func (m *MoteurJeu) traiterRequetesConfig() {
	for req := range m.configReqChan {
		config := m.construireConfig()
		select {
		case req.ResponseChan <- config:
			affichage.AffichageI("moteur", "Config envoyée au serveur")
		default:
			affichage.AffichageW("moteur", "Impossible d'envoyer la config, client désconnecté")
		}
	}
}
