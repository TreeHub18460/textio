package main

import (
	"log"
	"net/http"
)

var msg string = ""
var mux = http.NewServeMux()

func main() {

	mux.HandleFunc("/send", send_message)
	mux.HandleFunc("/view", viewMsg)
	err := http.ListenAndServe(":2010", mux)
	log.Fatal(err)
}
