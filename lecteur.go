package main

import (
	"fmt"
	"strings"
)

var fieldsep = "/"
var keyvalsep = "="



func findval(msg string, key string) string {
	if len(msg) < 4 {
		return ""
	}
	sep := msg[0:1]
	tab_allkeyvals := strings.Split(msg[1:], sep)
	for _, keyval := range tab_allkeyvals {
		equ := keyval[0:1]
		tabkeyval := strings.Split(keyval[1:], equ)
		if tabkeyval[0] == key {
			return tabkeyval[1]
		}
	}
	return ""
}

func main() {
	var rcvmsg string

	for {
		fmt.Scanln(&rcvmsg)
		fmt.Println("message reçu = ", rcvmsg)
		fmt.Println("nom reçu = ", findval(rcvmsg, "msg"))
		fmt.Println("horloge reçue = ", findval(rcvmsg, "hlg"))
	}

}
