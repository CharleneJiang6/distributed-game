package controleur

import (
	"bufio"
	"fmt"
	"os"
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
	siteID      int                      // Identifiant unique du site
	nbSites     int                      // Nombre total de sites dans le réseau
	fileAttente *distribues.FileRepartie // Gestionnaire de la file d'attente répartie
	enAttenteSC bool                     // Indique si une goroutine attend l'autorisation d'entrée en SC
}

// NouvelOrchestateur crée une nouvelle instance d'orchestrateur.
//
// Paramètres:
//   - siteID: identifiant du site (0 à nbSites-1)
//   - nbSites: nombre total de sites dans le réseau
func NouvelOrchestateur(siteID, nbSites int) *Orchestrateur {
	return &Orchestrateur{
		siteID:      siteID,
		nbSites:     nbSites,
		fileAttente: distribues.NouvelleFileRepartie(nbSites),
		enAttenteSC: false,
	}
}

// Demarrer lance la boucle principale du contrôleur.
// Lit les messages depuis stdin et les traite en continu.
func (o *Orchestrateur) Demarrer() {
	affichage.AffichageS("ctrl", fmt.Sprintf("Contrôleur démarré"))
	//Lecture du voisin ou de l'app
	scanner := bufio.NewScanner(os.Stdin)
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

// TraiterMessage détermine l'origine d'un message (application ou réseau)
// et délègue son traitement à la fonction appropriée.
func (o *Orchestrateur) TraiterMessage(msg string) {
	m := ParserMessage(msg)

	if m.EstMessageControle() {
		o.traiterMessageReseau(m)
	} else {
		o.traiterMessageApp(msg)
	}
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

	case strings.HasPrefix(msg, Update):
		msgApp := strings.TrimPrefix(msg, Update)
		o.surUpdateApp(msgApp)

	default:
		//affichage.AffichageI("app→ctrl", fmt.Sprintf("Filtre message vers controleur: %s", msg))
	}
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
			affichage.AffichageS("ctrl", fmt.Sprintf("[file] entrée SC autorisée : %s minimal", FormaterEstampille(hlg, site)))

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

// surUpdateApp traite une mise à jour de l'application.
// Enrichit le message avec les métadonnées de contrôle et le diffuse au réseau.
//
// Paramètre:
//   - msgApp: message applicatif (format libre, typiquement sérialisé)
func (o *Orchestrateur) surUpdateApp(msgApp string) {
	affichage.AffichageI("ctrl", "réception [UPDATE] de l'application")

	estampille := o.fileAttente.ObtenirHorloge()

	msgUpdate := FormaterMessage(
		"type", TypeUPDATE,
		"msg", msgApp, // n'a pas de préfixe "update:"
		"hlg", strconv.Itoa(estampille),
		"src", strconv.Itoa(o.siteID),
	)

	o.envoyerReseau(msgUpdate)
	affichage.AffichageI("ctrl", "diffusion [UPDATE]")
}

// surSnapshot traite une demande de snapshot de l'application.
// TODO: Implémenter l'algorithme de Chandy-Lamport avec horloges vectorielles.
func (o *Orchestrateur) surSnapshot() {
	affichage.AffichageI("app→ctrl", "[snapshot]")
}

// traiterMessageReseau traite les messages provenant du réseau.
// Filtre les messages émis par le site local et délègue le traitement
// selon le type de message (REQ, ACK, REL, UPDATE, MARKER).
func (o *Orchestrateur) traiterMessageReseau(m *Message) {
	srcSiteStr := m.TrouverValeur("src")
	if srcSiteStr == "" {
		return
	}

	srcSite, _ := strconv.Atoi(srcSiteStr)
	// On ignore les messages que l'on a sois même émis (ils ont fait le tour du réseau)
	if srcSite == o.siteID {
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

	case TypeMARKER:
		o.surMARKER(m, srcSite)
	}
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

// surUPDATE traite la réception d'une mise à jour de l'état répliqué.
// Extrait le message applicatif et le transmet à l'application locale.
func (o *Orchestrateur) surUPDATE(m *Message, srcSite int) {
	affichage.AffichageI("ctrl", fmt.Sprintf("réception [UPDATE] du site %d", srcSite))

	msgApp := m.TrouverValeur("msg")

	o.envoyerApp(msgApp) // ne contient pas le préfixe ":update"
	affichage.AffichageI("ctrl", fmt.Sprintf("envoi [UPDATE] du site %d vers l'app", srcSite))
	//affichage.AffichageI("ctrl→app", fmt.Sprintf("[UPDATE] site %d payload COUCOU=%s", srcSite, msgApp)) // TODO: remove debug
}

// surMARKER traite la réception d'un marqueur de snapshot.
// TODO: Implémenter l'algorithme de Chandy-Lamport.
func (o *Orchestrateur) surMARKER(m *Message, srcSite int) {
	snapshotID := m.TrouverValeur("snapshot")
	affichage.AffichageI("net→ctrl", fmt.Sprintf("[MARKER] site %d : snapshot=%s", srcSite, snapshotID))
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
	fmt.Println(msg)
}

// envoyerApp envoie un message à l'application locale via stdout.
// Dans l'architecture en tubes, stdout du contrôleur = stdin de l'application.
func (o *Orchestrateur) envoyerApp(msg string) {
	fmt.Println(msg)
}
