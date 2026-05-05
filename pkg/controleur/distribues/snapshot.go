package distribues

// EtatLocalSnapshot représente l'état local capturé par un site.
type EtatLocalSnapshot struct {
	SiteID     int
	Estampille int
	File       map[int]EntreeFileSnapshot
}

// EntreeFileSnapshot représente une copie d'une entrée de file au moment du snapshot.
type EntreeFileSnapshot struct {
	TypeMsg string
	Date    int
}

// Snapshot représente un instantané distribué du système.
type Snapshot struct {
	ID             int
	EnCours        bool
	EtatLocal      *EtatLocalSnapshot
	MarkersRecus   map[int]bool
	MessagesCanaux map[int][]string
}

// NewSnapshot crée une structure de snapshot inactive.
func NewSnapshot() *Snapshot {
	return &Snapshot{
		EnCours:        false,
		MarkersRecus:   make(map[int]bool),
		MessagesCanaux: make(map[int][]string),
	}
}

// Demarrer initialise un nouveau snapshot local.
func (s *Snapshot) Demarrer(snapshotID int, etatLocal *EtatLocalSnapshot) {
	s.ID = snapshotID
	s.EnCours = true
	s.EtatLocal = etatLocal
	s.MarkersRecus = make(map[int]bool)
	s.MessagesCanaux = make(map[int][]string)
}

// RecevoirMarker enregistre la réception d'un marker venant d'un site.
func (s *Snapshot) RecevoirMarker(siteID int) {
	s.MarkersRecus[siteID] = true
}

// ARecuMarker vérifie si un marker a déjà été reçu depuis un site.
func (s *Snapshot) ARecuMarker(siteID int) bool {
	return s.MarkersRecus[siteID]
}

// EnregistrerMessageCanal mémorise un message reçu sur un canal encore ouvert.
func (s *Snapshot) EnregistrerMessageCanal(siteID int, msg string) {
	if !s.EnCours {
		return
	}

	if s.ARecuMarker(siteID) {
		return
	}

	s.MessagesCanaux[siteID] = append(s.MessagesCanaux[siteID], msg)
}

// EstTermine indique si tous les markers attendus ont été reçus.
func (s *Snapshot) EstTermine(siteID int, nombreSites int) bool {
	if !s.EnCours {
		return false
	}

	for k := 1; k <= nombreSites; k++ {
		if k == siteID {
			continue
		}

		if !s.MarkersRecus[k] {
			return false
		}
	}

	return true
}

// Terminer clôt le snapshot.
func (s *Snapshot) Terminer() {
	s.EnCours = false
}
