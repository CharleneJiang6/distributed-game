package affichage

import (
	"log"
	"os"
)

// Codes couleur ANSI
const (
	Rouge  = "\033[1;31m"
	Orange = "\033[1;33m"
	Cyan   = "\033[1;36m"
	Vert   = "\033[1;32m"
	Bleu   = "\033[1;34m"
	Raz    = "\033[0;00m"
)

var (
	stderr  = log.New(os.Stderr, "", 0)
	pid     = os.Getpid()
	appName string
)

// Init initialise le système d'affichage avec le nom de l'application
func Init(name string) {
	appName = name
}

// AffichageD affichage normal (debug)
func AffichageD(origine string, message string) {
	stderr.Printf(" + [%s %d] %-10.10s : %s\n", appName, pid, origine, message)
}

// AffichageW affichage warning (orange)
func AffichageW(origine string, message string) {
	stderr.Printf("%s * [%s %d] %-10.10s : %s%s\n",
		Orange, appName, pid, origine, message, Raz)
}

// AffichageE affichage erreur (rouge)
func AffichageE(origine string, message string) {
	stderr.Printf("%s ! [%s %d] %-10.10s : %s%s\n",
		Rouge, appName, pid, origine, message, Raz)
}

// AffichageS affichage succès (vert)
func AffichageS(origine string, message string) {
	stderr.Printf("%s ✓ [%s %d] %-10.10s : %s%s\n",
		Vert, appName, pid, origine, message, Raz)
}

// AffichageI affichage info (cyan)
func AffichageI(origine string, message string, args ...interface{}) {
	stderr.Printf("%s → [%s %d] %-10.10s : %s%s\n",
		Cyan, appName, pid, origine, message, Raz)
}

