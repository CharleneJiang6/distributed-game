package main

import (
	"flag"
	"sr05_projet/pkg/affichage"
	"sr05_projet/pkg/controleur"
)

func main() {
	// Définition des flags de ligne de commande
	var siteID int
	var nomCtrl string

	flag.IntVar(&siteID, "site", 0, "ID du site (1-4)")
	flag.StringVar(&nomCtrl, "nom", "C0", "Nom du contrôleur pour les logs")
	flag.Parse()

	// Initialiser le système d'affichage avec le nom du contrôleur
	affichage.Init(nomCtrl)

	// Créer la configuration
	config := controleur.NewConfig(siteID)

	// Créer et démarrer l'orchestrateur
	orchestrateur := controleur.NouvelOrchestateur(config.SiteID, config.NombreSites)
	orchestrateur.Demarrer()
}
