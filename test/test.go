package main

import (
	constante "sr05_projet/internal/constantes"
	"sr05_projet/internal/jeu/etat"
	"sr05_projet/pkg/affichage"
)

func main() {
	affichage.Init("test")

	// Initialiser les données
	maCarte := constante.Camps
	mesJoueurs := constante.Joueurs

	// Afficher l'état initial
	etat.AfficherCarteTable(maCarte, mesJoueurs)
	etat.AfficherCarteGraphique(maCarte, mesJoueurs)
}
