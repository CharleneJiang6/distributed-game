package main

import (
	"flag"
	constante "sr05_projet/internal/constantes"
	"sr05_projet/internal/jeu"
	"sr05_projet/pkg/affichage"
	"sr05_projet/internal/web"
)

func main() {
	affichage.Init("application")

	//lecture des arguments
	port :=	 flag.Int("port", 0, "Port du site (1-4)")
	numero := flag.Int("n", 0, "ID du joueur| numéro site (1-4)")
	flag.Parse()

	// Initialiser le moteur de jeu
	moteur := &jeu.MoteurJeu{}
	maCarte := constante.Camps
	mesJoueurs := constante.Joueurs

	moteur.Initialiser(maCarte, mesJoueurs, *numero) 
	serveur:= web.NewServer(*numero,*port,moteur.OutServChan, moteur.InServChan)
	go serveur.Demarrer()
	moteur.Demarrer()
}
