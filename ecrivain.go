package main

import (
	"fmt"
	"strconv"
	"time"
)

var fieldsep = "/"
var keyvalsep = "="

func msg_format(key string, val string) string {
	return fieldsep + keyvalsep + key + keyvalsep + val
}

func main() {

	var h int = 0

	for {
		h = h + 1

		fmt.Println(msg_format("msg", "valeuuuur") + msg_format("hlg", strconv.Itoa(h)))

		time.Sleep(time.Duration(2) * time.Second)
	}
}
