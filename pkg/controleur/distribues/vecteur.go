package distribues

import "encoding/json"

// HorlogeVectorielle gère les horloges vectorielles.
type HorlogeVectorielle struct {
	valeurs map[int]int // map[siteID]valeur
}

func NewHorlogeVectorielle(nombreSites int) *HorlogeVectorielle {
	valeurs := make(map[int]int)
	for i := 0; i < nombreSites; i++ {
		valeurs[i] = 0
	}
	return &HorlogeVectorielle{valeurs: valeurs}
}

// Incrementer incrémente la composante pour ce site.
func (hv *HorlogeVectorielle) Incrementer(siteID int) {
	hv.valeurs[siteID]++
}

// AjouterSite ajoute une composante pour un nouveau site.
// Si le site existe déjà, sa valeur est conservée.
func (hv *HorlogeVectorielle) AjouterSite(siteID int) {
	if _, existe := hv.valeurs[siteID]; !existe {
		hv.valeurs[siteID] = 0
	}
}

// SupprimerSite retire la composante d'un site supprimé.
func (hv *HorlogeVectorielle) SupprimerSite(siteID int) {
	delete(hv.valeurs, siteID)
}

// GetValeurs retourne la valeur pour un site.
func (hv *HorlogeVectorielle) GetValeurs(siteID int) int {
	return hv.valeurs[siteID]
}

// SetValeurs définit la valeur pour un site.
func (hv *HorlogeVectorielle) SetValeurs(siteID int, v int) {
	hv.valeurs[siteID] = v
}

// Synchroniser synchronise avec une horloge reçue.
func (hv *HorlogeVectorielle) Synchroniser(autre *HorlogeVectorielle) {
	for siteID, val := range autre.valeurs {
		if val > hv.valeurs[siteID] {
			hv.valeurs[siteID] = val
		}
	}
}

// Copier retourne une copie de l'horloge.
func (hv *HorlogeVectorielle) Copier() *HorlogeVectorielle {
	copie := &HorlogeVectorielle{
		valeurs: make(map[int]int),
	}

	for siteID, val := range hv.valeurs {
		copie.SetValeurs(siteID, val)
	}

	return copie
}

// VersMap retourne une copie sérialisable de l'horloge.
func (hv *HorlogeVectorielle) VersMap() map[int]int {
	copie := make(map[int]int)

	for siteID, val := range hv.valeurs {
		copie[siteID] = val
	}

	return copie
}

// DepuisMap construit une horloge vectorielle à partir d'une map.
func DepuisMap(valeurs map[int]int) *HorlogeVectorielle {
	copie := make(map[int]int)

	for siteID, val := range valeurs {
		copie[siteID] = val
	}

	return &HorlogeVectorielle{valeurs: copie}
}

// DepuisJSON décode une horloge vectorielle envoyée dans un message.
func DepuisJSON(donnees string) (*HorlogeVectorielle, error) {
	var valeurs map[int]int
	if err := json.Unmarshal([]byte(donnees), &valeurs); err != nil {
		return nil, err
	}

	return DepuisMap(valeurs), nil
}

// VersJSON encode l'horloge vectorielle pour l'envoyer dans un message.
func (hv *HorlogeVectorielle) VersJSON() (string, error) {
	donnees, err := json.Marshal(hv.VersMap())
	if err != nil {
		return "", err
	}

	return string(donnees), nil
}
