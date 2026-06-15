package controleur

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"sr05_projet/pkg/affichage"
	"sr05_projet/pkg/controleur/distribues"
	"strconv"
	"strings"
	"time"
)

// Orchestrateur coordonne la logique du contrôleur distribué.
// Il fait le lien entre l'application de base et le réseau,
// en gérant l'exclusion mutuelle via une file d'attente répartie.
type Orchestrateur struct {
	siteID         int                      // Identifiant unique du site
	nbSitesInitial int                      // Nombre total de sites initial dans le réseau
	fileAttente    *distribues.FileRepartie // Gestionnaire de la file d'attente répartie
	enAttenteSC    bool                     // Indique si une goroutine attend l'autorisation d'entrée en SC
	snapshot       *distribues.Snapshot
	vecteur        *distribues.HorlogeVectorielle
	sitesExistants map[int]bool // Suivi des sites connus (pour gestion dynamique)
}

// NouvelOrchestateur crée une nouvelle instance d'orchestrateur.
//
// Paramètres:
//   - siteID: identifiant du site (0 à nbSites-1)
//   - nbSites: nombre total de sites dans le réseau
func NouvelOrchestateur(siteID, nbSites int) *Orchestrateur {
	sitesExistants := make(map[int]bool)
	for i := 0; i < nbSites; i++ {
		sitesExistants[i] = true
	}

	return &Orchestrateur{
		siteID:         siteID,
		nbSitesInitial: nbSites,
		fileAttente:    distribues.NouvelleFileRepartie(nbSites),
		enAttenteSC:    false,
		snapshot:       distribues.NewSnapshot(),
		vecteur:        distribues.NewHorlogeVectorielle(nbSites),
		sitesExistants: sitesExistants,
	}
}

// Demarrer lance la boucle principale du contrôleur.
// Lit les messages depuis stdin et les traite en continu.
func (o *Orchestrateur) Demarrer() {
	affichage.AffichageS("ctrl", fmt.Sprintf("Contrôleur démarré"))
	//Lecture du voisin ou de l'app
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024), 1024*1024*10)

	for scanner.Scan() {
		msgLu := scanner.Text()
		if msgLu == "" {
			continue
		}

		o.TraiterMessage(msgLu)
	}

	if err := scanner.Err(); err != nil {
		affichage.AffichageE("ctrl", fmt.Sprintf("[erreur] lecture stdin : %v", err))
	}
}

// DebugEtat affiche l'état des sites existants et de la file d'attente pour aider dans le debug.
func (o *Orchestrateur) DebugEtat() {
	affichage.AffichageS("ctrl", fmt.Sprintf("siteID=%d enAttenteSC=%v", o.siteID, o.enAttenteSC))
	affichage.AffichageS("ctrl", fmt.Sprintf("sitesExistants=%v", o.sitesExistants))
	affichage.AffichageS("ctrl", fmt.Sprintf("fileAttente=%v", o.fileAttente.GetTab()))
}

// nbSitesActifs retourne le nombre de sites actuellement connus.
func (o *Orchestrateur) nbSitesActifs() int {
	return len(o.sitesExistants)
}

// sitesActifs retourne la liste triée des sites actuellement connus.
func (o *Orchestrateur) sitesActifs() []int {
	sites := make([]int, 0, len(o.sitesExistants))

	for siteID := range o.sitesExistants {
		sites = append(sites, siteID)
	}

	sort.Ints(sites)
	return sites
}

// snapshotEnCours indique si la topologie ne doit pas être modifiée.
func (o *Orchestrateur) snapshotEnCours() bool {
	return o.snapshot != nil && o.snapshot.EstRouge()
}

// TraiterMessage détermine l'origine d'un message (application, réseau ou net)
// et délègue son traitement à la fonction appropriée.
func (o *Orchestrateur) TraiterMessage(msg string) {
	if strings.HasPrefix(msg, "NET:") {
		return
	}
	if strings.HasPrefix(msg, "NET_") {
		o.traiterMessageNet(msg)
		return
	}
	m := ParserMessage(msg)

	if m.EstMessageControle() {
		o.traiterMessageReseau(m)
	} else {
		o.traiterMessageApp(msg)
	}
}

// traiterMessageNet traite les messages de gestion dynamique du réseau (ajout/suppression de sites).
func (o *Orchestrateur) traiterMessageNet(msg string) {
	msgBrut := strings.TrimSpace(msg)
	msg = strings.Replace(msgBrut, "NET_", "", -1)

	if msg == "CHECK" {
		o.envoyerReseau("CHECK")
		return
	}

	if msg == "DEMAJOUTOK" {
		affichage.AffichageI("ctrl", fmt.Sprintf("site %d a recu: DEMAJOUTOK", o.siteID))
		affichage.AffichageI("ctrl", "envoi 'AccepteAjout' vers l'APP")
		o.envoyerApp("AccepteAjout")
		return
	}

	if strings.HasPrefix(msg, "AJOUT_") {
		// Exemple: "AJOUT_5"
		idStr := strings.TrimPrefix(msg, "AJOUT_")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			affichage.AffichageE("ctrl", fmt.Sprintf("NET_AJOUT invalide: %s", msg))
			return
		}
		o.surAjoutSiteNet(id - 1)                   // mettre à jour la file et le vecteur
		o.envoyerApp("AJOUT_" + strconv.Itoa(id-1)) // pour que l'APP mette à jour l'état de son réplicat de la ressource commune
		return
	}

	if msg == "DEMSUPPROK" {
		affichage.AffichageI("ctrl", fmt.Sprintf("site %d a recu: DEMSUPPROK", o.siteID))
		affichage.AffichageI("ctrl", "envoi 'AccepteSuppression' vers l'APP")
		o.envoyerApp("AccepteSuppression")
		return
	}

	if strings.HasPrefix(msg, "INSER_") {
		fmt.Fprintf(os.Stderr, "site %d a recu: %s\n", o.siteID, msg)
		filePath := strings.TrimPrefix(msg, "INSER_")
		filePath = strings.TrimSpace(filePath)

		donnees, err := os.ReadFile(filePath)
		if err != nil {
			affichage.AffichageE("ctrl", fmt.Sprintf("lecture fichier snapshot: %v", err))
			return
		}

		// Parse le SnapshotGlobal pour extraire le bon etat_jeu = etat jeu du site courant
		var snapshot distribues.SnapshotGlobal
		if err := json.Unmarshal(donnees, &snapshot); err != nil {
			affichage.AffichageE("ctrl", fmt.Sprintf("parse snapshot: %v", err))
			return
		}

		var etatJeuBrut json.RawMessage
		for _, etatLocal := range snapshot.EtatsLocaux {
			if etatLocal.SiteID == o.siteID {
				etatJeuBrut = etatLocal.EtatJeu
				break
			}
		}
		// On prend le premier etat si c'est un nouveau site
		if etatJeuBrut == nil {
			for _, etatLocal := range snapshot.EtatsLocaux {
				etatJeuBrut = etatLocal.EtatJeu
				break
			}
		}

		if etatJeuBrut == nil {
			affichage.AffichageE("ctrl", "aucun état trouvé dans le snapshot")
			return
		}

		var buf bytes.Buffer
		if err := json.Compact(&buf, etatJeuBrut); err != nil {
			affichage.AffichageE("ctrl", fmt.Sprintf("compactage snapshot: %v", err))
			return
		}

		o.envoyerApp(LoadSnapshotState + buf.String())
		return
	}

	if strings.HasPrefix(msg, "SUPPRIMER_") {
		affichage.AffichageI("ctrl", fmt.Sprintf("site %d a recu: %s", o.siteID, msg))
		// Exemple: "SUPPRIMER_3"
		idStr := strings.TrimPrefix(msg, "SUPPRIMER_")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			affichage.AffichageE("ctrl", fmt.Sprintf("NET_SUPPRIMER invalide: %s", msg))
			return
		}
		o.surSuppressionSiteNet(id - 1)
		affichage.AffichageI("ctrl", fmt.Sprintf("envoi SUPPRIMER_%v à l'APP", id-1))
		o.envoyerApp("SUPPRIMER_" + strconv.Itoa(id-1)) // pour que l'APP mette à jour l'état de son réplicat de la ressource commune
		return
	}

	// Autres messages NET éventuels à ajouter plus tard
	affichage.AffichageW("ctrl", fmt.Sprintf("message NET inconnu: %s", msg))
}

func (o *Orchestrateur) surAjoutSiteNet(nouveauSiteID int) {
	if o.sitesExistants[nouveauSiteID] {
		affichage.AffichageW("ctrl",
			fmt.Sprintf("ajout ignoré: le site %d existe déjà", nouveauSiteID),
		)
		return
	}

	o.fileAttente.AjouterSite(nouveauSiteID)
	o.vecteur.AjouterSite(nouveauSiteID)
	o.sitesExistants[nouveauSiteID] = true

	affichage.AffichageS("ctrl",
		fmt.Sprintf("ajout du site %d, sites actifs=%v, état de la file : %s",
			nouveauSiteID,
			o.sitesActifs(),
			o.fileAttente.GetTab(),
		),
	)
}

func (o *Orchestrateur) surSuppressionSiteNet(siteIDASupprimer int) {
	if o.snapshotEnCours() {
		affichage.AffichageW("ctrl",
			fmt.Sprintf("suppression du site %d refusée: snapshot en cours", siteIDASupprimer),
		)
		return
	}

	if siteIDASupprimer == o.siteID {
		affichage.AffichageW("ctrl",
			fmt.Sprintf("suppression ignorée: le site courant %d ne peut pas se supprimer lui-même", siteIDASupprimer),
		)
		return
	}

	if !o.sitesExistants[siteIDASupprimer] {
		affichage.AffichageW("ctrl",
			fmt.Sprintf("suppression ignorée: le site %d n'existe pas", siteIDASupprimer),
		)
		return
	}

	o.fileAttente.SupprimerSite(siteIDASupprimer)
	o.vecteur.SupprimerSite(siteIDASupprimer)
	delete(o.sitesExistants, siteIDASupprimer)

	// Après suppression dynamique, on évite de garder un bilan positif
	// lié à des messages d'un site qui ne participera plus au snapshot.
	if !o.snapshot.EstRouge() {
		o.snapshot.Bilan = 0
		o.snapshot.NbEtatsAttendus = 0
		o.snapshot.NbMsgAttendus = 0
	}

	affichage.AffichageS("ctrl",
		fmt.Sprintf("suppression du site %d, sites actifs=%v, état de la file : %s",
			siteIDASupprimer,
			o.sitesActifs(),
			o.fileAttente.GetTab(),
		),
	)
}

// traiterMessageApp traite les messages provenant de l'application locale.
// Reconnaît les commandes : demandeSC, finSC, snapshot, et update:...
func (o *Orchestrateur) traiterMessageApp(msg string) {
	switch {
	case msg == DemandeSC:
		o.surDemandeSC()

	case msg == FinSC:
		o.surFinSC()

	case msg == Snapshot:
		o.surSnapshot()

	case strings.HasPrefix(msg, SnapshotState):
		etatJSON := strings.TrimPrefix(msg, SnapshotState)
		o.surSnapshotState(etatJSON)

	case strings.HasPrefix(msg, LoadSnapshot):
		etatJSON := strings.TrimPrefix(msg, LoadSnapshot)
		o.surLoadSnapshotApp(etatJSON)

	case strings.HasPrefix(msg, Update):
		msgApp := strings.TrimPrefix(msg, Update)
		o.surUpdateApp(msgApp)

	// Traitement des messages concernant ajout d'un joueur
	case msg == "demandeAjout": // demande préliminaire pour pouvoir avoir le droit d'effectuer un ajout
		affichage.AffichageI("ctrl", fmt.Sprintf("envoi %v au réseau", msg))
		o.envoyerReseau("DEMAJOUT")

	case msg == "Ajout": // après l'action précédente, cette demande-ci demande à ajouter effectivement
		affichage.AffichageI("ctrl", fmt.Sprintf("envoi %v au réseau", msg))
		o.envoyerReseau("AJOUT")

	// Traitement des messages concernant suppression d'un joueur
	case msg == "demandeSuppression": // demande préliminaire pour pouvoir avoir le droit d'effectuer un ajout
		affichage.AffichageI("ctrl", fmt.Sprintf("envoi %v au réseau", msg))
		o.envoyerReseau("DEMSUPPR")

	case msg == "Suppression": // après l'action précédente, cette demande-ci demande à ajouter effectivement
		affichage.AffichageI("ctrl", fmt.Sprintf("envoi %v au réseau", msg))
		o.envoyerReseau("SUPPR")
	default:
		//affichage.AffichageI("app→ctrl", fmt.Sprintf("Filtre message vers controleur: %s", msg))
	}
}

func (o *Orchestrateur) surLoadSnapshotApp(etatJSON string) {
	o.envoyerApp(LoadSnapshotState + etatJSON)

	etatEncode := base64.StdEncoding.EncodeToString([]byte(etatJSON))

	msg := FormaterMessage(
		"type", TypeLOAD_SNAPSHOT,
		"src", strconv.Itoa(o.siteID),
		"etat", etatEncode,
	)

	o.envoyerReseau(msg)

	affichage.AffichageS("ctrl", "chargement snapshot appliqué localement et diffusé")
}

func (o *Orchestrateur) surLoadSnapshotReseau(m *Message, srcSite int) {
	etatEncode := m.TrouverValeur("etat")

	donnees, err := base64.StdEncoding.DecodeString(etatEncode)
	if err != nil {
		affichage.AffichageE("ctrl", fmt.Sprintf("LOAD_SNAPSHOT invalide: %v", err))
		return
	}

	o.envoyerApp(LoadSnapshotState + string(donnees))

	affichage.AffichageS("ctrl", fmt.Sprintf("chargement snapshot reçu du site %d", srcSite))
}

// surDemandeSC traite une demande de section critique de l'application.
// Enregistre la demande localement, diffuse une requête au réseau,
// et lance une goroutine qui attendra l'autorisation d'entrée.
func (o *Orchestrateur) surDemandeSC() {
	affichage.AffichageI("ctrl", "réception [demandeSC] de l'app")

	estampille := o.fileAttente.DemanderSC(o.siteID)

	msgReq := FormaterMessage(
		"type", TypeREQ,
		"hlg", strconv.Itoa(estampille),
		"src", strconv.Itoa(o.siteID),
	)

	o.envoyerReseau(msgReq)

	hlg, site := o.fileAttente.ObtenirEstampille(o.siteID)
	affichage.AffichageI("ctrl", fmt.Sprintf("diffusion [REQ] %s", FormaterEstampille(hlg, site)))

	go o.attendreAutorisationSC()
}

// attendreAutorisationSC attend que la requête locale devienne la plus ancienne.
// Vérifie périodiquement si l'entrée en SC est autorisée.
// Cette goroutine permet de ne pas bloquer la boucle principale
// pendant l'attente des ACK des autres sites.
func (o *Orchestrateur) attendreAutorisationSC() {
	o.enAttenteSC = true

	for {
		if o.fileAttente.PeutEntrerSC(o.siteID) {
			hlg, site := o.fileAttente.ObtenirEstampille(o.siteID)
			affichage.AffichageS("ctrl",
				fmt.Sprintf("[file] entrée SC autorisée : %s minimal; \navec tab %s",
					FormaterEstampille(hlg, site),
					o.fileAttente.GetTab(),
				),
			)

			o.envoyerApp(DebutSC)
			affichage.AffichageI("ctrl", "envoi [debutSC] à l'app")

			o.enAttenteSC = false
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// surFinSC traite la fin de section critique de l'application.
// Enregistre la libération localement et diffuse un message au réseau.
func (o *Orchestrateur) surFinSC() {
	affichage.AffichageI("ctrl", "réception [finSC] de l'app")

	estampille := o.fileAttente.LibererSC(o.siteID)

	msgRel := FormaterMessage(
		"type", TypeREL,
		"hlg", strconv.Itoa(estampille),
		"src", strconv.Itoa(o.siteID),
	)

	o.envoyerReseau(msgRel)
	affichage.AffichageI("ctrl", fmt.Sprintf("diffusion [REL] %s", FormaterEstampille(estampille, o.siteID)))
}

func (o *Orchestrateur) surSnapshotState(etatJSON string) {
	etatLocal := o.construireEtatLocalSnapshot([]byte(etatJSON))

	if o.snapshot.Initiateur {
		o.snapshot.EtatLocal = &etatLocal
		o.snapshot.EtatsRecus = append(o.snapshot.EtatsRecus, etatLocal)
		o.verifierFinSnapshot()
		return
	}

	o.snapshot.EtatLocal = &etatLocal
	o.envoyerEtatSnapshot(etatLocal, o.snapshot.Bilan)
}

func (o *Orchestrateur) envoyerEtatSnapshot(etatLocal distribues.EtatLocalSnapshot, bilan int) {
	o.vecteur.Incrementer(o.siteID)

	vecteurJSON, err := o.vecteur.VersJSON()
	if err != nil {
		affichage.AffichageE("ctrl", fmt.Sprintf("erreur sérialisation vecteur état snapshot: %v", err))
		return
	}

	donnees, err := json.Marshal(etatLocal)
	if err != nil {
		affichage.AffichageE("ctrl", fmt.Sprintf("erreur sérialisation état snapshot: %v", err))
		return
	}

	msg := FormaterMessage(
		"type", TypeSNAPSHOT_ETAT,
		"snapshot", strconv.Itoa(o.snapshot.ID),
		"src", strconv.Itoa(o.siteID),
		"bilan", strconv.Itoa(bilan),
		"etat", string(donnees),
		"vecteur", vecteurJSON,
	)

	o.envoyerReseau(msg)
	affichage.AffichageI("ctrl", fmt.Sprintf("envoi [SNAPSHOT_ETAT] bilan=%d vecteur=%s", bilan, vecteurJSON))
}

func (o *Orchestrateur) surEtatSnapshot(m *Message, srcSite int) {
	if !o.snapshot.Initiateur {
		return
	}

	if !o.sitesExistants[srcSite] {
		affichage.AffichageW("ctrl",
			fmt.Sprintf("SNAPSHOT_ETAT ignoré: site %d inconnu ou supprimé", srcSite),
		)
		return
	}

	if vecteurMsg := m.TrouverValeur("vecteur"); vecteurMsg != "" {
		vecteurRecu, err := distribues.DepuisJSON(vecteurMsg)
		if err != nil {
			affichage.AffichageE("ctrl", fmt.Sprintf("vecteur SNAPSHOT_ETAT invalide: %v", err))
		} else {
			o.vecteur.Synchroniser(vecteurRecu)
			o.vecteur.Incrementer(o.siteID)
		}
	}

	bilan, _ := strconv.Atoi(m.TrouverValeur("bilan"))

	var etatLocal distribues.EtatLocalSnapshot
	if err := json.Unmarshal([]byte(m.TrouverValeur("etat")), &etatLocal); err != nil {
		affichage.AffichageE("ctrl", fmt.Sprintf("erreur décodage état snapshot: %v", err))
		return
	}

	o.snapshot.AjouterEtat(etatLocal, bilan)

	affichage.AffichageI("ctrl", fmt.Sprintf(
		"réception [SNAPSHOT_ETAT] site=%d bilan=%d états_restants=%d messages_restants=%d",
		srcSite,
		bilan,
		o.snapshot.NbEtatsAttendus,
		o.snapshot.NbMsgAttendus,
	))

	o.verifierFinSnapshot()
}

func (o *Orchestrateur) construireEtatLocalSnapshot(etatJeuJSON []byte) distribues.EtatLocalSnapshot {
	horloge, file := o.fileAttente.CopierEtat()

	return distribues.EtatLocalSnapshot{
		SiteID:     o.siteID,
		Estampille: horloge,
		Vecteur:    o.vecteur.Copier().VersMap(),
		File:       file,
		EtatJeu:    etatJeuJSON,
	}
}

// surUpdateApp traite une mise à jour de l'application.
// Enrichit le message avec les métadonnées de contrôle et le diffuse au réseau.
//
// Paramètre:
//   - msgApp: message applicatif (format libre, typiquement sérialisé)
func (o *Orchestrateur) surUpdateApp(msgApp string) {
	affichage.AffichageI("ctrl", "réception [UPDATE] de l'application")

	o.vecteur.Incrementer(o.siteID)

	vecteurJSON, err := o.vecteur.VersJSON()
	if err != nil {
		affichage.AffichageE("ctrl", fmt.Sprintf("erreur sérialisation vecteur: %v", err))
		return
	}

	estampille := o.fileAttente.ObtenirHorloge()

	msgUpdate := FormaterMessage(
		"type", TypeUPDATE,
		"msg", msgApp,
		"hlg", strconv.Itoa(estampille),
		"src", strconv.Itoa(o.siteID),
		"color", o.snapshot.Couleur,
		"snapshot", strconv.Itoa(o.snapshot.ID),
		"vecteur", vecteurJSON,
	)

	o.envoyerReseau(msgUpdate)
	o.snapshot.Bilan += o.nbSitesActifs() - 1

	affichage.AffichageI("ctrl", fmt.Sprintf("diffusion [UPDATE] bilan=%d vecteur=%s", o.snapshot.Bilan, vecteurJSON))
}

// surSnapshot traite une demande de snapshot de l'application.
func (o *Orchestrateur) surSnapshot() {
	affichage.AffichageI("app→ctrl", "[snapshot] demandé")

	if o.snapshot.EstRouge() {
		affichage.AffichageW("ctrl", "snapshot déjà en cours ou déjà pris")
		return
	}

	o.vecteur.Incrementer(o.siteID)

	vecteurJSON, err := o.vecteur.VersJSON()
	if err != nil {
		affichage.AffichageE("ctrl", fmt.Sprintf("erreur sérialisation vecteur snapshot: %v", err))
		return
	}

	o.snapshot.ID++
	o.snapshot.Couleur = distribues.CouleurRouge
	o.snapshot.Initiateur = true
	o.snapshot.NbEtatsAttendus = o.nbSitesActifs() - 1
	o.snapshot.NbMsgAttendus = o.snapshot.Bilan
	o.snapshot.EtatsRecus = nil
	o.snapshot.MessagesPrepost = nil

	o.envoyerApp(SnapshotStateRequest)

	msgStart := FormaterMessage(
		"type", TypeSNAPSHOT_START,
		"snapshot", strconv.Itoa(o.snapshot.ID),
		"src", strconv.Itoa(o.siteID),
		"vecteur", vecteurJSON,
	)

	o.envoyerReseau(msgStart)

	affichage.AffichageI("ctrl", fmt.Sprintf(
		"snapshot initié id=%d bilan=%d états_attendus=%d messages_attendus=%d vecteur=%s",
		o.snapshot.ID,
		o.snapshot.Bilan,
		o.snapshot.NbEtatsAttendus,
		o.snapshot.NbMsgAttendus,
		vecteurJSON,
	))
}

// traiterMessageReseau traite les messages provenant du réseau.
// Filtre les messages émis par le site local et délègue le traitement
// selon le type de message (REQ, ACK, REL, UPDATE, SNAPSHOT).
// Traite également les messages d'ajout/suppression de nouveaux joueurs.
func (o *Orchestrateur) traiterMessageReseau(m *Message) {
	srcSiteStr := m.TrouverValeur("src")
	if srcSiteStr == "" {
		return
	}

	srcSite, _ := strconv.Atoi(srcSiteStr)
	// On ignore les messages que l'on a soi-même émis (ils ont fait le tour du réseau)
	if srcSite == o.siteID {
		return
	}

	srcSite, _ = strconv.Atoi(srcSiteStr)
	// On ignore les messages que l'on a soi-même émis (ils ont fait le tour du réseau)
	if srcSite == o.siteID {
		return
	}

	if !o.sitesExistants[srcSite] {
		affichage.AffichageW("ctrl",
			fmt.Sprintf("message réseau ignoré: site source %d inconnu ou supprimé", srcSite),
		)
		return
	}

	//envoie du message au voisin
	o.envoyerReseau(m.Brut)

	typeMsg := m.TrouverValeur("type")

	switch typeMsg {
	case TypeREQ:
		o.surREQ(m, srcSite)

	case TypeACK:
		o.surACK(m, srcSite)

	case TypeREL:
		o.surREL(m, srcSite)

	case TypeUPDATE:
		o.surUPDATE(m, srcSite)

	case TypeSNAPSHOT_START:
		o.surSnapshotStart(m, srcSite)

	case TypeSNAPSHOT_ETAT:
		o.surEtatSnapshot(m, srcSite)

	case TypeSNAPSHOT_PREPOST:
		o.surPrepostSnapshot(m, srcSite)

	case TypeSNAPSHOT_DONE:
		o.surSnapshotDone(m, srcSite)

	case TypeLOAD_SNAPSHOT:
		o.surLoadSnapshotReseau(m, srcSite)
	}
}

func (o *Orchestrateur) surSnapshotDone(m *Message, srcSite int) {
	snapshotID, _ := strconv.Atoi(m.TrouverValeur("snapshot"))

	if o.snapshot.ID != snapshotID {
		affichage.AffichageW("ctrl", fmt.Sprintf(
			"SNAPSHOT_DONE ignoré: id reçu=%d id local=%d",
			snapshotID,
			o.snapshot.ID,
		))
		return
	}

	o.snapshot.ResetApresTerminaison()

	affichage.AffichageS("ctrl", fmt.Sprintf(
		"snapshot %d terminé sur ordre du site %d, couleur remise à blanc",
		snapshotID,
		srcSite,
	))
}

func (o *Orchestrateur) surSnapshotStart(m *Message, srcSite int) {
	if o.snapshot.EstRouge() {
		return
	}

	if vecteurMsg := m.TrouverValeur("vecteur"); vecteurMsg != "" {
		vecteurRecu, err := distribues.DepuisJSON(vecteurMsg)
		if err != nil {
			affichage.AffichageE("ctrl", fmt.Sprintf("vecteur SNAPSHOT_START invalide: %v", err))
		} else {
			o.vecteur.Synchroniser(vecteurRecu)
			o.vecteur.Incrementer(o.siteID)
		}
	} else {
		o.vecteur.Incrementer(o.siteID)
	}

	snapshotID, _ := strconv.Atoi(m.TrouverValeur("snapshot"))

	o.snapshot.ID = snapshotID
	o.snapshot.Couleur = distribues.CouleurRouge
	o.snapshot.Initiateur = false

	o.envoyerApp(SnapshotStateRequest)

	affichage.AffichageI("ctrl", fmt.Sprintf(
		"réception [SNAPSHOT_START] du site %d, prise état local snapshot=%d",
		srcSite,
		snapshotID,
	))
}

// surREQ traite la réception d'une requête d'entrée en SC.
// Enregistre la requête dans la file locale, envoie immédiatement un ACK,
// et vérifie si la requête locale peut maintenant entrer en SC.
func (o *Orchestrateur) surREQ(m *Message, srcSite int) {
	estampilleStr := m.TrouverValeur("hlg")
	estampille, _ := strconv.Atoi(estampilleStr)

	affichage.AffichageI("ctrl", fmt.Sprintf("réception [REQ] du réseau %s", FormaterEstampille(estampille, srcSite)))

	o.fileAttente.RecevoirRequete(estampille, srcSite)

	estampilleActuelle := o.fileAttente.ObtenirHorloge()
	msgAck := FormaterMessage(
		"type", TypeACK,
		"hlg", strconv.Itoa(estampilleActuelle),
		"src", strconv.Itoa(o.siteID),
		"dest", strconv.Itoa(srcSite),
	)

	o.envoyerReseau(msgAck)
	affichage.AffichageI("ctrl", fmt.Sprintf("envoi [ACK] vers site %d", srcSite))

	if !o.enAttenteSC {
		o.verifierAutorisationSC()
	}
}

// surACK traite la réception d'un accusé de réception.
// Enregistre l'ACK dans la file locale et vérifie si l'entrée en SC est autorisée.
func (o *Orchestrateur) surACK(m *Message, srcSite int) {
	estampilleStr := m.TrouverValeur("hlg")
	estampille, _ := strconv.Atoi(estampilleStr)

	destStr := m.TrouverValeur("dest")
	if destStr != "" {
		dest, _ := strconv.Atoi(destStr)
		if dest != o.siteID { // Ignorer si le site courant n'est pas le destinataire de l'ACK
			return
		}
	}

	affichage.AffichageI("ctrl", fmt.Sprintf("réception [ACK] du site %d", srcSite))

	o.fileAttente.RecevoirAccuse(estampille, srcSite)

	if !o.enAttenteSC {
		o.verifierAutorisationSC()
	}
}

// surREL traite la réception d'une libération de SC.
// Enregistre la libération dans la file locale et vérifie si la requête
// locale peut maintenant entrer en SC.
func (o *Orchestrateur) surREL(m *Message, srcSite int) {
	estampilleStr := m.TrouverValeur("hlg")
	estampille, _ := strconv.Atoi(estampilleStr)

	affichage.AffichageI("ctrl", fmt.Sprintf("réception [REL] %s", FormaterEstampille(estampille, srcSite)))

	o.fileAttente.RecevoirLiberation(estampille, srcSite)

	if !o.enAttenteSC {
		o.verifierAutorisationSC()
	}
}

func (o *Orchestrateur) envoyerPrepostSnapshot(message string) {
	msg := FormaterMessage(
		"type", TypeSNAPSHOT_PREPOST,
		"snapshot", strconv.Itoa(o.snapshot.ID),
		"src", strconv.Itoa(o.siteID),
		"message", message,
	)

	o.envoyerReseau(msg)
	affichage.AffichageI("ctrl", "envoi [SNAPSHOT_PREPOST]")
}

func (o *Orchestrateur) surPrepostSnapshot(m *Message, srcSite int) {
	if !o.snapshot.Initiateur {
		return
	}

	prepost := distribues.MessagePrepostSnapshot{
		SiteIDSource: srcSite,
		Message:      m.TrouverValeur("message"),
	}

	o.snapshot.AjouterPrepost(prepost)

	affichage.AffichageI("ctrl", fmt.Sprintf(
		"réception [SNAPSHOT_PREPOST] site=%d messages_restants=%d",
		srcSite,
		o.snapshot.NbMsgAttendus,
	))

	o.verifierFinSnapshot()
}

func (o *Orchestrateur) verifierFinSnapshot() {
	if !o.snapshot.Termine() {
		return
	}

	global := o.snapshot.ConstruireGlobal(o.siteID, o.sitesActifs())

	donnees, err := json.MarshalIndent(global, "", "  ")
	if err != nil {
		affichage.AffichageE("ctrl", fmt.Sprintf("erreur génération snapshot global: %v", err))
		return
	}

	snapshotID := o.snapshot.ID
	nomFichier := fmt.Sprintf("snapshot_%d_site_%d.json", snapshotID, o.siteID)

	if err := os.WriteFile(nomFichier, donnees, 0644); err != nil {
		affichage.AffichageE("ctrl", fmt.Sprintf("erreur écriture snapshot: %v", err))
		return
	}

	affichage.AffichageS("ctrl", fmt.Sprintf("snapshot global terminé: %s", nomFichier))

	msgDone := FormaterMessage(
		"type", TypeSNAPSHOT_DONE,
		"snapshot", strconv.Itoa(snapshotID),
		"src", strconv.Itoa(o.siteID),
		"file", nomFichier,
	)

	o.envoyerReseau(msgDone)
	o.snapshot.ResetApresTerminaison()

	affichage.AffichageI("ctrl", fmt.Sprintf(
		"diffusion [SNAPSHOT_DONE] snapshot=%d fichier=%s",
		snapshotID,
		nomFichier,
	))
	o.envoyerReseau("SNAPSHOTDONE" + nomFichier)
}

// surUPDATE traite la réception d'une mise à jour de l'état répliqué.
// Extrait le message applicatif et le transmet à l'application locale.
func (o *Orchestrateur) surUPDATE(m *Message, srcSite int) {
	affichage.AffichageI("ctrl", fmt.Sprintf("réception [UPDATE] du site %d", srcSite))

	if vecteurMsg := m.TrouverValeur("vecteur"); vecteurMsg != "" {
		vecteurRecu, err := distribues.DepuisJSON(vecteurMsg)
		if err != nil {
			affichage.AffichageE("ctrl", fmt.Sprintf("vecteur UPDATE invalide: %v", err))
		} else {
			o.vecteur.Synchroniser(vecteurRecu)
			o.vecteur.Incrementer(o.siteID)
		}
	} else {
		o.vecteur.Incrementer(o.siteID)
	}

	o.snapshot.Bilan--

	couleurMsg := m.TrouverValeur("color")

	if couleurMsg == distribues.CouleurRouge && o.snapshot.Couleur == distribues.CouleurBlanc {
		o.snapshot.Couleur = distribues.CouleurRouge
		o.snapshot.ID, _ = strconv.Atoi(m.TrouverValeur("snapshot"))

		o.envoyerApp(SnapshotStateRequest)

		affichage.AffichageI("ctrl", fmt.Sprintf(
			"premier message rouge reçu, prise du snapshot local id=%d",
			o.snapshot.ID,
		))
	}

	if couleurMsg == distribues.CouleurBlanc && o.snapshot.Couleur == distribues.CouleurRouge {
		o.envoyerPrepostSnapshot(m.Brut)
	}

	msgApp := m.TrouverValeur("msg")

	o.envoyerApp(msgApp)
	affichage.AffichageI("ctrl", fmt.Sprintf("envoi [UPDATE] du site %d vers l'app", srcSite))
}

// verifierAutorisationSC vérifie si le site peut entrer en section critique
// et envoie l'autorisation à l'application si c'est le cas.
// Cette fonction factorise la logique commune à surREQ, surACK et surREL.
func (o *Orchestrateur) verifierAutorisationSC() {
	if !o.enAttenteSC {
		return
	}
	if o.fileAttente.PeutEntrerSC(o.siteID) {
		o.envoyerApp(DebutSC)
	}
}

// envoyerReseau envoie un message sur le réseau via stdout.
// Le message est au format clé-valeur et sera acheminé par les tubes.
func (o *Orchestrateur) envoyerReseau(msg string) {
	fmt.Println("CTL:" + msg)
}

// envoyerApp envoie un message à l'application locale via stdout.
// Dans l'architecture en tubes, stdout du contrôleur = stdin de l'application.
func (o *Orchestrateur) envoyerApp(msg string) {
	fmt.Println(msg)
}
