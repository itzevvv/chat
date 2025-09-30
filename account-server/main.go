package main

import (
	"log"
	"net/http"
	"os"
)

// TODO: At some point, this needs to be made to support
// multiple accounts, without specifically specifying them.
func main() {
	args := os.Args[1:]

	s, err := NewAccountServer()
	if err != nil {
		panic(err)
	}

	http.HandleFunc("/api/createWebsocket", s.wsHandler)

	http.HandleFunc("/api/servers.postMessage", s.ServersPostMessage)
	http.HandleFunc("/api/sessions.createSession", s.SessionsCreateSession)

	log.Println("Server starting on :" + args[0])
	log.Fatal(http.ListenAndServe(":"+args[0], nil))
}
