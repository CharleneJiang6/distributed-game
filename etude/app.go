package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	f, _ := os.OpenFile("/tmp/pipe_controle_reseau", os.O_APPEND|os.O_WRONLY, 0644)

	id := 0
	if len(os.Args) > 1 {
		id, _ = strconv.Atoi(os.Args[1])
	}

	in := make(chan string)

	// lecture stdin
	go func() {
		r := bufio.NewReader(os.Stdin)
		for {
			s, err := r.ReadString('\n')
			if err != nil {
				close(in)
				return
			}
			in <- strings.TrimSpace(s)
		}
	}()

	timeout := 5
	count := 0

	// émission CHECK vers réseau
	go func() {
		for {
			fmt.Println("CHECK:")
			count++
			time.Sleep(1 * time.Second)
		}
	}()

	for msg := range in {
		if msg == "" {
			continue
		}

		// CHECK
		if strings.HasPrefix(msg, "CHECK:") {

			count = 0
			continue
		}

		// TIMEOUT
		if count > timeout {
			fmt.Printf("SUPPRIMER:%d\n", id)
			fmt.Fprintln(f, "SUPPRIMER:"+strconv.Itoa(id))

			count = 0
			continue
		}

		// AJOUT
		if strings.HasPrefix(msg, "AJOUT") {
			fmt.Printf("SHELL:AJOUT:%d\n", id)
			fmt.Fprintln(f, "AJOUT:"+strconv.Itoa(id))
			continue
		}

		// PARTIR
		if strings.HasPrefix(msg, "PARTIR") {
			fmt.Printf("SHELL:PARTIR:%d\n", id)
			fmt.Fprintln(f, "PARTIR:"+strconv.Itoa(id))
			return
		}

		// NORMAL
		fmt.Printf("NET:%d:%s\n", id, msg)
	}
	f.Close()
}
