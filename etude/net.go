package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

func main() {
	id := 0
	if len(os.Args) > 1 {
		id, _ = strconv.Atoi(os.Args[1])
	}
	idStr := strconv.Itoa(id)

	// Canal APP → SHELL : /tmp/pipe_controle_reseau  (écriture)
	appVersShell, err := os.OpenFile("/tmp/pipe_controle_reseau", os.O_WRONLY, 0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[%s] Impossible d'ouvrir pipe_controle_reseau: %v\n", idStr, err)
		os.Exit(1)
	}
	defer appVersShell.Close()

	// Canal SHELL → APP : /tmp/pipe_controle_reseau  (lecture)
	shellVersApp, err := os.OpenFile("/tmp/pipe_controle_reseau", os.O_RDWR, 0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[%s] Impossible d'ouvrir pipe_controle_reseau: %v\n", idStr, err)
		os.Exit(1)
	}
	defer shellVersApp.Close()

	in := make(chan string, 32)

	// Goroutine 1 : lecture réseau et CTL (stdin)
	go func() {
		r := bufio.NewReader(os.Stdin)
		for {
			s, err := r.ReadString('\n')
			if t := strings.TrimSpace(s); t != "" {
				in <- t
			}
			if err != nil {
				return
			}
		}
	}()

	// Goroutine 2 : lecture shell → app
	go func() {
		r := bufio.NewReader(shellVersApp)
		for {
			s, err := r.ReadString('\n')
			if t := strings.TrimSpace(s); t != "" {
				parts := strings.SplitN(t, ":", 2)
				if len(parts) == 2 && (parts[0] == idStr || parts[0] == "*") {
					in <- "SHELL:" + parts[1]
				}
			}
			if err != nil {
				return
			}
		}
	}()

	// Détection de panne du voisin
	var missedChecks int64
	const timeout = 3

	go func() {
		for {
			time.Sleep(1 * time.Second)
			fmt.Fprintln(os.Stdout, "NET:CHECK")
			if atomic.AddInt64(&missedChecks, 1) >= timeout {
				fmt.Fprintf(appVersShell, "SUPPRIMER %s -1 \n", idStr)
				atomic.StoreInt64(&missedChecks, 0)
			}
		}
	}()

	// Boucle principale
	for msg := range in {

		// Check absence de panne du voisin
		if msg == "NET:CHECK" {
			atomic.StoreInt64(&missedChecks, 0)
			continue
		}

		// Message applicatif réseau →  à CTL
		if strings.HasPrefix(msg, "NET:") {
			fmt.Fprintln(os.Stdout, msg[4:])
			continue
		}

		// Venant de CTL vers SHELL : PARTIR
		if strings.HasPrefix(msg, "CTL:PARTIR") {
			fmt.Fprintf(appVersShell, "SUPPRIMER %s %s \n", idStr, idStr)
			continue
		}

		// Venant de CTL vers SHELL : AJOUT
		if strings.HasPrefix(msg, "CTL:AJOUT") {
			fmt.Fprintf(appVersShell, "AJOUT %s %s \n", idStr, idStr)
			continue
		}

		// Venant du shell -> envoyer à CTL
		if strings.HasPrefix(msg, "SHELL:") {
			fmt.Fprintln(os.Stdout, msg[6:])
			continue
		}

		// Tout autre message CTL vers réseau
		if strings.HasPrefix(msg, "CTL:") {
			fmt.Fprintln(os.Stdout, "NET:"+msg[4:])
		}
	}
}
