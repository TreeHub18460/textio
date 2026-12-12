package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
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
	errthing := new_usr("Sean", "Hi")
	if errthing != nil {
		fmt.Println(errthing)
		return
	}
	fmt.Println(usrs["Sean"].name)
	fmt.Println(usrs["Sean"].pass)
	fmt.Println(usrs["Sean"].salt)
	errthing1 := new_usr("Sean", "Hi")
	if errthing1 != nil {
		fmt.Println(errthing1)
		return
	}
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
	passwordBytes := sha256.Sum256([]byte(password))
	fmt.Println("password with salt: " + password)
	password = hex.EncodeToString(passwordBytes[:])
	fmt.Println("password with sha: " + password)
	mux.HandleFunc("/send", send_message)
	mux.HandleFunc("/view", viewMsg)
	mux.HandleFunc("/rm", remove_msg)
	err := http.ListenAndServe(":2010", mux)
	log.Fatal(err)
}
