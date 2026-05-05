package main

import (
	"fmt"
	"os"
	constante "sr05_projet/internal/constantes"
	"sr05_projet/internal/jeu"
	"sr05_projet/pkg/affichage"
	"strings"
	"time"
)


func attendre() {
	for i := 0; i < 10; i++ {
		os.Stderr.WriteString(".")
		time.Sleep(1 * time.Second)
	}
}

func main() {
	affichage.Init("entree_jeu")

	// Initialiser le moteur de jeu
	moteur := &jeu.MoteurJeu{}
	maCarte := constante.Camps
	mesJoueurs := constante.Joueurs

	moteur.Initialiser(maCarte, mesJoueurs, 1) // À adapter selon le joueur
	moteur.AfficherEtat()

	message := ""
	if len(os.Args) > 1 {
		message = os.Args[1]
	}

	inChan := make(chan string)

	// Goroutine pour lire depuis stdin
	go func() {
		msg := make([]byte, 1024)
		for {
			n, err := os.Stdin.Read(msg)
			if err != nil {
				close(inChan)
				return
			}
			if n > 0 {
				inChan <- string(msg[:n])
			}
		}
	}()

	delai := 50 * time.Millisecond
	timer := time.NewTimer(delai)
	defer timer.Stop()

	for {
		select {
		case <-timer.C:
			attendre()
			os.Stdout.WriteString(message + "\n")
			timer.Reset(delai)

		case input, ok := <-inChan:
			if !ok {
				return
			}
			input = strings.TrimSpace(input)
			if input != "" {
				affichage.AffichageI("entree_jeu", fmt.Sprintf("réception de %s", input))
				message = input
			}
		}
	}
}
