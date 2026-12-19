package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
)

func viewMsg(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Access-Control-Allow-Origin", "*")
	for _, msgthing := range msg {
		_, err := w.Write([]byte(msgthing + "\n"))
		if err != nil {
			slog.Error("error writing", "err", err)
			return
		}
	}

}

func send_message(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	params := r.URL.Query()
	message := params["msg"][0]
	person, pass, ok1 := r.BasicAuth()
	var user usr
	var ok bool
	if user, ok = usrs[person]; !ok {
		log.Fatal("could not find user")
		return
	}
	pass = user.salt + pass
	passbytes := sha256.Sum256([]byte(pass))
	pass = hex.EncodeToString(passbytes[:])
	if user.pass != pass {
		fmt.Println("userpass: " + user.pass)
		fmt.Println("pass: " + pass)
	}
	if !ok1 || person != user.name || pass != user.pass {
		w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	msg = append(msg, fmt.Sprintf("sent by \"%s\"\nmsg: \"%s\"\n", person, message))
	_, err := w.Write([]byte("sent\n"))
	if err != nil {
		slog.Error("error writing", "err", err)
		return
	}
}

func remove_msg(w http.ResponseWriter, r *http.Request) {
	user, pass, ok := r.BasicAuth()
	pass = rootsaltstring + pass
	fmt.Println("pass with salt: " + pass)
	passbytes := sha256.Sum256([]byte(pass))
	pass = hex.EncodeToString(passbytes[:])
	fmt.Println("pass sha: " + pass)
	if !ok || user != "admin" || pass != password {
		w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	params := r.URL.Query()

	index, err := strconv.Atoi(params["index"][0])
	if err != nil {
		fmt.Println("not a number", err)
	}
	msg = slices.Delete(msg, index, index+1)
}
