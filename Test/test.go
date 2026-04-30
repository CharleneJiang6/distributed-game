package main

import (
	constante "sr05_projet/Constante"
	etat "sr05_projet/Etat"
)

func main() {
	// Initialiser les données
	maCarte := constante.Camps
	mesJoueurs := constante.Joueurs

	// Afficher l'état initial
	etat.AfficherCarteTable(maCarte, mesJoueurs)
	etat.AfficherCarteGraphique(maCarte, mesJoueurs)
}
