package controleur

const (
	// NombreSites représente le nombre total de sites dans le réseau
	NombreSites = 4

	// Types de messages réseau
	TypeREQ              = "REQ"              // Requête d'entrée en section critique
	TypeREL              = "REL"              // Libération de la section critique
	TypeACK              = "ACK"              // Accusé de réception
	TypeUPDATE           = "UPDATE"           // Mise à jour de l'état répliqué
	TypeSNAPSHOT_START   = "SNAPSHOT_START"   // Démarrage explicite du snapshot sur l'anneau
	TypeSNAPSHOT_ETAT    = "SNAPSHOT_ETAT"    // État local envoyé pendant le snapshot
	TypeSNAPSHOT_DONE    = "SNAPSHOT_DONE"    // Fin globale du snapshot, reset des couleurs
	TypeSNAPSHOT_PREPOST = "SNAPSHOT_PREPOST" // Message prépost envoyé à l'initiateur
	TypeLOAD_SNAPSHOT    = "LOAD_SNAPSHOT"    // Chargement global d'un snapshot JSON

	// Messages échangés entre application et contrôleur
	DemandeSC            = "demandeSC"            // L'application demande la section critique
	FinSC                = "finSC"                // L'application libère la section critique
	Snapshot             = "snapshot"             // L'application demande un snapshot
	Update               = "update:"              // Préfixe pour les mises à jour (suivi du JSON)
	DebutSC              = "debutSC"              // Le contrôleur autorise l'entrée en SC
	SnapshotStateRequest = "snapshotStateRequest" // Le contrôleur demande l'état JSON à l'app
	SnapshotState        = "snapshotState:"
	LoadSnapshot         = "loadSnapshot:"      // App -> contrôleur, contient l'état JSON à charger
	LoadSnapshotState    = "loadSnapshotState:" // Contrôleur -> app, contient l'état JSON à appliquer

	// Séparateurs pour le format de messages réseau
	SepChamps = ";" // Séparateur entre champs
	SepCleVal = "=" // Séparateur clé-valeur
)
