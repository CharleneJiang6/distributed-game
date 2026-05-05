package distribues

// HorlogeVectorielle gère les horloges vectorielles
type HorlogeVectorielle struct {
	valeurs map[int]int // map[siteID]valeur
}

func NewHorlogeVectorielle(nombreSites int) *HorlogeVectorielle {
	valeurs := make(map[int]int)
	for i := 1; i <= nombreSites; i++ {
		valeurs[i] = 0
	}
	return &HorlogeVectorielle{valeurs: valeurs}
}

// Incrementer incrémente la composante pour ce site
func (hv *HorlogeVectorielle) Incrementer(siteID int) {
	hv.valeurs[siteID]++
}

// GetValeurs retourne la valeur pour un site
func (hv *HorlogeVectorielle) GetValeurs(siteID int) int {
	return hv.valeurs[siteID]
}

// SetValeurs définit la valeur pour un site
func (hv *HorlogeVectorielle) SetValeurs(siteID int, v int) {
	hv.valeurs[siteID] = v
}

// Synchroniser synchronise avec une horloge reçue
func (hv *HorlogeVectorielle) Synchroniser(autre *HorlogeVectorielle) {
	for siteID, val := range autre.valeurs {
		if val > hv.valeurs[siteID] {
			hv.valeurs[siteID] = val
		}
	}
}

// Copier retourne une copie de l'horloge
func (hv *HorlogeVectorielle) Copier() *HorlogeVectorielle {
	copie := NewHorlogeVectorielle(len(hv.valeurs))
	for siteID, val := range hv.valeurs {
		copie.SetValeurs(siteID, val)
	}
	return copie
}
