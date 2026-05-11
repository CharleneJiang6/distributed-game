package main

import (
	"flag"
	"sr05_projet/pkg/affichage"
	"sr05_projet/pkg/controleur"
	"strconv"
)

func main() {
	site := flag.Int("site", 1, "ID du site (1 à nbsites)")
	nbSites := flag.Int("nbsites", 4, "Nombre total de sites")
	flag.Parse()
	affichage.Init("site=" + strconv.Itoa(int(*site)-1))
	orch := controleur.NouvelOrchestateur(*site-1, *nbSites)
	orch.Demarrer()
}
