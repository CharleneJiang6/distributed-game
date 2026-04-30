package distribue

// Estampille gère les estampilles logiques
type Estampille struct {
	valeur int
}

func NewEstampille() *Estampille {
	return &Estampille{valeur: 0}
}

// Incrementer incrémente l'horodatage
func (h *Estampille) Incrementer() {
	h.valeur++
}

// GetValeur retourne la valeur actuelle
func (h *Estampille) GetValeur() int {
	return h.valeur
}

// SetValeur définit la valeur
func (h *Estampille) SetValeur(v int) {
	h.valeur = v
}

// Recaler synchronise avec une valeur reçue
func (h *Estampille) Recaler(autre int) {
	if h.valeur < autre {
		h.valeur = autre + 1
	} else {
		h.valeur++
	}
}
