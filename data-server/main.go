package main

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/not-nan/chat/common/chatty"
	"github.com/not-nan/chat/common/req"
	"github.com/not-nan/chat/common/util"

	"github.com/bluesky-social/indigo/atproto/crypto"
	atutil "github.com/bluesky-social/indigo/util"
	"github.com/gorilla/websocket"
)

type Server struct {
	client          *http.Client
	clientWebsocket *websocket.Conn
	clientWsMutex   sync.Mutex
	userKey         *crypto.PrivateKeyK256
	userDid         string

	userServer chatty.ChatServer
	authToken  string
	authTokens map[string]string
}

func newServer(did string, userkeyPath string) (*Server, error) {
	rkbytes, err := os.ReadFile(userkeyPath)
	if err != nil {
		return nil, err
	}
	rk, err := crypto.ParsePrivateBytesK256(rkbytes)
	if err != nil {
		return nil, err
	}

	pk, err := rk.PublicKey()
	if err != nil {
		return nil, err
	}
	log.Println("Public key:", pk.DIDKey())

	s := &Server{
		client:          atutil.RobustHTTPClient(),
		clientWebsocket: nil,
		userKey:         rk,
		userDid:         did,
	}
	return s, nil
}

func (s *Server) addRoutes() {
	http.HandleFunc("/ws", s.wsHandler)
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Allow all origins
	CheckOrigin: func(r *http.Request) bool { return true },
}

func closeWithErr(conn *websocket.Conn, msg string) {
	err := conn.WriteMessage(websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseUnsupportedData, msg))
	log.Println("write close:", err)
}

func (s *Server) wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}
	s.clientWebsocket = conn

	defer conn.Close()

	log.Println("Client connected")

	for {
		messageType, p, err := conn.ReadMessage()
		if err != nil {
			log.Println("Read error:", err)
			return
		}

		if messageType != websocket.TextMessage {
			s.clientWsMutex.Lock()
			closeWithErr(conn, "Message type not text")
			s.clientWsMutex.Unlock()
			return
		}

		msg, err := req.UnmarshalMessage(p)
		if err != nil {
			s.clientWsMutex.Lock()
			closeWithErr(conn, err.Error())
			s.clientWsMutex.Unlock()
			return
		}

		log.Printf("Received: %s", msg)

		switch m := msg.(type) {
		case req.JoinMessage:
			err = doJoin(m, s.userDid, s.client, s.userKey, s)
			if err != nil {
				log.Println("Join error", err.Error())
				s.clientWsMutex.Lock()
				closeWithErr(conn, err.Error())
				s.clientWsMutex.Unlock()
			}
		case req.ChatMessage:
			err = doSendChatMessage(m, s.client, s.userKey, s)

			log.Println("msg", m)

			if err != nil {
				log.Println("Error sending chat message:", err.Error())
				s.clientWsMutex.Lock()
				closeWithErr(conn, err.Error())
				s.clientWsMutex.Unlock()
			}
		case req.NewChatMessage:
			log.Println("rec chatmsg")
		default:
			s.clientWsMutex.Lock()
			closeWithErr(conn, "Unrecognized message type")
			s.clientWsMutex.Unlock()
			return
		}

		if err := s.writeToWebsocket(messageType, p); err != nil {
			log.Println("Write error:", err)
			s.clientWsMutex.Unlock()
			return
		}
	}
}

func doSendChatMessage(m req.ChatMessage, h *http.Client, k *crypto.PrivateKeyK256, s *Server) error {
	url := "http://localhost:9998/channels/" + strconv.Itoa(m.Channel) + "/messages"

	log.Println("url", url)

	headers := make(map[string]string)
	headers["X-Session-Token"] = s.authToken

	log.Println("==== headers:", headers)

	_, err := util.PostJson[req.SendMessage](h, url, headers, req.SendMessage{Content: m.Content})

	log.Println("POSTed")

	if err != nil {
		return err
	}

	log.Println("unmarshaling")
	return nil
}

func doJoin(m req.JoinMessage, did string, h *http.Client, k *crypto.PrivateKeyK256, s *Server) error {
	rbytes, err := util.PostJson[req.JoinRequest](h, "http://localhost:9998/request-join", nil, req.JoinRequest{Did: did})
	if err != nil {
		return err
	}

	joinR, err := util.JsonUnmarshal[req.JoinChallenge](rbytes)
	if err != nil {
		return err
	}

	sig, err := k.HashAndSign([]byte(did + joinR.Challenge))
	if err != nil {
		return err
	}

	sigb64 := base64.StdEncoding.EncodeToString(sig)
	log.Println(sigb64)

	sbyes, err := util.PostJson[req.JoinChallengeResponse](h, "http://localhost:9998/join", nil, req.JoinChallengeResponse{Did: did, Sig: sigb64})
	if err != nil {
		return err
	}

	jSuccess, err := util.JsonUnmarshal[req.JoinSuccess](sbyes)

	if err != nil {
		return err
	}

	s.authToken = jSuccess.AccessToken

	log.Println("received token:\"", jSuccess.AccessToken, "\"")

	setupWebSocket(s)

	return nil
}

func (s *Server) writeToWebsocket(msgType int, data []byte) error {
	s.clientWsMutex.Lock()
	err := s.clientWebsocket.WriteMessage(msgType, data)
	s.clientWsMutex.Unlock()

	return err
}

func setupWebSocket(s *Server) {
	c, _, err := websocket.DefaultDialer.Dial("ws://localhost:9998/ws", nil)
	if err != nil {
		log.Fatal("dial:", err)
	}
	//defer c.Close()

	done := make(chan struct{})

	msg := req.AuthRequest{
		BaseMessage: req.BaseMessage{"auth"},
		Token:       s.authToken,
	}

	msgJson, err := json.Marshal(msg)
	if err != nil {
		log.Fatal(err)
		return
	}

	err = c.WriteMessage(websocket.TextMessage, []byte(msgJson))

	if err != nil {
		log.Fatal("write:", err)
		return
	}

	go func() {
		defer close(done)
		for {
			log.Println("aaaaaaa")
			messageType, p, err := c.ReadMessage()
			if err != nil {
				log.Println("Read error:", err)
				return
			}

			if messageType != websocket.TextMessage {
				//closeWithErr(c, "Message type not text")
				return
			}

			msg, err := req.UnmarshalMessage(p)
			if err != nil {
				//closeWithErr(c, err.Error())
				return
			}

			log.Printf("Received: %s", msg)

			switch m := msg.(type) {
			case req.NewChatMessage:
				if m.Author.Did != s.userDid {
					if err := s.writeToWebsocket(messageType, p); err != nil {
						log.Println("Write error:", err)
						return
					}

					log.Println("[#"+m.Channel.Name+"]", "<"+m.Author.Handle+">", m.Content)
				}
			default:
				log.Println("Received unrecognized msg:", msg)
				//closeWithErr(c, "Unrecognized message type")
				return
			}

			/*if err := s.writeToWebsocket(messageType, p); err != nil {
				log.Println("Write error:", err)
				return
			}*/
		}
	}()
}

func main() {
	args := os.Args[1:]

	s, err := newServer(args[0], args[1])
	if err != nil {
		panic(err)
	}

	s.addRoutes()

	log.Println("Server starting on :" + args[2])
	log.Fatal(http.ListenAndServe(":"+args[2], nil))
}
