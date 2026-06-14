package jeu

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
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

type MoteurJeu struct {
	joueurID int
	siteID   int // 1..4

	// Canaux de communication avec Server
	actionChan    chan types.ActionRequest
	updateChan    chan types.StateUpdate
	configReqChan chan types.ConfigRequest

	// État du jeu
	etat interface{} // plus générique que *etat.EtatJeu

	debutSCChan  chan struct{}
	attenteAjout bool // indique si le joueur local est en attente d'ajout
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

func (m *MoteurJeu) Demarrer() {
	// Lance les boucles de traitement du moteur.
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

// Traitement des actions du client

func (m *MoteurJeu) traiterActions() {
	for req := range m.actionChan {
		affichage.AffichageI("moteur", fmt.Sprintf("Action reçue du client: %s", req.Type))

		if req.Type == "demandeSuppression" {
			m.ecrireControleur("demandeSuppression")
			affichage.AffichageI("moteur", "demande de départ envoyée au contrôleur")
			continue
		}

		if req.Type == "demandeAjout" {
			m.ecrireControleur("demandeAjout")
			affichage.AffichageI("moteur", "demande d'ajout envoyée au contrôleur")
			continue
		}

		// Demander la section critique
		m.ecrireControleur(controleur.DemandeSC)
		affichage.AffichageI("moteur", "Attente debutSC...")

		// Attend le signal du contrôleur avant de toucher à l'état partagé.
		// Le channel sert ici de verrou logique entre le moteur et le contrôleur.
		<-m.debutSCChan
		affichage.AffichageS("moteur", "debutSC reçu")

		if req.Type == "LoadSnapshot" {
			if len(req.Snapshot) == 0 {
				affichage.AffichageW("moteur", "LoadSnapshot sans données")
				m.ecrireControleur(controleur.FinSC)
				continue
			}

			// Le snapshot brut est transmis tel quel au contrôleur.
			m.ecrireControleur(controleur.LoadSnapshot + string(req.Snapshot))
			m.ecrireControleur(controleur.FinSC)
			affichage.AffichageI("moteur", "demande de chargement snapshot envoyée au contrôleur")
			continue
		}

		if req.Type == "Snapshot" {
			// Demande un instantané de l'état courant au contrôleur.
			m.ecrireControleur(controleur.Snapshot)
			m.ecrireControleur(controleur.FinSC)
			affichage.AffichageI("moteur", "finSC envoyé pour snapshot")
			continue
		}
		if req.Type == "Suppression" {
			m.ecrireControleur(req.Type)
			affichage.AffichageI("moteur", "demande de suppression envoyée au contrôleur")
			continue
		}
		if req.Type == "Ajout" {
			m.ecrireControleur(controleur.Snapshot)
			m.ecrireControleur(req.Type)
			affichage.AffichageI("moteur", "demande d'ajout envoyée au contrôleur")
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

	// Sérialise l'action pour la diffusion réseau.
	donneesJSON, err := action.TraiterAction(act, etatJeu)
	if err != nil {
		affichage.AffichageE("moteur", fmt.Sprintf("Sérialisation échouée: %v", err))
		return
	}

	act.Executer(etatJeu)
	affichage.AffichageS("moteur", fmt.Sprintf("Action exécutée: %s", req.Type))

	// Simule une latence pour l'exclusion mutuelle
	// time.Sleep(time.Second)

	// Transmet le résultat au contrôleur.
	m.ecrireControleur(controleur.Update + string(donneesJSON))

	// Envoyer l'état mis à jour au client
	m.pousserEtat()
}

// Génération automatique

func (m *MoteurJeu) genererSoldatsAuto() {
	//ticker := time.NewTicker(5 * time.Second) //intervalle de génération de soldats
	//defer ticker.Stop()
	//
	//for range ticker.C {
	//	etatJeu := m.etat.(*etat.EtatJeu)
	//
	//	joueur := etatJeu.GetJoueurById(m.joueurID)
	//	if joueur == nil {
	//		continue
	//	}
	//
	//	// Compter les camps possédés par l'équipe
	//	equipeID := joueur.GetEquipeId()
	//	campsPossedes := 0
	//	for _, camp := range etatJeu.GetCamps() {
	//		proprioID := camp.GetProprietaireId()
	//		if proprioID != -1 {
	//			proprio := etatJeu.GetJoueurById(proprioID)
	//			if proprio != nil && proprio.GetEquipeId() == equipeID {
	//				campsPossedes++
	//			}
	//		}
	//	}
	//
	//	if campsPossedes > 0 {
	//		campApparition := joueur.GetBaseApparitionId()
	//		req := types.ActionRequest{
	//			Type: "GenererSoldats",
	//			J_id: m.joueurID,
	//			Camp: campApparition,
	//			Qty:  float64(campsPossedes),
	//		}
	//		// Le send non bloquant évite de ralentir la boucle si le moteur est occupé.
	//		select {
	//		case m.actionChan <- req:
	//			affichage.AffichageI("moteur", fmt.Sprintf("Génération auto: +%d soldats", campsPossedes))
	//		default:
	//			affichage.AffichageW("moteur", "Canal actionChan plein")
	//		}
	//	}
	//}
}

// Respawn automatique
func (m *MoteurJeu) respawnAuto() {
	ticker := time.NewTicker(1 * time.Second) //intervalle de vérification du respawn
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
			// Même logique ici : si la file est pleine, on ne bloque pas la boucle.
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

// Fin de partie automatique
func (m *MoteurJeu) finirPartieAuto() {
	ticker := time.NewTicker(5 * time.Second) //intervalle de vérification de fin de partie
	defer ticker.Stop()
	etatJeu := m.etat.(*etat.EtatJeu)
	for range ticker.C {
		// Vérifie régulièrement si une équipe entière a été éliminée.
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

// Lecture de la sortie du contrôleur
func (m *MoteurJeu) traiterSortieController() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024), 1024*1024*10)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		// Le contrôleur envoie plusieurs types de lignes ; on les route ici.
		switch {
		case line == controleur.DebutSC:
			select {
			case m.debutSCChan <- struct{}{}:
			default:
				affichage.AffichageW("moteur", "debutSC reçu mais personne en attente")
			}
		case line == "AccepteSuppression":
			m.actionChan <- types.ActionRequest{
				Type: "Suppression",
				J_id: m.joueurID,
			}
		case line == "AccepteAjout":
			m.actionChan <- types.ActionRequest{
				Type: "Ajout",
				J_id: m.joueurID,
			}
		case strings.HasPrefix(line, "AJOUT_"):
			etatJeu := m.etat.(*etat.EtatJeu)
			if line[6:] == strconv.Itoa(m.joueurID-1) {
				affichage.AffichageI("moteur", fmt.Sprintf("Le joueur local est en attente d'ajout (ID: %d) pour le site %v", m.joueurID, m.siteID))
				m.attenteAjout = true
			} else {
				etatJeu.NouveauJoueur(line[6:])
				affichage.AffichageI("moteur", fmt.Sprintf("Nouveau joueur ajouté pour le site %v", m.siteID))
				m.pousserEtat()
			}

		case strings.HasPrefix(line, "SUPPR_"):
			etatJeu := m.etat.(*etat.EtatJeu)
			etatJeu.SupprimerJoueur(line[6:])
			m.pousserEtat()

		case line == controleur.SnapshotStateRequest:
			// Le contrôleur demande l'état courant pour le snapshot local.
			m.envoyerEtatSnapshotControleur()

		case strings.HasPrefix(line, controleur.LoadSnapshotState):
			// Le contrôleur transmet un état complet à recharger.
			etatJSON := strings.TrimPrefix(line, controleur.LoadSnapshotState)
			m.appliquerSnapshotJSON([]byte(etatJSON))

		default:
			// Les messages JSON bruts correspondent aux actions distantes.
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
	fmt.Fprintf(os.Stderr, string(donnees))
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

	if m.attenteAjout {
		etatJeu := m.etat.(*etat.EtatJeu)
		etatJeu.NouveauJoueur(strconv.Itoa(m.joueurID - 1))
		affichage.AffichageI("moteur", fmt.Sprintf("Le joueur local est ajouté après le snapshot (ID: %d) pour le site %v", m.joueurID, m.siteID))
		m.attenteAjout = false
		m.pousserEtat()
	}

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

//Envoi d'état aux clients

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

	// Évite de bloquer si le client n'est plus en mesure de recevoir.
	select {
	case m.updateChan <- update:
		affichage.AffichageI("moteur", "État poussé aux clients")
	default:
		affichage.AffichageW("moteur", "Canal updateChan plein")
	}
}

// Utilitaires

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

// Traitement des requêtes de config
func (m *MoteurJeu) traiterRequetesConfig() {
	for req := range m.configReqChan {
		config := m.construireConfig()
		// Répond via le channel fourni par le serveur, sans bloquer si le client est parti.
		select {
		case req.ResponseChan <- config:
			affichage.AffichageI("moteur", "Config envoyée au serveur")
		default:
			affichage.AffichageW("moteur", "Impossible d'envoyer la config, client désconnecté")
		}
	}
}
