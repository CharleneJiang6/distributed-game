package main
import (
	"fmt"
	"strconv"
	"strings"
)

var fieldsep = "/"
var keyvalsep = "="

func recaler(x, y int) int {
    if x < y {
        return y + 1
    }
    return x + 1
}
func msg_format(key string, val string) string {
	return fieldsep + keyvalsep + key + keyvalsep + val
}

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
	var h int = 0

	for {
		fmt.Scanln(&rcvmsg)
		s_hrcv := findval(rcvmsg, "hlg")
		if s_hrcv != "" {
			hrcv, _ := strconv.Atoi(s_hrcv)
			h = recaler(h, hrcv)
		} else {
			h = h+1
		}
		sndmsg := findval(rcvmsg, "msg")
		if sndmsg == "" {
		fmt.Println(msg_format("msg", rcvmsg) + msg_format("hlg", strconv.Itoa(h)))
		} else {
		fmt.Println(sndmsg)
		}
	}
}