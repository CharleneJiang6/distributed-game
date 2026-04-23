//Activite 4
//Tom PERDEREAU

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
	if len(os.Args) > 1 {
		message = os.Args[1]
	}

	inChan := make(chan string)

	go func() {
		msg := make([]byte, 1024)
		for {
			n, err := os.Stdin.Read(msg)
			if err != nil {
				if err == io.EOF {
					close(inChan)
				}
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
				os.Stderr.WriteString("\nreception de " + input + "\n")
				message = input
			}
		}
	}
}
