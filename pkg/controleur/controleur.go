package controleur

import (
	"bufio"
	"fmt"
	"os"
	"sr05_projet/pkg/affichage"
	"sr05_projet/pkg/controleur/distribue"
	"strconv"
)

// region Structures et constructeurs

// Controleur orchestre la réception et l'envoi de messages
type Controleur struct {
	Config     *Config
	SiteID     int
	Estampille *distribue.Estampille
	File       *distribue.File
	Snapshot   *distribue.Snapshot
}

// NewControleur crée une nouvelle instance du contrôleur
func NewControleur(config *Config) *Controleur {
	c := &Controleur{
		Config:     config,
		SiteID:     config.SiteID,
		Estampille: distribue.NewEstampille(),
		File:       distribue.NewFile(),
		Snapshot:   distribue.NewSnapshot(),
	}

	// Initialiser la file : tous les sites en état "liberation, 0"
	for k := 1; k <= NombreSites; k++ {
		c.File.AjouterEntree(k, TypeLiberation, 0)
	}

	return c
}

// endregion

// region Utilitaires et logging

// Journaliser affiche un log avec contexte
func (c *Controleur) Journaliser(format string, args ...interface{}) {
	affichage.AffichageI("controleur", fmt.Sprintf("[S%d | h=%d] ", c.SiteID, c.Estampille.GetValeur())+format, args...)
}

// Envoyer écrit un message sur stdout
func (c *Controleur) Envoyer(msg string) {
	stdout := bufio.NewWriter(os.Stdout)
	fmt.Fprintln(stdout, msg)
	stdout.Flush()
}

// Diffuser envoie un message de contrôle
func (c *Controleur) Diffuser(typeMsg string, horloge int) {
	msg := EncoderMessageControle(c.SiteID, typeMsg, horloge)
	c.Journaliser("DIFFUSE %s hlg=%d", typeMsg, horloge)
	c.Envoyer(msg)
}

// endregion

// region Gestion des snapshots

// CapturerEtatLocal construit l'état local courant du contrôleur.
func (c *Controleur) CapturerEtatLocal() *distribue.EtatLocalSnapshot {
	return &distribue.EtatLocalSnapshot{
		SiteID:     c.SiteID,
		Estampille: c.Estampille.GetValeur(),
		File:       c.File.CopierEntrees(),
	}
}

// DemarrerSnapshot déclenche un snapshot depuis ce site.
func (c *Controleur) DemarrerSnapshot() {
	c.Estampille.Incrementer()

	snapshotID := c.Estampille.GetValeur()
	c.Snapshot.Demarrer(snapshotID, c.CapturerEtatLocal())

	c.Journaliser("SNAPSHOT démarré id=%d", snapshotID)

	msg := EncoderMessageControle(c.SiteID, TypeMarker, c.Estampille.GetValeur())
	msg += FormatKeyVal(SeparateurChamps, "sid", strconv.Itoa(snapshotID))
	c.Envoyer(msg)
}

// SurMarker traite la réception d'un marker de snapshot.
func (c *Controleur) SurMarker(srcID int, hrecu int, snapshotID int) {
	c.Estampille.Recaler(hrecu)

	if !c.Snapshot.EnCours {
		c.Snapshot.Demarrer(snapshotID, c.CapturerEtatLocal())
		c.Journaliser("SNAPSHOT reçu/démarré id=%d depuis S%d", snapshotID, srcID)

		msg := EncoderMessageControle(c.SiteID, TypeMarker, c.Estampille.GetValeur())
		msg += FormatKeyVal(SeparateurChamps, "sid", strconv.Itoa(snapshotID))
		c.Envoyer(msg)
	}

	c.Snapshot.RecevoirMarker(srcID)
	c.Journaliser("MARKER reçu de S%d pour snapshot id=%d", srcID, snapshotID)

	if c.Snapshot.EstTermine(c.SiteID, NombreSites) {
		c.Journaliser("SNAPSHOT terminé id=%d état=%+v canaux=%+v",
			c.Snapshot.ID,
			c.Snapshot.EtatLocal,
			c.Snapshot.MessagesCanaux,
		)
		c.Snapshot.Terminer()
	}
}

// endregion

// region Gestion de la section critique

// SurDemandeSC traite une demande de section critique
func (c *Controleur) SurDemandeSC(appliMsg string) {
	c.Estampille.Incrementer()
	c.File.AjouterEntree(c.SiteID, TypeRequete, c.Estampille.GetValeur())
	c.Journaliser("DEMANDE SC → requête hlg=%d dans File[%d]", c.Estampille.GetValeur(), c.SiteID)
	msg := EncoderMessageControle(c.SiteID, TypeRequete, c.Estampille.GetValeur())
	msg += FormatKeyVal(SeparateurChamps, "msg", appliMsg)
	c.Envoyer(msg)
}

// SurFinSC traite une fin de section critique
func (c *Controleur) SurFinSC(appliMsg string) {
	c.Estampille.Incrementer()
	c.File.AjouterEntree(c.SiteID, TypeLiberation, c.Estampille.GetValeur())
	c.Journaliser("FIN SC → libération hlg=%d", c.Estampille.GetValeur())
	c.Diffuser(TypeLiberation, c.Estampille.GetValeur())
	c.Envoyer(appliMsg)
}

// endregion

// region Logique de file d'attente

// EstLaPlusAncienne vérifie si ma requête est la plus ancienne
func (c *Controleur) EstLaPlusAncienne() bool {
	return c.File.EstLaPlusAncienne(c.SiteID, NombreSites)
}

// endregion

// region Gestion des messages reçus

// SurRequete traite la réception d'une requête
func (c *Controleur) SurRequete(j int, hrecu int, msgOriginal string) {
	c.Estampille.Recaler(hrecu)
	c.File.AjouterEntree(j, TypeRequete, hrecu)
	entree := c.File.GetEntree(j)
	c.Journaliser("REQUÊTE reçue de S%d hlg=%d → File[%d]=%v", j, hrecu, j, entree)

	msg := EncoderMessageControle(c.SiteID, TypeAccuse, c.Estampille.GetValeur())
	msg += FormatKeyVal(SeparateurChamps, "dest", strconv.Itoa(j))
	c.Envoyer(msg)

	if c.EstLaPlusAncienne() {
		c.Journaliser("→ MA REQUÊTE EST LA PLUS ANCIENNE après réception requête S%d → débutSC", j)
		c.Envoyer(FormatKeyVal(SeparateurChamps, "debutSC", "true"))
	}
}

// SurLiberation traite la réception d'une libération
func (c *Controleur) SurLiberation(j int, hrecu int) {
	c.Estampille.Recaler(hrecu)
	c.File.AjouterEntree(j, TypeLiberation, hrecu)
	entree := c.File.GetEntree(j)
	c.Journaliser("LIBÉRATION reçue de S%d hlg=%d → File[%d]=%v", j, hrecu, j, entree)

	if c.EstLaPlusAncienne() {
		c.Journaliser("→ MA REQUÊTE EST LA PLUS ANCIENNE après libération S%d → débutSC", j)
		c.Envoyer(FormatKeyVal(SeparateurChamps, "debutSC", "true"))
	}
}

// SurAccuse traite la réception d'un accusé
func (c *Controleur) SurAccuse(j int, hrecu int) {
	c.Estampille.Recaler(hrecu)
	entreeExistante := c.File.GetEntree(j)
	if entreeExistante == nil || entreeExistante.TypeMsg != TypeRequete {
		c.File.AjouterEntree(j, TypeAccuse, hrecu)
	}
	entree := c.File.GetEntree(j)
	c.Journaliser("ACCUSÉ reçu de S%d hlg=%d → File[%d]=%v", j, hrecu, j, entree)

	if c.EstLaPlusAncienne() {
		c.Journaliser("→ MA REQUÊTE EST LA PLUS ANCIENNE après accusé S%d → débutSC", j)
		c.Envoyer(FormatKeyVal(SeparateurChamps, "debutSC", "true"))
	}
}

// endregion

// region Traitement des messages

// TraiterMsgAppli traite un message de l'application
func (c *Controleur) TraiterMsgAppli(msg string) {
	m := ParseMessage(msg)

	if m.TrouverValeur("demandeSC") != "" {
		c.SurDemandeSC(msg)
		return
	}
	if m.TrouverValeur("finSC") != "" {
		c.SurFinSC(msg)
		return
	}

	if m.TrouverValeur("snapshot") != "" {
		c.DemarrerSnapshot()
		return
	}

	c.Estampille.Incrementer()
	c.Journaliser("MSG APPLI ordinaire → encapsule hlg=%d", c.Estampille.GetValeur())
	msgEncapsule := FormatKeyVal(SeparateurChamps, "msg", msg)
	msgEncapsule += FormatKeyVal(SeparateurChamps, "hlg", strconv.Itoa(c.Estampille.GetValeur()))
	msgEncapsule += FormatKeyVal(SeparateurChamps, "src", strconv.Itoa(c.SiteID))
	c.Envoyer(msgEncapsule)
}

// TraiterMsgControle traite un message de contrôle
func (c *Controleur) TraiterMsgControle(msg string) {
	m := ParseMessage(msg)
	typeMsg := m.TrouverValeur("type")
	sHlg := m.TrouverValeur("hlg")
	sSrc := m.TrouverValeur("src")

	if typeMsg == "" || sHlg == "" || sSrc == "" {
		c.Journaliser("MSG CONTRÔLE ignoré : %s", msg)
		return
	}

	hrecu, _ := strconv.Atoi(sHlg)
	srcID, _ := strconv.Atoi(sSrc)

	sDest := m.TrouverValeur("dest")
	if sDest != "" {
		destID, _ := strconv.Atoi(sDest)
		if destID != c.SiteID {
			c.Envoyer(msg)
			return
		}
	}

	switch typeMsg {
	case TypeRequete:
		msgOriginal := m.TrouverValeur("msg")
		c.SurRequete(srcID, hrecu, msgOriginal)

		if msgOriginal != "" {
			c.Envoyer(FormatKeyVal(SeparateurChamps, "msg", msgOriginal))
		}

	case TypeLiberation:
		c.SurLiberation(srcID, hrecu)

	case TypeAccuse:
		c.SurAccuse(srcID, hrecu)

	case TypeMarker:
		sSnapshotID := m.TrouverValeur("sid")
		snapshotID, _ := strconv.Atoi(sSnapshotID)
		c.SurMarker(srcID, hrecu, snapshotID)

	default:
		c.Journaliser("TYPE NON RECONNU '%s'", typeMsg)
		c.Envoyer(msg)
	}
}

// endregion

// region Boucle principale

// Demarrer lance la boucle principale du contrôleur
func (c *Controleur) Demarrer() {
	affichage.AffichageI("controleur", fmt.Sprintf("Démarré — N=%d sites, siteId=%d", NombreSites, c.SiteID))

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		msgLu := scanner.Text()
		if msgLu == "" {
			continue
		}

		m := ParseMessage(msgLu)
		if m.EstMessageControle() {
			c.TraiterMsgControle(msgLu)
		} else {
			c.TraiterMsgAppli(msgLu)
		}
	}

	if err := scanner.Err(); err != nil {
		affichage.AffichageE("controleur", fmt.Sprintf("Erreur lecture stdin : %v", err))
	}
}

// endregion
