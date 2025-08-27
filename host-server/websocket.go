package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/itzevvv/chat/common/chatty/events"
)

var socketUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Allow all origins
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (s *HostServer) checkForTokenInHeader(r *http.Request) error {
	token := r.Header.Get("X-Session-Token")

	if token == "" {
		return errors.New("endpoint requires a valid X-Session-Token in header")
	}

	tokenValid := false
	for _, chatServerData := range s.chatServers {
		tokenValid = chatServerData.verifySessionToken(token) == nil

		if tokenValid {
			break
		}
	}

	if !tokenValid {
		return errors.New("X-Session-Token is invalid")
	}

	return nil
}

func (s *HostServer) wsHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Received websocket connection attempt from", r.RemoteAddr)
	conn, err := socketUpgrader.Upgrade(w, r, nil)

	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}
	//s.mutex.Lock()
	//defer s.mutex.Unlock()
	//s.unverifiedSockets = append(s.unverifiedSockets, conn)

	go s.readSocket(conn)
}

func (s *HostServer) readSocket(conn *websocket.Conn) {
	defer func() {
		log.Println("[[Host Server]] closing websocket")
		conn.Close()
	}()

	//conn.SetReadDeadline(time.Now().Add(time.Duration(30) * time.Second))
	// TODO: time out socket connection if its gone too long without authenticating

	for {
		messageType, p, err := conn.ReadMessage()
		if err != nil {
			log.Println("Read error:", err)
			return
		}

		if messageType != websocket.TextMessage {
			//s.clientWsMutex.Lock()
			closeWithErr(conn, "Message type not text")
			//s.clientWsMutex.Unlock()
			return
		}

		msg, err := events.UnmarshalSocketEvent(p)
		if err != nil {
			//s.clientWsMutex.Lock()
			closeWithErr(conn, err.Error())
			//s.clientWsMutex.Unlock()
			return
		}

		log.Printf("Received: %s", msg)

		switch m := msg.(type) {
		case events.PingEvent:
			// handle account server ping
		case events.AuthEvent:
			// handle received auth
			err := s.handleSocketAuthRequest(m, conn)
			if err != nil {
				log.Println("Auth fail:", err.Error())
			}
			//conn.SetReadDeadline(time.Now().Add(time.Duration(30) * time.Second))
			/*case events.MessageCreateEvent:
			// handle received message create
			err := s.handleSocketMessageCreateEvent(m)
			if err != nil {
				log.Println("Ready fail:", err.Error())
			}
			*/
		default:
			log.Println("Received unhandled message:", string(p))
		}
	}
}

func (s *HostServer) handleSocketAuthRequest(auth events.AuthEvent, conn *websocket.Conn) error {
	var chatServer *ChatServerInternal

	for _, serverData := range s.chatServers {
		if serverData.verifySessionToken(auth.Token) == nil {
			chatServer = serverData
			break
		}
	}

	if chatServer == nil {
		return errors.New("authentication token is invalid")
	}

	// register the websocket connection to the chat server
	_, ok := chatServer.UserConnections[auth.Token]
	if !ok {
		chatServer.UserConnections[auth.Token] = conn
	}

	// send "ready" to client, w/servers

	return nil
}

/*func handleAuthEvent(m events.AuthEvent, h *http.Client, s *HostServer, conn *websocket.Conn) error {
	if !slices.Contains(s.authTokens, m.Token) {
		err := errors.New("token not valid")
		closeWithErr(conn, err.Error())
		return err
	}

	connIndex := slices.Index(s.unauthedSockets, conn)
	s.unauthedSockets = append(s.unauthedSockets[:connIndex], s.unauthedSockets[connIndex+1:]...)

	s.authedSockets[m.Token] = conn

	return nil
}*/
