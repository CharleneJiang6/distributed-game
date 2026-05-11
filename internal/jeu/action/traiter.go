package action

import (
	"encoding/json"
	"errors"
	"fmt"
	etat "sr05_projet/internal/jeu/etat"
	"sr05_projet/internal/jeu/modeles"
	"strconv"
	"strings"
)

// TransformerMsgEnAction convertit un message texte en Action.
// Formats acceptés :
//   - "env,qty,site"  -> envoie qty soldats du camp courant du joueur vers site
//   - "dep,site"      -> déplacement du joueur vers site
func TransformerMsgEnAction(msg string, e *etat.EtatJeu, joueurID int) (Action, error) {
	if e == nil {
		return nil, errors.New("etat nil")
	}
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return nil, errors.New("message vide")
	}

	parts := strings.Split(msg, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	if len(parts) == 0 {
		return nil, fmt.Errorf("format invalide: %q", msg)
	}

	// récupérer le joueur pour connaître son camp courant
	joueur := e.GetJoueurById(joueurID)
	if joueur == nil {
		return nil, fmt.Errorf("joueur introuvable: %d", joueurID)
	}
	campSource := joueur.GetCampActuelId()

	switch strings.ToLower(parts[0]) {
	case "env":
		if len(parts) != 3 {
			return nil, fmt.Errorf("format attendu: env,qty,site")
		}
		qty, err := strconv.Atoi(parts[1])
		if err != nil || qty <= 0 {
			return nil, fmt.Errorf("quantite invalide: %q", parts[1])
		}
		dst, err := strconv.Atoi(parts[2])
		if err != nil || dst <= 0 {
			return nil, fmt.Errorf("site invalide: %q", parts[2])
		}
		return &ActionEnvoyerSoldats{
			JoueurID:          joueurID,
			CampSourceID:      campSource,
			CampDestinationID: dst,
			NombreSoldats:     float64(qty),
		}, nil

	case "dep":
		if len(parts) != 2 {
			return nil, fmt.Errorf("format attendu: dep,site")
		}
		dst, err := strconv.Atoi(parts[1])
		if err != nil || dst <= 0 {
			return nil, fmt.Errorf("site invalide: %q", parts[1])
		}
		return &ActionDeplacerJoueur{
			JoueurID:          joueurID,
			CampSourceID:      campSource,
			CampDestinationID: dst,
		}, nil

	default:
		return nil, fmt.Errorf("commande inconnue: %q", parts[0])
	}
}

// DecoderActionReseau prend les msg du réseau et recrée l'action
func DecoderActionReseau(paquetReseau []byte) (Action, error) {
	var maj modeles.MiseAJour

	err := json.Unmarshal(paquetReseau, &maj)
	if err != nil {
		return nil, fmt.Errorf("erreur lecture enveloppe: %v", err)
	}

	//Traitement selon le type d'action contenu dans les donnees de la mise à jour
	switch maj.Type {
	case "EnvoyerSoldats":
		var action ActionEnvoyerSoldats
		err := json.Unmarshal(maj.Donnees, &action) // On décode le JSON interne
		if err != nil {
			return nil, err
		}
		return &action, nil

	case "DeplacerJoueur":
		var action ActionDeplacerJoueur
		err := json.Unmarshal(maj.Donnees, &action)
		if err != nil {
			return nil, err
		}
		return &action, nil

	case "GenererSoldats":
		var action ActionGenererSoldats
		err := json.Unmarshal(maj.Donnees, &action)
		if err != nil {
			return nil, err
		}
		return &action, nil
	case "VerifierRespawn":
		var action ActionVerifierRespawn
		err := json.Unmarshal(maj.Donnees, &action)
		if err != nil {
			return nil, err
		}
		return &action, nil
	default:
		return nil, fmt.Errorf("type d'action inconnu du réseau: %s", maj.Type)
	}
}

// TraiterAction vérifie la validité de l'action, puis génère la mise à jour correspondante et la sérialize pour le controleur
func TraiterAction(action Action, e *etat.EtatJeu) ([]byte, error) {
	if action == nil {
		return nil, errors.New("action nil")
	}
	if e == nil {
		return nil, errors.New("etat nil")
	}
	if !action.EstValide(e) {
		return nil, errors.New("action invalide (règles du jeu non respectées)")
	}

	maj := action.CreerMiseAJour()

	messageAction, err := json.Marshal(maj)
	if err != nil {
		return nil, fmt.Errorf("erreur lors de la sérialisation réseau : %v", err)
	}

	return messageAction, nil
}
