package controleur

// Configuration et constantes du contrôleur

const (
	// Nombre total de sites du jeu
	NombreSites = 4

	// Site ID par défaut
	SiteIDParDefaut = 1

	// Types de messages de contrôle
	TypeRequete    = "requete"
	TypeLiberation = "liberation"
	TypeAccuse     = "accuse"
	TypeMarker     = "marker"

	// Séparateur de messages
	SeparateurChamps = "/"
	SeparateurKeyVal = "="
)

type Config struct {
	SiteID      int
	NombreSites int
	EnAffichage bool // Activer l'affichage de débogage
}

func NewConfig(siteID int) *Config {
	if siteID < 1 || siteID > NombreSites {
		siteID = SiteIDParDefaut
	}
	return &Config{
		SiteID:      siteID,
		NombreSites: NombreSites,
		EnAffichage: true,
	}
}
