package main

import (
	"os"
	"sr05_projet/pkg/affichage"
	"sr05_projet/pkg/controleur"
	"strconv"
)

func main() {
	// Récupérer l'ID du site depuis la variable d'environnement
	siteID := controleur.SiteIDParDefaut
	if envID := os.Getenv("SR05_SITE_ID"); envID != "" {
		if parsed, err := strconv.Atoi(envID); err == nil && parsed >= 1 && parsed <= controleur.NombreSites {
			siteID = parsed
		}
	}

	// Initialiser l'affichage
	affichage.Init("controleur")

	// Créer la configuration et le contrôleur
	config := controleur.NewConfig(siteID)
	ctrl := controleur.NewControleur(config)

	// Démarrer la boucle principale
	ctrl.Demarrer()
}
