package jeu

import (
	constante "sr05_projet/internal/constantes"
	"sr05_projet/internal/jeu/action"
	"sr05_projet/internal/jeu/etat"
	"sr05_projet/internal/jeu/modeles"
)

// MoteurJeu orchestre la logique du jeu : états, actions, modèles
type MoteurJeu struct {
	etatActuel *etat.EtatJeu
	joueurID   int
	equipeID   int
}

// Initialiser crée une nouvelle instance du moteur avec l'état initial
func (m *MoteurJeu) Initialiser(camps map[int]*modeles.Camp, joueurs map[int]*modeles.Joueur, joueurID int) {
	m.etatActuel = etat.NewEtatJeu(camps, joueurs)
	m.joueurID = joueurID
	// Récupérer l'équipe du joueur courant
	if j := m.etatActuel.GetJoueurById(joueurID); j != nil {
		m.equipeID = j.GetEquipeId()
	}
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

// UpdateEtat met à jour l'état du jeu depuis une mise à jour reçue du réseau
func (m *MoteurJeu) UpdateEtat(maj *modeles.MiseAJour) {
	// TODO: Parsing et exécution de la mise à jour
}

// Demarrer lance la boucle principale du jeu
func (m *MoteurJeu) Demarrer() {
	// Initialisation des camps et joueurs
	maCarte := constante.Camps
	mesJoueurs := constante.Joueurs

	m.Initialiser(maCarte, mesJoueurs, 1) // À adapter selon le joueur
	m.AfficherEtat()

	// TODO: Boucle principale (à développer : écouter entrées utilisateur, messages du contrôleur, etc.)
}
