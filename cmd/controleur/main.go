package main

import (
	"flag"
	"sr05_projet/pkg/controleur"
)

func main() {
	site := flag.Int("site", 1, "ID du site (1 à nbsites)")
	nbSites := flag.Int("nbsites", 4, "Nombre total de sites")
	flag.Parse()

	orch := controleur.NouvelOrchestateur(*site-1, *nbSites)
	// Demarrer() lit os.Stdin et écrit sur os.Stdout — parfait pour les pipes
	orch.Demarrer()
}
