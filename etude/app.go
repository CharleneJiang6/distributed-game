package main

import (
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

func attendre() {
	/*
		attend 10 secondes en affichant un point chaque seconde sur le flux d'erreur standard
	*/
	for i := 0; i < 2; i++ {
		time.Sleep(1 * time.Second)
	}

}

func main() {
	//gestion du message lors de l'appel du programme via le cmd
	id := 0
	message := ""

	if len(os.Args) > 1 {
		id, _ = strconv.Atoi(os.Args[1])
	}

	if len(os.Args) > 2 {
		message = os.Args[2]
	}

	os.Stderr.WriteString("programme lancé avec id " + strconv.Itoa(id) + " et message " + message + "\n")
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
			attendre()
			if admission && message == "admission accordée"+strconv.Itoa(id) {
				return
			}
			os.Stdout.WriteString(message + strconv.Itoa(id) + "\n")
			timer.Reset(delai)
		case input, ok := <-inChan:
			//gestion de la réception d'une entrée sur le channel
			if !ok {
				return
			}
			input = strings.TrimSpace(input) //suppression du saut de ligne et des espaces en début et fin de chaîne
			if input != "" {
				switch input[0:19] {
				case "demande d'admission":
					os.Stdout.WriteString("admission accordée" + string(input[len(input)-1]) + "\n")
				case "admission accordée":
					if string(input[len(input)-1]) == strconv.Itoa(id) {
						admission = true
						os.Stderr.WriteString("admission accordée reçue" + "\n")
					}
				default:
					os.Stderr.WriteString("commande inconnue reçue: " + input + "//" + input[0:19] + "\n")
				}
			}

		}

	}

}
