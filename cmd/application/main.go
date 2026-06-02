package main

import (
	"flag"
	"sr05_projet/internal/jeu"
	types "sr05_projet/internal/types"
	"sr05_projet/internal/web"
	"sr05_projet/pkg/affichage"
	"strconv"
)

func main() {

	port := flag.Int("port", 8080, "Port HTTP")
	numero := flag.Int("n", 1, "ID du joueur / numéro site (1-4)")
	flag.Parse()
	affichage.Init("site=" + strconv.Itoa(int(*numero)-1))

	// Les 3 canaux qui relient Server ↔ MoteurJeu
	actionChan := make(chan types.ActionRequest, 100)
	updateChan := make(chan types.StateUpdate, 100)
	configReqChan := make(chan types.ConfigRequest, 25)

	moteur := jeu.NewMoteurJeu(*numero, *numero, actionChan, updateChan, configReqChan)
	serveur := web.NewServer(*numero, *port, actionChan, updateChan, configReqChan)

	go moteur.Demarrer()
	serveur.Demarrer() // bloquant (ListenAndServe)
}
