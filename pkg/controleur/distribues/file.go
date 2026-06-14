package distribues

import "fmt"

const (
	TypeREQ = "REQ" // requête
	TypeREL = "REL" // libération
	TypeACK = "ACK" // accusé de réception
)

// EntreeFile représente une entrée dans la file d'attente répartie.
// Chaque entrée contient un type de message et une estampille (date logique).
type EntreeFile struct {
	Type string // Type du message ("REQ", "REL", ou "ACK")
	Date int    // Estampille (horloge logique)
}

// FileRepartie implémente l'algorithme de file d'attente répartie
// pour l'exclusion mutuelle dans un système distribué.
type FileRepartie struct {
	tab           map[int]EntreeFile // Entrées indexées par siteID (dynamique)
	horlogeLocale int                // Horloge logique de Lamport
}

// NouvelleFileRepartie crée une nouvelle file d'attente répartie.
// Initialise la map avec des entrées de type "REL" à l'estampille 0.
//
// Paramètres:
//   - nbSites: nombre total de sites dans le système (initialement)
func NouvelleFileRepartie(nbSites int) *FileRepartie {
	tab := make(map[int]EntreeFile)

	for i := 0; i < nbSites; i++ {
		tab[i] = EntreeFile{Type: TypeREL, Date: 0}
	}

	return &FileRepartie{
		tab:           tab,
		horlogeLocale: 0,
	}
}

// DemanderSC enregistre une demande de section critique provenant de l'application.
// Incrémente l'horloge locale et stocke une requête avec la nouvelle estampille.
// Retourne l'estampille de la requête.
//
// Paramètres:
//   - siteID: identifiant du site demandeur
func (f *FileRepartie) DemanderSC(siteID int) int {
	f.incrementerHorlogeLocale()
	f.tab[siteID] = EntreeFile{Type: TypeREQ, Date: f.horlogeLocale}
	return f.horlogeLocale
}

// LibererSC enregistre la libération de la section critique provenant de l'application.
// Incrémente l'horloge locale et stocke une libération avec la nouvelle estampille.
// Retourne l'estampille de la libération.
//
// Paramètres:
//   - siteID: identifiant du site qui libère
func (f *FileRepartie) LibererSC(siteID int) int {
	f.incrementerHorlogeLocale()
	f.tab[siteID] = EntreeFile{Type: TypeREL, Date: f.horlogeLocale}
	return f.horlogeLocale
}

// RecevoirRequete traite la réception d'une requête d'un autre site du réseau.
// Recale l'horloge locale et stocke la requête reçue.
//
// Paramètres:
//   - autreHorloge : horloge de la requête reçue
//   - autreSite: identifiant du site émetteur
func (f *FileRepartie) RecevoirRequete(autreHorloge int, autreSite int) {
	f.recaler(autreHorloge)
	f.tab[autreSite] = EntreeFile{Type: TypeREQ, Date: autreHorloge}
}

// RecevoirLiberation traite la réception d'une libération d'un autre site.
// Recale l'horloge locale et stocke la libération reçue.
//
// Paramètres:
//   - autreHorloge : horloge de la libération reçue
//   - autreSite: identifiant du site émetteur
func (f *FileRepartie) RecevoirLiberation(autreHorloge int, autreSite int) {
	f.recaler(autreHorloge)
	f.tab[autreSite] = EntreeFile{Type: TypeREL, Date: autreHorloge}
}

// RecevoirAccuse traite la réception d'un accusé de réception d'un autre site.
// Recale l'horloge locale. Ne stocke l'accusé que si aucune requête n'est
// déjà présente pour ce site.
//
// Paramètres:
//   - autreHorloge : horloge de l'accusé reçu
//   - autreSite: identifiant du site émetteur
func (f *FileRepartie) RecevoirAccuse(autreHorloge int, autreSite int) {
	f.recaler(autreHorloge)

	entree, ok := f.tab[autreSite]
	if !ok || entree.Type != TypeREQ {
		f.tab[autreSite] = EntreeFile{Type: TypeACK, Date: autreHorloge}
	}
}

// PeutEntrerSC vérifie si le site peut entrer en section critique.
// Retourne true si et seulement si :
//  1. Le site a émis une requête
//  2. Sa requête a la plus petite estampille parmi toutes les REQUÊTES actives selon l'ordre lexicographique
//
// (i.e. résoudre selon le siteID en cas d'égalité de date)
//
// Paramètres:
//   - siteID: identifiant du site à vérifier
func (f *FileRepartie) PeutEntrerSC(siteID int) bool {
	entree, ok := f.tab[siteID]
	if !ok || entree.Type != TypeREQ {
		return false
	}

	maDate := entree.Date

	for k, e := range f.tab {
		if k == siteID {
			continue
		}

		// Ignorer les ACK et REL
		if e.Type != TypeREQ {
			continue
		}

		autreDate := e.Date

		// Ordre lexicographique : (maDate, siteID) < (autreDate, k)
		if maDate > autreDate {
			return false
		}
		if maDate == autreDate && siteID > k {
			return false
		}
	}

	return true
}

// recaler met à jour l'horloge locale selon l'algorithme de Lamport :
// horlogeLocale = max(horlogeLocale, autreHorloge) + 1
func (f *FileRepartie) recaler(autreHorloge int) {
	if autreHorloge > f.horlogeLocale {
		f.horlogeLocale = autreHorloge + 1
	} else {
		f.incrementerHorlogeLocale()
	}
}

// incrementerHorlogeLocale incrémente l'horloge locale de 1
func (f *FileRepartie) incrementerHorlogeLocale() {
	f.horlogeLocale++
}

// ObtenirHorloge retourne la valeur actuelle de l'horloge locale
func (f *FileRepartie) ObtenirHorloge() int {
	return f.horlogeLocale
}

// ObtenirEstampille retourne l'estampille complète (horloge, siteID).
//
// Paramètres:
//   - siteID: identifiant du site
func (f *FileRepartie) ObtenirEstampille(siteID int) (int, int) {
	return f.horlogeLocale, siteID
}

func (f *FileRepartie) AjouterSite(id int) {
	f.tab[id] = EntreeFile{Type: TypeREL, Date: 0}
}

func (f *FileRepartie) SupprimerSite(id int) {
	delete(f.tab, id)
}

// CopierEtat retourne une copie de l'état interne de la file répartie.
func (f *FileRepartie) CopierEtat() (int, map[int]EntreeFileSnapshot) {
	copie := make(map[int]EntreeFileSnapshot)

	for siteID, entree := range f.tab {
		copie[siteID] = EntreeFileSnapshot{
			TypeMsg: entree.Type,
			Date:    entree.Date,
		}
	}

	return f.horlogeLocale, copie
}

// String retourne une représentation textuelle de l'entrée de la file pour le débogage.
func (e EntreeFile) String() string {
	return fmt.Sprintf("{Type:%s, Date:%d}", e.Type, e.Date)
}

// GetTab retourne une représentation textuelle de l'état de la file pour le débogage.
func (f *FileRepartie) GetTab() string {
	s := ""
	for siteID, entree := range f.tab {
		s += fmt.Sprintf("[Site %d: %s] ", siteID, entree.String())
	}
	return s
}
