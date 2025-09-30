package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

func main() {
	s, err := NewHostServer()
	if err != nil {
		panic(err)
	}

	http.HandleFunc("/ws", s.wsHandler)

	http.HandleFunc("/api/servers.postMessage", s.ServersPostMessage)

	http.HandleFunc("/channels/{channel}/messages", s.handleChannelMessage)

	http.HandleFunc("/invites/{invite}", s.handleInvite)

	//http.HandleFunc("/request-join", s.handleJoinRequest)
	//http.HandleFunc("/join", s.handleJoin)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Println("dkjfgh")
		//w.WriteHeader(http.StatusNotFound)
		//w.Write([]byte("404 - Not Found"))
	})

	// TEMP
	// create test chat server
	// create invite for test chat server

	createDemoChatServer(s)

	log.Println("Listening on port 9998")

	http.ListenAndServe(":9998", nil)
}

func createDemoChatServer(s *HostServer) {
	chatServer := &ChatServerInternal{
		Did:             "did:plc:0",
		Users:           make(map[string]ChatServerInternalUser),
		Channels:        make(map[string]*ChatServerInternalChannel),
		UserConnections: make(map[string]*websocket.Conn),
	}

	channel, err := chatServer.CreateChannel("general")
	if err != nil {
		log.Fatal("error creating channel:", err)
		return
	}

	log.Println("Created channel with ID", channel.Id)

	s.chatServers["did:plc:0"] = chatServer

	inv, err := s.CreateServerInviteForChannel(chatServer.Did, channel.Id)
	if err != nil {
		log.Fatal("error creating channel invite:", err)
		return
	}

	log.Println("Created invite http://"+s.address+"/invites/"+inv.InviteId, "for channel", inv.ChannelId)
}

func closeWithErr(conn *websocket.Conn, msg string) {
	err := conn.WriteMessage(websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseUnsupportedData, msg))
	log.Println("write close:", err)
	conn.Close()
}
