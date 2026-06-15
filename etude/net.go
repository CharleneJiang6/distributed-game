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

	// État élection
	type EtatElection int
	const (
		NonDefini EtatElection = iota
		Candidat
		Elu
		Perdu
	)

	etatElection := NonDefini
	listeCandidats := []string{}

	// Canal APP → SHELL : /tmp/pipe_controle_reseau  (écriture)
	appVersShell, err := os.OpenFile("/tmp/pipe_controle_reseau", os.O_WRONLY, 0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[%s] Impossible d'ouvrir pipe_controle_reseau: %v\n", idStr, err)
		os.Exit(1)
	}
	defer appVersShell.Close()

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

	// Détection de panne du voisin
	var missedChecksCTL int64
	var missedChecksNET int64
	const timeout = 3

	go func() {
		for {
			time.Sleep(1 * time.Second)
			fmt.Fprintln(os.Stdout, "NET_CHECK")
			fmt.Fprintln(os.Stdout, "NET:CHECK")
			if atomic.AddInt64(&missedChecksCTL, 1) >= timeout {
				fmt.Fprintf(appVersShell, "SUPPRIMER %s %s\n", idStr, idStr)
			}
			if atomic.AddInt64(&missedChecksNET, 1) >= timeout {
				fmt.Fprintf(appVersShell, "SUPPRIMER %s -1 \n", idStr)
				atomic.StoreInt64(&missedChecksNET, 0)
			}
		}
	}()

	demajout := false
	ajout := false
	suppr := false
	data := ""

	// Boucle principale
	for msg := range in {
		// Messages venant du RÉSEAU (préfixe NET:)
		if strings.HasPrefix(msg, "NET:") {
			switch {
			case msg == "NET:CHECK":
				atomic.StoreInt64(&missedChecksNET, 0)

			case strings.HasPrefix(msg, "NET:DEMCHANGE_"):
				candidatID := msg[len("NET:DEMCHANGE_"):]
				switch etatElection {
				case NonDefini:
					etatElection = Perdu
					listeCandidats = []string{}
					fmt.Fprintf(os.Stdout, "NET:DEMCHANGE_%s\n", candidatID)

				case Candidat:
					if candidatID == idStr {
						// Notre message a fait le tour : liste complète
						min := idStr
						for _, c := range listeCandidats {
							if c < min {
								min = c
							}
						}
						if min == idStr {
							etatElection = Elu
							if demajout {
								fmt.Fprintln(os.Stdout, "NET_DEMAJOUTOK")
							} else if suppr {
								fmt.Fprintln(os.Stdout, "NET_DEMSUPPROK")
							} else {
								fmt.Fprintln(os.Stderr, "DEMCHANGE but not in add/remove process")
							}
						} else {
							etatElection = Perdu
							demajout = false
							suppr = false
							// faire une notif au ctl si possible
						}
					} else {
						// Nouveau candidat
						listeCandidats = append(listeCandidats, candidatID)
						fmt.Fprintf(os.Stdout, "NET:DEMCHANGE_%s", candidatID)
					}
				case Perdu, Elu:
					// Laisser passer
					fmt.Fprintf(os.Stdout, "NET:DEMCHANGE_%s", candidatID)
				}

			case strings.HasPrefix(msg, "NET:AJOUT_"):
				if !strings.HasSuffix(msg, idStr) {
					fmt.Fprintln(os.Stdout, msg)
					msg = msg[:strings.LastIndex(msg, "_")]
					fmt.Fprintln(os.Stdout, "NET_"+msg[4:]+"\n")
				}
				etatElection = NonDefini
				listeCandidats = []string{}

			case strings.HasPrefix(msg, "NET:INSER"):
				if !strings.HasSuffix(msg, idStr) {
					fmt.Fprintln(os.Stdout, msg)
				}
				msg = msg[:strings.LastIndex(msg, "_")]
				fmt.Fprintf(os.Stdout, "NET_"+msg[4:]+"\n")

			case strings.HasPrefix(msg, "NET:SUPPRIMER_"):
				if !strings.HasSuffix(msg, idStr) {
					fmt.Fprintln(os.Stdout, msg)
					msg = msg[:strings.LastIndex(msg, "_")]
					fmt.Fprintln(os.Stdout, "NET_"+msg[4:]+"\n")
				}
				etatElection = NonDefini
				listeCandidats = []string{}

			default:
				fmt.Fprintln(os.Stdout, msg[4:]+"\n")
			}
			continue
		}

		// Messages venant du CTL (préfixe CTL:)
		if strings.HasPrefix(msg, "CTL:") {
			switch {
			case msg == "CTL:CHECK":
				atomic.StoreInt64(&missedChecksCTL, 0)

			case msg == "CTL:DEMAJOUT":
				demajout = true

				// On se déclare candidat et on lance l'élection
				etatElection = Candidat
				listeCandidats = []string{idStr}
				fmt.Fprintf(os.Stdout, "NET:DEMCHANGE_%s\n", idStr)

			case strings.HasPrefix(msg, "CTL:AJOUT"):
				ajout = true

			case msg == "CTL:DEMSUPPR":
				suppr = true

				// On se déclare candidat et on lance l'élection
				etatElection = Candidat
				listeCandidats = []string{idStr}
				fmt.Fprintf(os.Stdout, "NET:DEMCHANGE_%s\n", idStr)

			case strings.HasPrefix(msg, "CTL:SUPPR"):
				if suppr {
					fmt.Fprintf(appVersShell, "SUPPRIMER %s %s\n", idStr, idStr)
				}

			case strings.HasPrefix(msg, "CTL:SNAPSHOTDONE"):
				if ajout {
					data = msg[len("CTL:SNAPSHOTDONE"):]
					fmt.Fprintf(appVersShell, "AJOUT %s %s\n", idStr, idStr)
				}

			default:
				fmt.Fprintln(os.Stdout, "NET:"+msg[4:]+"\n")
			}
			continue
		}

		// Messages venant du SHELL (préfixe SHELL:)
		if strings.HasPrefix(msg, "SHELL:") {
			switch {
			case strings.HasPrefix(msg, "SHELL:AJOUT_") && strings.HasSuffix(msg, "_OK"):
				trimmed := strings.TrimPrefix(msg, "SHELL:AJOUT_")
				newID := strings.TrimSuffix(trimmed, "_OK")
				fmt.Fprintf(os.Stdout, "NET:AJOUT_%s_%s\n", newID, idStr)
				fmt.Fprintf(os.Stdout, "NET_AJOUT_%s\n", newID)
				fmt.Fprintf(os.Stdout, "NET:INSER_%v_%s\n", data, newID)
				fmt.Fprintf(os.Stdout, "finSC\n")
				ajout = false

			case strings.HasPrefix(msg, "SHELL:SUPPRIMER_") && strings.HasSuffix(msg, "_OK"):
				trimmed := strings.TrimPrefix(msg, "SHELL:SUPPRIMER_")
				delID := strings.TrimSuffix(trimmed, "_OK")
				fmt.Fprintf(os.Stdout, "NET:SUPPRIMER_%s_%s\n", delID, idStr)
				fmt.Fprintf(os.Stdout, "NET_SUPPRIMER_%s\n", delID)
				fmt.Fprintf(os.Stdout, "finSC\n")
				suppr = false

			case strings.HasSuffix(msg, "_ERREUR"):
				if ajout || suppr {
					fmt.Fprintln(os.Stdout, "finSC")
					ajout = false
					suppr = false
				}
				fmt.Fprintln(os.Stderr, msg[6:])

			default:
				fmt.Fprintln(os.Stderr, msg[6:])
			}
			continue
		}
	}
}
