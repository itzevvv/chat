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

	s, err := NewAccountServer(args[0])
	if err != nil {
		panic(err)
	}

	http.HandleFunc("/ws", s.wsHandler)

	http.HandleFunc("/servers/{server}/channels/{channel}/messages", s.HandleChannelMessages)
	http.HandleFunc("/sessions/create", s.HandleSessionCreate)

	log.Println("Server starting on :" + args[1])
	log.Fatal(http.ListenAndServe(":"+args[1], nil))
}
