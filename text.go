package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

var password string

var rootsaltstring string
var msg = []string{}
var mux = http.NewServeMux()

func main() {
	fmt.Println("Enter a password")
	reader := bufio.NewReader(os.Stdin)
	password, _ = reader.ReadString('\n')
	password = strings.TrimSpace(password)
	rootsalt, err1 := makeSalt(16)
	if err1 != nil {
		fmt.Println(err1)
		return
	}
	rootsaltstring = base64.StdEncoding.EncodeToString(rootsalt)
	password = rootsaltstring + password
	fmt.Println("password new: " + password)
	mux.HandleFunc("/send", send_message)
	mux.HandleFunc("/view", viewMsg)
	mux.HandleFunc("/rm", remove_msg)
	err := http.ListenAndServe(":2010", mux)
	log.Fatal(err)
}
