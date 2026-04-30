package controleur

// EntreeFile représente une entrée dans la file d'attente répartie
type EntreeFile struct {
	TypeMsg string // Type du message (requete, liberation, accuse)
	Date    int    // Estampille
}
