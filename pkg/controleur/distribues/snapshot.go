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
	Vecteur    map[int]int                `json:"vecteur"`
	File       map[int]EntreeFileSnapshot `json:"file"`
	EtatJeu    json.RawMessage            `json:"etat_jeu"`
}

// MessagePrepostSnapshot représente un message blanc reçu par un site déjà rouge.
type MessagePrepostSnapshot struct {
	SiteIDSource int         `json:"site_id_source"`
	Message      string      `json:"message"`
	Vecteur      map[int]int `json:"vecteur,omitempty"`
}

// SnapshotGlobal représente le JSON final produit par l'initiateur.
type SnapshotGlobal struct {
	ID                    int                         `json:"id"`
	DateCreation          time.Time                   `json:"date_creation"`
	SiteInitiateur        int                         `json:"site_initiateur"`
	SitesActifs           []int                       `json:"sites_actifs"`
	EtatsLocaux           []EtatLocalSnapshot         `json:"etats_locaux"`
	MessagesPrepost       []MessagePrepostSnapshot    `json:"messages_prepost"`
	CoherentVectoriel     bool                        `json:"coherent_vectoriel"`
	AnomaliesVectorielles []AnomalieCoherenceSnapshot `json:"anomalies_vectorielles,omitempty"`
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

// AnomalieCoherenceSnapshot décrit une incohérence causale détectée.
type AnomalieCoherenceSnapshot struct {
	SiteObservateur int `json:"site_observateur"`
	SiteObserve     int `json:"site_observe"`
	ValeurObservee  int `json:"valeur_observee"`
	ValeurSauvee    int `json:"valeur_sauvee"`
}

// VerifierCoherenceVectorielle vérifie que les dates vectorielles des états locaux
// ne contiennent pas de dépendance causale absente du snapshot.
func VerifierCoherenceVectorielle(etats []EtatLocalSnapshot) []AnomalieCoherenceSnapshot {
	etatParSite := make(map[int]EtatLocalSnapshot)

	for _, etat := range etats {
		etatParSite[etat.SiteID] = etat
	}

	anomalies := []AnomalieCoherenceSnapshot{}

	for _, observateur := range etats {
		for siteObserve, valeurObservee := range observateur.Vecteur {
			etatObserve, ok := etatParSite[siteObserve]
			if !ok {
				continue
			}

			valeurSauvee := etatObserve.Vecteur[siteObserve]

			if valeurObservee > valeurSauvee {
				anomalies = append(anomalies, AnomalieCoherenceSnapshot{
					SiteObservateur: observateur.SiteID,
					SiteObserve:     siteObserve,
					ValeurObservee:  valeurObservee,
					ValeurSauvee:    valeurSauvee,
				})
			}
		}
	}

	return anomalies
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

// ResetApresTerminaison remet le snapshot en état inactif,
// tout en conservant le dernier ID utilisé.
func (s *Snapshot) ResetApresTerminaison() {
	dernierID := s.ID

	*s = Snapshot{
		ID:      dernierID,
		Couleur: CouleurBlanc,
	}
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
	for _, etatExistant := range s.EtatsRecus {
		if etatExistant.SiteID == etat.SiteID {
			return
		}
	}

	s.EtatsRecus = append(s.EtatsRecus, etat)

	if s.NbEtatsAttendus > 0 {
		s.NbEtatsAttendus--
	}

	s.NbMsgAttendus += bilan
}

// AjouterPrepost ajoute un message prépost reçu par l'initiateur.
func (s *Snapshot) AjouterPrepost(prepost MessagePrepostSnapshot) {
	s.MessagesPrepost = append(s.MessagesPrepost, prepost)
	s.NbMsgAttendus--
}

// Termine indique si le snapshot global est complet.
func (s *Snapshot) Termine() bool {
	return s.Initiateur && s.NbEtatsAttendus == 0 && s.NbMsgAttendus <= 0
}

// ConstruireGlobal construit le résultat JSON final.
func (s *Snapshot) ConstruireGlobal(siteInitiateur int, sitesActifs []int) SnapshotGlobal {
	anomalies := VerifierCoherenceVectorielle(s.EtatsRecus)

	return SnapshotGlobal{
		ID:                    s.ID,
		DateCreation:          time.Now(),
		SiteInitiateur:        siteInitiateur,
		SitesActifs:           sitesActifs,
		EtatsLocaux:           s.EtatsRecus,
		MessagesPrepost:       s.MessagesPrepost,
		CoherentVectoriel:     len(anomalies) == 0,
		AnomaliesVectorielles: anomalies,
	}
}
