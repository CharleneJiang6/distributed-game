package Action

import (
	"encoding/json"
	ej "sr05_projet/Etat"
	md "sr05_projet/Modele"
)

type Action interface {
	EstValide(etat *ej.EtatJeu) bool
	CreerMiseAJour() md.MiseAJour //Creer un Message d'action (besoin )
}

type ActionEnvoyerSoldats struct {
	JoueurID          int     `json:"j_id"`
	CampSourceID      int     `json:"src"`
	CampDestinationID int     `json:"dst"`
	NombreSoldats     float64 `json:"qty"`
}

func (a *ActionEnvoyerSoldats) EstValide(etat *ej.EtatJeu) bool {

	// Vérifier que le joueur existe
	joueur := etat.GetJoueurById(a.JoueurID)
	if joueur == nil {
		return false
	}
	// Vérifier que les camps source et destination existent
	campSource := etat.GetCampById(a.CampSourceID)
	campDestination := etat.GetCampById(a.CampDestinationID)
	if campSource == nil || campDestination == nil {
		return false
	}

	// Vérifier que le joueur est propriétaire du camp source
	if campSource.GetProprietaireId() != a.JoueurID {
		return false
	}
	// Vérifier que le camp source et le camp destination sont voisins
	if !campSource.EstVoisin(a.CampDestinationID) {
		return false
	}
	return true

}

func (a *ActionEnvoyerSoldats) CreerMiseAJour() md.MiseAJour {
	// On sérialise l'objet complet en JSON
	donnees, _ := json.Marshal(a)
	return md.MiseAJour{
		Type:    "EnvoyerSoldats",
		Donnees: donnees,
	}
}

type ActionDeplacerJoueur struct {
	JoueurID          int     `json:"j_id"`
	CampSourceID      int     `json:"src"`
	CampDestinationID int     `json:"dst"`
}

func (a *ActionDeplacerJoueur) EstValide(etat *ej.EtatJeu) bool {

	// Vérifier que le joueur existe
	joueur := etat.GetJoueurById(a.JoueurID)
	if joueur == nil {
		return false
	}
	// Vérifier que les camps source et destination existent
	campSource := etat.GetCampById(a.CampSourceID)
	campDestination := etat.GetCampById(a.CampDestinationID)
	if campSource == nil || campDestination == nil {
		return false
	}
	// Vérifier que le joueur est propriétaire du camp source
	if campSource.GetProprietaireId() != a.JoueurID {
		return false
	}
	// Vérifier que le camp source et le camp destination sont voisins
	if !campSource.EstVoisin(a.CampDestinationID) {
		return false
	}
	return true

}

func (a *ActionDeplacerJoueur) CreerMiseAJour() md.MiseAJour {
	// Créer une mise à jour pour l'action de déplacer un joueur
	donnees, _ := json.Marshal(a) // Sérialiser l'action en JSON
	return md.MiseAJour{
		Type:    "DeplacerJoueur",
		Donnees: donnees,
	}
}
