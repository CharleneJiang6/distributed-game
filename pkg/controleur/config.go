package controleur

const (
	// NombreSites représente le nombre total de sites dans le réseau
	NombreSites = 4

	// Types de messages réseau
	TypeREQ    = "REQ"    // Requête d'entrée en section critique
	TypeREL    = "REL"    // Libération de la section critique
	TypeACK    = "ACK"    // Accusé de réception
	TypeUPDATE = "UPDATE" // Mise à jour de l'état répliqué
	TypeMARKER = "MARKER" // Marqueur pour snapshot distribué

	// Messages échangés entre application et contrôleur
	DemandeSC = "demandeSC" // L'application demande la section critique
	FinSC     = "finSC"     // L'application libère la section critique
	Snapshot  = "snapshot"  // L'application demande un snapshot
	Update    = "update:"   // Préfixe pour les mises à jour (suivi du JSON)
	DebutSC   = "debutSC"   // Le contrôleur autorise l'entrée en SC

	// Séparateurs pour le format de messages réseau
	SepChamps = ";" // Séparateur entre champs
	SepCleVal = "=" // Séparateur clé-valeur
)
