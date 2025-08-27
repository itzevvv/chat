package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/itzevvv/chat/common/chatty/api"
	"github.com/itzevvv/chat/common/chatty/events"
	"github.com/itzevvv/chat/common/util"
)

func closeWithErr(conn *websocket.Conn, msg string) {
	err := conn.WriteMessage(websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseUnsupportedData, msg))
	log.Println("write close:", err)
}

var socketUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Allow all origins
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (s *AccountServer) wsHandler(w http.ResponseWriter, r *http.Request) {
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

func (s *AccountServer) readSocket(conn *websocket.Conn) {
	defer func() {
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
			// handle client ping
		case events.PongEvent:
			// handle chat server pong
		case events.JoinEvent:
			// handle client server join attempt
			err := s.handleSocketJoinRequest(m, conn)
			if err != nil {
				log.Println("Auth fail:", err.Error())
			}
		case events.AuthEvent:
			// handle received auth
			err := s.handleSocketAuthRequest(m, conn)
			if err != nil {
				log.Println("Auth fail:", err.Error())
			}
			//conn.SetReadDeadline(time.Now().Add(time.Duration(30) * time.Second))
		case events.ReadyEvent:
			// handle received ready
			err := s.handleSocketReadyEvent(m)
			if err != nil {
				log.Println("Ready fail:", err.Error())
			}
		case events.MessageCreateEvent:
			// handle received message create
			err := s.handleSocketMessageCreateEvent(m)
			if err != nil {
				log.Println("Ready fail:", err.Error())
			}
		default:
			log.Println("Received unhandled message:", string(p))
		}
	}
}

func (s *AccountServer) handleSocketJoinRequest(join events.JoinEvent, conn *websocket.Conn) error {
	// POST to address
	if join.Invite == "" {
		return errors.New("invite cannot be empty")
	}

	// - check if we're already in server
	// - POST @ invite
	// - Store token
	// - Connect to server over websocket

	userData, ok := s.users[join.Did]
	if !ok {
		return errors.New("could not find user on Account Server")
	}

	// get user
	/*did := ""
	for uJwt, uConn := range s.userConnections {
		log.Print(uConn.RemoteAddr(), "==", conn.RemoteAddr())
		if uConn.RemoteAddr() == conn.RemoteAddr() {
			for uDid, uData := range s.users {
				for _, session := range uData.AccountSessions {
					if session.SessionToken == uJwt {
						did = uDid
						log.Print("user found:", uJwt)
						break
					}
				}
				if did != "" {
					break
				}
			}
			if did != "" {
				break
			}
		}
	}

	if did == "" {
		return errors.New("could not find user")
	}*/

	split := strings.Split(join.Invite, "/")
	invite := split[len(split)-1]
	timestamp := time.Now().Unix()
	timestampString := strconv.FormatInt(timestamp, 10)

	/*userData := UserAccountData{}

	for uDid, uData := range s.users {
		if uDid == did {
			userData = uData
			break
		}
	}

	if userData.UserAccount.Did == "" {
		return errors.New("could not find user")
	}*/

	sig, err := userData.Key.HashAndSign([]byte(invite + timestampString))
	if err != nil {
		return err
	}

	// Join {
	// 	"did": "did:xxx:yyyyy...yy",
	//	"timestamp": 18923732732, <--- unix timestamp
	// 	"auth": "hash(inviteCode)" <---- signed with priv key + timestamp + invite code
	// }

	// Auth is a string signed w/the DID's private key and
	// The Unix timestamp of the request. The unsigned
	// data is the invite code.

	signedAuthB64 := base64.StdEncoding.EncodeToString(sig)

	joinAttempt := api.JoinAttemptUseThisOne{
		Did:       userData.UserAccount.Did,
		Timestamp: timestampString,
		Signature: signedAuthB64,
	}

	log.Println(signedAuthB64)

	resp, err := util.PostJson(s.httpClient, join.Invite, make(map[string]string), joinAttempt)
	if err != nil {
		return err
	}

	// store JWT, connect via websocket to chat server
	// send server data to client

	serverData, err := util.JsonUnmarshal[api.JoinSuccess](resp)
	if err != nil {
		return err
	}

	serverConn, err := s.connectToHostServerWs(serverData.HostAddress, serverData.AccessToken)
	if err != nil {
		return err
	}

	serverCreateEvent := events.ServerCreateEvent{
		SocketEvent: events.SocketEvent{Type: "ServerCreate"},
		Server:      serverData.ChatServer,
	}

	eventJson, err := json.Marshal(serverCreateEvent)
	if err != nil {
		return err
	}

	log.Println("Received resp:", string(resp))

	_, ok = s.activeChatSessions[userData.UserAccount.Did]
	if !ok {
		s.activeChatSessions[userData.UserAccount.Did][serverCreateEvent.Server.Did] = ChatServerSession{
			Token: serverData.AccessToken,
			ChatData: ChatServer{
				Did:           serverCreateEvent.Server.Did,
				Address:       serverData.HostAddress,
				Channels:      serverCreateEvent.Server.Channels,
				UsersInServer: []string{userData.UserAccount.Did}, //todo: prolly remove
			},
			Socket: serverConn,
		}

		s.users[userData.UserAccount.Did].ServerTokens[serverCreateEvent.Server.Did] = serverData.AccessToken
	} else {
		// we already have a connection? when trying to join?
	}

	log.Println("+ Joined", serverCreateEvent.Server.Did)

	conn.WriteMessage(websocket.TextMessage, []byte(eventJson))

	return nil
}

func (s *AccountServer) connectToHostServerWs(hostServerAddress string, authToken string) (*websocket.Conn, error) {
	done := make(chan struct{})

	c, _, err := websocket.DefaultDialer.Dial("ws://"+hostServerAddress+"/ws", nil)
	if err != nil {
		log.Fatal("dial:", err)
	}

	// auth
	msg := events.AuthEvent{
		SocketEvent: events.SocketEvent{"Auth"},
		Token:       authToken,
	}

	msgJson, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}

	err = c.WriteMessage(websocket.TextMessage, []byte(msgJson))
	if err != nil {
		log.Fatal("write:", err)
		return nil, err
	}

	go func() {
		defer close(done)
		for {
			_, message, err := c.ReadMessage()
			if err != nil {
				log.Println("read:", err)
				return
			}

			log.Printf("received: %s", message)

			messageType, p, err := c.ReadMessage()
			if err != nil {
				log.Println("Read error:", err)
				//return
			}

			if messageType != websocket.TextMessage {
				log.Println("Received non-text message")
				//closeWithErr(c, "Message type not text")
				return
			}

			msg, err := events.UnmarshalSocketEvent(p)
			if err != nil {
				//closeWithErr(c, err.Error())
				return
			}

			//log.Printf("Received: %s", msg)

			switch m := msg.(type) {
			case events.MessageCreateEvent:
				err := s.handleSocketMessageCreateEvent(m)
				if err != nil {
					// write error
				}
			case events.ReadyEvent:

			default:
				log.Println("Received unrecognized msg:", msg)
				//closeWithErr(c, "Unrecognized message type")
				//return
			}
		}
	}()

	return c, nil
}

func (s *AccountServer) handleSocketAuthRequest(auth events.AuthEvent, conn *websocket.Conn) error {
	accountData, err := s.verifySessionToken(auth.Token)
	if err != nil {
		return err
	}

	sessions, ok := s.activeUserSessions[accountData.UserAccount.Did]
	if !ok {
		sessions = []AccountServerSession{}
	}

	sessions = append(sessions, AccountServerSession{
		Token:        auth.Token,
		FriendlyName: "default",
		Socket:       conn,
	})

	s.activeUserSessions[accountData.UserAccount.Did] = sessions

	// send "ready" to client, w/servers

	return nil
}

func (s *AccountServer) handleSocketReadyEvent(ready events.ReadyEvent) error {
	// store received server data
	return nil
}

func (s *AccountServer) handleSocketMessageCreateEvent(messageCreate events.MessageCreateEvent) error {
	// sync new message data with client
	log.Println("Received MESSAGE_CREATE:", messageCreate)

	msgJson, err := json.Marshal(messageCreate)
	if err != nil {
		log.Println(err)
		return err
	}

	for uDid, chatSessions := range s.activeChatSessions {
		_, ok := chatSessions[messageCreate.ChatServerDid]
		if ok {
			for _, accountSession := range s.activeUserSessions[uDid] {
				log.Println("sent MESSAGE_CREATE to account session", accountSession.FriendlyName, "for", uDid)
				accountSession.Socket.WriteMessage(websocket.TextMessage, []byte(msgJson))
			}
		}
	}
	return nil
}
