package main

import (
	"fmt"
	"log/slog"
	"net/http"
)

func viewMsg(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	_, err := w.Write([]byte(msg))
	if err != nil {
		slog.Error("error writing", "err", err)
		return
	}

}

func send_message(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	params := r.URL.Query()
	message := params["msg"][0]
	sender := params["sender"][0]
	msg_final := fmt.Sprintf("sent by \"%s\"\nmsg: \"%s\"\n", sender, message)
	_, err := w.Write([]byte("sent\n"))
	if err != nil {
		slog.Error("error writing", "err", err)
		return
	}
	msg = msg_final
}
