package main

import (
	"io"
	"os"
	"strings"
	"time"
)

func attendre() {
	/*
		attend 10 secondes en affichant un point chaque seconde sur le flux d'erreur standard
	*/
	for i := 0; i < 10; i++ {
		os.Stderr.WriteString(".")
		time.Sleep(1 * time.Second)
	}

}

func main() {
	message := ""
	//gestion du message lors de l'appel du programme via le cmd
	if len(os.Args) > 1 {
		message = os.Args[1]
	}

	//création du channel de réception
	inChan := make(chan string)

	go func() {
		msg := make([]byte, 1024)
		for {
			//lecture de l'entrée standard
			n, err := os.Stdin.Read(msg)

			//gestion des erreurs de lecture
			if err != nil {
				if err == io.EOF {
					//fermeture du channel si la fin de l'entrée standard est atteinte 'Ctrl+C'
					close(inChan)
				}
				return
			}
			//envoi du message lu sur le channel
			if n > 0 {
				inChan <- string(msg[:n])
			}
		}
	}() //lancement de la lambda fonction dans une goroutine

	delai := 50 * time.Millisecond
	timer := time.NewTimer(delai)

	defer timer.Stop() //fermeture du timer à la fin de la fonction
	admission := false
	for {
		//attente d'un tick ou d'une entrée utilisateur sur les channels correspondants
		select {
		case <-timer.C:
			//affichage du message toutes les secondes
			//attendre()
			if admission && message == "demande d'admission" {
				return
			}
			os.Stdout.WriteString(message + "\n")
			timer.Reset(delai)
		case input, ok := <-inChan:
			//gestion de la réception d'une entrée sur le channel
			if !ok {
				return
			}
			input = strings.TrimSpace(input) //suppression du saut de ligne et des espaces en début et fin de chaîne
			if input != "" {
				switch input {
				case "demande d'admission":
					os.Stdout.WriteString("admission accordée\n")
				case "admission accordée":
					admission = true
					os.Stderr.WriteString("admission accordée reçue\n")
				default:
					os.Stdout.WriteString("commande inconnue\n")
				}
			}

		}

	}

}
