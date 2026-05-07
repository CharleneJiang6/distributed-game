package main

import (
	"flag"
	"sr05_projet/internal/web"
	"sr05_projet/pkg/affichage"
)

func main() {
	affichage.Init("application")

	port := flag.Int("port", 8080, "Port HTTP")
	numero := flag.Int("n", 1, "ID du joueur / numéro site (1-4)")
	flag.Parse()

	// Les 3 canaux qui relient Server ↔ MoteurJeu
	actionChan := make(chan web.ActionRequest, 16)
	updateChan := make(chan web.StateUpdate, 16)
	configReqChan := make(chan web.ConfigRequest, 4)

	moteur := web.NewMoteurJeu(*numero, *numero, actionChan, updateChan, configReqChan)
	serveur := web.NewServer(*numero, *port, actionChan, updateChan, configReqChan)

	go moteur.Demarrer()
	serveur.Demarrer() // bloquant (ListenAndServe)
}
