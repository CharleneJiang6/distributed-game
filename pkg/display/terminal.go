package display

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

// Init initialise le système d'display avec le nom de l'application
func Init(name string) {
	appName = name
}

// DisplayD display normal (debug)
func DisplayD(where string, what string) {
	stderr.Printf(" + [%s %d] %-10.10s : %s\n", appName, pid, where, what)
}

// DisplayW display warning (orange)
func DisplayW(where string, what string) {
	stderr.Printf("%s * [%s %d] %-10.10s : %s%s\n",
		Orange, appName, pid, where, what, Raz)
}

// DisplayE display erreur (rouge)
func DisplayE(where string, what string) {
	stderr.Printf("%s ! [%s %d] %-10.10s : %s%s\n",
		Rouge, appName, pid, where, what, Raz)
}

// DisplayS display succès (vert)
func DisplayS(where string, what string) {
	stderr.Printf("%s ✓ [%s %d] %-10.10s : %s%s\n",
		Vert, appName, pid, where, what, Raz)
}

// DisplayI display info (cyan)
func DisplayI(where string, what string) {
	stderr.Printf("%s → [%s %d] %-10.10s : %s%s\n",
		Cyan, appName, pid, where, what, Raz)
}
