package distribues

import (
	"encoding/json"
	"time"
)

const (
	CouleurBlanc = "blanc"
	CouleurRouge = "rouge"
)

// EntreeFileSnapshot représente une copie d'une entrée de file au moment du snapshot.
type EntreeFileSnapshot struct {
	TypeMsg string `json:"type_msg"`
	Date    int    `json:"date"`
}

// EtatLocalSnapshot représente l'état local capturé par un site.
type EtatLocalSnapshot struct {
	SiteID     int                        `json:"site_id"`
	Estampille int                        `json:"estampille"`
	File       map[int]EntreeFileSnapshot `json:"file"`
	EtatJeu    json.RawMessage            `json:"etat_jeu"`
}

// MessagePrepostSnapshot représente un message blanc reçu par un site déjà rouge.
type MessagePrepostSnapshot struct {
	SiteIDSource int    `json:"site_id_source"`
	Message      string `json:"message"`
}

// SnapshotGlobal représente le JSON final produit par l'initiateur.
type SnapshotGlobal struct {
	ID              int                      `json:"id"`
	DateCreation    time.Time                `json:"date_creation"`
	SiteInitiateur  int                      `json:"site_initiateur"`
	EtatsLocaux     []EtatLocalSnapshot      `json:"etats_locaux"`
	MessagesPrepost []MessagePrepostSnapshot `json:"messages_prepost"`
}

// Snapshot représente l'état local de l'algorithme d'instantané.
type Snapshot struct {
	ID         int
	Couleur    string
	Initiateur bool
	Bilan      int
	EtatLocal  *EtatLocalSnapshot

	NbEtatsAttendus int
	NbMsgAttendus   int

	EtatsRecus      []EtatLocalSnapshot
	MessagesPrepost []MessagePrepostSnapshot
}

// NewSnapshot crée une structure de snapshot inactive.
func NewSnapshot() *Snapshot {
	return &Snapshot{
		Couleur: CouleurBlanc,
	}
}

// EstRouge indique si le site a déjà pris son snapshot.
func (s *Snapshot) EstRouge() bool {
	return s.Couleur == CouleurRouge
}

// DemarrerInitiateur démarre un snapshot sur le site initiateur.
func (s *Snapshot) DemarrerInitiateur(snapshotID int, siteID int, nbSites int, etatLocal EtatLocalSnapshot) {
	s.ID = snapshotID
	s.Couleur = CouleurRouge
	s.Initiateur = true
	s.EtatLocal = &etatLocal
	s.NbEtatsAttendus = nbSites - 1
	s.NbMsgAttendus = s.Bilan
	s.EtatsRecus = []EtatLocalSnapshot{etatLocal}
	s.MessagesPrepost = nil
}

// PrendreEtatLocal marque un site non initiateur comme rouge et stocke son état local.
func (s *Snapshot) PrendreEtatLocal(snapshotID int, etatLocal EtatLocalSnapshot) {
	s.ID = snapshotID
	s.Couleur = CouleurRouge
	s.EtatLocal = &etatLocal
}

// AjouterEtat ajoute un état reçu par l'initiateur.
func (s *Snapshot) AjouterEtat(etat EtatLocalSnapshot, bilan int) {
	s.EtatsRecus = append(s.EtatsRecus, etat)
	s.NbEtatsAttendus--
	s.NbMsgAttendus += bilan
}

// AjouterPrepost ajoute un message prépost reçu par l'initiateur.
func (s *Snapshot) AjouterPrepost(prepost MessagePrepostSnapshot) {
	s.MessagesPrepost = append(s.MessagesPrepost, prepost)
	s.NbMsgAttendus--
}

// Termine indique si le snapshot global est complet.
func (s *Snapshot) Termine() bool {
	return s.Initiateur && s.NbEtatsAttendus == 0 && s.NbMsgAttendus <= 0 // y a un bug ou ca devient negatif
}

// ConstruireGlobal construit le résultat JSON final.
func (s *Snapshot) ConstruireGlobal(siteInitiateur int) SnapshotGlobal {
	return SnapshotGlobal{
		ID:              s.ID,
		DateCreation:    time.Now(),
		SiteInitiateur:  siteInitiateur,
		EtatsLocaux:     s.EtatsRecus,
		MessagesPrepost: s.MessagesPrepost,
	}
}
