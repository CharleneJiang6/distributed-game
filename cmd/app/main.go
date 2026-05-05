package app

import (
	"flag"
	"fmt"
	"sr05_projet/internal/web"
)

func main() {
	port := flag.Int("port", 8080, "Port HTTP du serveur")
	joueur := flag.Int("joueur", 1, "ID du joueur (1-4)")
	site := flag.Int("site", 1, "ID du site (1-4)")
	flag.Parse()

	// Créer les canaux de communication
	actionChan := make(chan web.ActionRequest, 50)   // client → moteur
	updateChan := make(chan web.StateUpdate, 50)     // moteur → client
	configReqChan := make(chan web.ConfigRequest, 5) // server ← moteur (config)

	// Créer le moteur (logique du jeu + contrôleur)
	moteur := web.NewMoteurJeu(*joueur, *site, actionChan, updateChan, configReqChan)

	// Créer le serveur (HTTP/WebSocket)
	server := web.NewServer(*joueur, *port, actionChan, updateChan, configReqChan)

	// Lancer le moteur
	fmt.Println("▶ Démarrage du moteur...")
	go moteur.Demarrer()

	// Lancer le serveur (bloquant)
	fmt.Println("▶ Démarrage du serveur...")
	server.Demarrer()
}
