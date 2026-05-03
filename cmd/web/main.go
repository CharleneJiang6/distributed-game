package main

import (
	"fmt"
	constante "sr05_projet/internal/constantes"
	"sr05_projet/internal/jeu"
	"sr05_projet/pkg/affichage"
)

func main() {
	affichage.Init("web")

	// Initialiser le moteur de jeu
	moteur := &jeu.MoteurJeu{}
	maCarte := constante.Camps
	mesJoueurs := constante.Joueurs

	moteur.Initialiser(maCarte, mesJoueurs, 1)

	// Afficher l'état initial
	fmt.Println("Serveur web démarré (à développer)")
	moteur.AfficherEtat()
}
