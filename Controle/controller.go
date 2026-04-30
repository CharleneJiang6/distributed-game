package main


import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Configuration

const (
	// Nombre total de sites du jeu
	N = 4
	defaultSiteId = 1
)

// Types d'entrée du tableau 

const (
	typeLiberation = "liberation"
	typeRequete    = "requete"
	typeAccuse     = "accuse"
)

type EntreeTab struct {
	typeMsg string 
	date    int    
}

// État global du contrôleur

var (
	siteId int

	h int = 0

	tab [N + 1]EntreeTab

	fieldsep  = "/"
	keyvalsep = "="
)

// Formatage des messages

func msgFormat(key string, val string) string {
	return fieldsep + keyvalsep + key + keyvalsep + val
}

// msgControle construit un message de contrôle complet.
func msgControle(typeMsg string, estampille int) string {
	return msgFormat("type", typeMsg) +
		msgFormat("hlg", strconv.Itoa(estampille)) +
		msgFormat("src", strconv.Itoa(siteId))
}

// réception des messages

func findval(msg string, key string) string {
	if len(msg) < 4 {
		return ""
	}
	sep := msg[0:1]
	tab_allkeyvals := strings.Split(msg[1:], sep)
	for _, keyval := range tab_allkeyvals {
		if len(keyval) < 2 {
			continue
		}
		equ := keyval[0:1]
		tabkeyval := strings.Split(keyval[1:], equ)
		if len(tabkeyval) >= 2 && tabkeyval[0] == key {
			return tabkeyval[1]
		}
	}
	return ""
}

// retourne true si le message provient d'un autre contrôleur
func estMsgControle(msg string) bool {
	return findval(msg, "type") != ""
}

// prend le maximum entre l'horloge locale et l'horloge reçue, puis incrémente de 1
func recaler(local, recu int) int {
	if local < recu {
		return recu + 1
	}
	return local + 1
}

// test de la requête la plus ancienne

func requeteLaPlusAncienne() bool {
	if tab[siteId].typeMsg != typeRequete {
		return false // je ne suis pas demandeur
	}
	maDate := tab[siteId].date

	for k := 1; k <= N; k++ {
		if k == siteId {
			continue
		}
		autreDate := tab[k].date
		if autreDate < maDate {
			return false
		}
		if autreDate == maDate && k < siteId {
			return false
		}
	}
	return true
}


func log(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "[S%d | h=%d] ", siteId, h)
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}


var stdout = bufio.NewWriter(os.Stdout)

func envoyer(msg string) {
	fmt.Fprintln(stdout, msg)
	stdout.Flush()
}

func diffuser(typeMsg string, estampille int) {
	msg := msgControle(typeMsg, estampille)
	log("DIFFUSE %s hlg=%d", typeMsg, estampille)
	envoyer(msg)
}

// demande de SC de l'application de base (message contient "demandeSC")
func surDemandeSC(appliMsg string) {
	h++
	tab[siteId] = EntreeTab{typeRequete, h}
	log("DEMANDE SC → requête hlg=%d dans Tabi[%d]", h, siteId)
	msg := msgControle(typeRequete, h) + msgFormat("msg", appliMsg)
	envoyer(msg)
}

//fin de SC de l'application de base (message contient "finSC")
func surFinSC(appliMsg string) {
	h++
	tab[siteId] = EntreeTab{typeLiberation, h}
	log("FIN SC → libération hlg=%d", h)
	diffuser(typeLiberation, h)
	envoyer(appliMsg)
}

// réception d'un message de type "requete" d'un site Sj
func surRequete(j int, hrecu int, msgOriginal string) {
	h = recaler(h, hrecu)
	tab[j] = EntreeTab{typeRequete, hrecu}
	log("REQUÊTE reçue de S%d hlg=%d → Tabi[%d]=%v", j, hrecu, j, tab[j])

	accuse := msgControle(typeAccuse, h) + msgFormat("dest", strconv.Itoa(j))
	envoyer(accuse)

	// Vérifier si ma propre requête peut maintenant être satisfaite
	if requeteLaPlusAncienne() {
		log("→ MA REQUÊTE EST LA PLUS ANCIENNE après réception requête S%d → débutSC", j)
		envoyer(msgFormat("debutSC", "true"))
	}
}

// réception d'un message de type "liberation" d'un site Sj
func surLiberation(j int, hrecu int) {
	h = recaler(h, hrecu)
	tab[j] = EntreeTab{typeLiberation, hrecu}
	log("LIBÉRATION reçue de S%d hlg=%d → Tabi[%d]=%v", j, hrecu, j, tab[j])

	if requeteLaPlusAncienne() {
		log("→ MA REQUÊTE EST LA PLUS ANCIENNE après libération S%d → débutSC", j)
		envoyer(msgFormat("debutSC", "true"))
	}
}

// réception d'un message de type "accuse" d'un site Sj
func surAccuse(j int, hrecu int) {
	h = recaler(h, hrecu)
	if tab[j].typeMsg != typeRequete {
		tab[j] = EntreeTab{typeAccuse, hrecu}
	}
	log("ACCUSÉ reçu de S%d hlg=%d → Tabi[%d]=%v", j, hrecu, j, tab[j])

	if requeteLaPlusAncienne() {
		log("→ MA REQUÊTE EST LA PLUS ANCIENNE après accusé S%d → débutSC", j)
		envoyer(msgFormat("debutSC", "true"))
	}
}

// Traitement d'un message de l'application de base

func traiterMsgAppli(msg string) {
	// demande/fin de SC
	if findval(msg, "demandeSC") != "" {
		surDemandeSC(msg)
		return
	}
	if findval(msg, "finSC") != "" {
		surFinSC(msg)
		return
	}

	h++
	log("MSG APPLI ordinaire → encapsule hlg=%d", h)
	envoyer(msgFormat("msg", msg) + msgFormat("hlg", strconv.Itoa(h)) + msgFormat("src", strconv.Itoa(siteId)))
}

// Traitement d'un message d'un autre contrôleur
func traiterMsgControle(msg string) {
	typeMsg := findval(msg, "type")
	sHlg := findval(msg, "hlg")
	sSrc := findval(msg, "src")

	if typeMsg == "" || sHlg == "" || sSrc == "" {
		log("MSG CONTRÔLE ignoré : %s", msg)
		return
	}

	hrecu, _ := strconv.Atoi(sHlg)
	srcId, _ := strconv.Atoi(sSrc)

	// message est destiné à un autre site
	sDest := findval(msg, "dest")
	if sDest != "" {
		destId, _ := strconv.Atoi(sDest)
		if destId != siteId {
			envoyer(msg)
			return
		}
	}

	switch typeMsg {
	case typeRequete:
		msgOriginal := findval(msg, "msg")
		surRequete(srcId, hrecu, msgOriginal)

		// Relayer le message appli encapsulé vers l'appli de base opposée si présent
		if msgOriginal != "" {
			envoyer(msgFormat("msg", msgOriginal))
		}

	case typeLiberation:
		surLiberation(srcId, hrecu)

	case typeAccuse:
		surAccuse(srcId, hrecu)

	default:
		log("TYPE NON RECONNU '%s'", typeMsg)
		envoyer(msg)
	}
}

// main

func main() {
	// Récupérer l'identifiant du site depuis SR05_SITE_ID ou par défaut (1)
	envId := os.Getenv("SR05_SITE_ID")
	if envId != "" {
		parsed, err := strconv.Atoi(envId)
		if err == nil && parsed >= 1 && parsed <= N {
			siteId = parsed
		} else {
			fmt.Fprintf(os.Stderr, "SR05_SITE_ID invalide ('%s'), utilisation de %d\n", envId, defaultSiteId)
			siteId = defaultSiteId
		}
	} else {
		siteId = defaultSiteId
	}

	// Initialisation du tableau : tous les sites sont en état "liberation, 0"
	for k := 1; k <= N; k++ {
		tab[k] = EntreeTab{typeLiberation, 0}
	}

	log("Démarré — N=%d sites, siteId=%d", N, siteId)

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		msg := scanner.Text()
		if msg == "" {
			continue
		}

		if estMsgControle(msg) {
			traiterMsgControle(msg)
		} else {
			traiterMsgAppli(msg)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Erreur lecture stdin : %v\n", err)
	}
}