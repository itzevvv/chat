package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"

	"github.com/gorilla/websocket"
	"github.com/not-nan/chat/common/chatty"
	"github.com/not-nan/chat/common/util"

	"github.com/bluesky-social/indigo/atproto/crypto"
	atutil "github.com/bluesky-social/indigo/util"
	"github.com/mr-tron/base58"
	"github.com/not-nan/chat/common/identity"
	"github.com/not-nan/chat/common/req"
)

type Server struct {
	client          *http.Client
	unauthedSockets []*websocket.Conn
	authedSockets   map[string]*websocket.Conn

	chat       *chatty.ChatServer
	inServer   []string
	challenges map[string]string
	authTokens []string
}

func newServer() (*Server, error) {
	s := &Server{
		client:          atutil.RobustHTTPClient(),
		chat:            chatty.NewDemoServer(),
		inServer:        nil,
		challenges:      make(map[string]string),
		authTokens:      nil,
		unauthedSockets: []*websocket.Conn{},
		authedSockets:   make(map[string]*websocket.Conn),
	}
	return s, nil
}

func (s *Server) handleJoinRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		util.ReplyErrorJson(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.Header.Get("Content-Type") != "application/json" {
		util.ReplyErrorJson(w, "Expected application/json", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1048576) // 1MB

	var data req.JoinRequest
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	if data.Did == "" {
		util.ReplyErrorJson(w, "No did in join", http.StatusBadRequest)
		return
	}

	if slices.Contains(s.inServer, data.Did) {
		util.ReplyErrorJson(w, "User already in server", http.StatusConflict)
		return
	}

	challengeBytes := make([]byte, 32)
	rand.Read(challengeBytes)
	challenge := base64.StdEncoding.EncodeToString(challengeBytes)

	s.challenges[data.Did] = challenge

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(req.JoinChallenge{
		Challenge: challenge,
	})
}

func (s *Server) handleJoin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		util.ReplyErrorJson(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.Header.Get("Content-Type") != "application/json" {
		util.ReplyErrorJson(w, "Expected application/json", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1048576) // 1MB

	var data req.JoinChallengeResponse
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer delete(s.challenges, data.Did)

	ctx := context.Background()
	diddoc, err := identity.FetchDidDoc(ctx, nil, data.Did)
	if err != nil {
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	challenge, exists := s.challenges[data.Did]
	if !exists {
		util.ReplyErrorJson(w, "Join has not been initiated", http.StatusBadRequest)
		return
	}

	var keyb58 string
	for _, verification := range diddoc.VerificationMethods {
		if verification.Id == data.Did+"#chat" {
			keyb58 = verification.PublicKeyMultibase
			break
		}
	}

	if keyb58 == "" {
		util.ReplyErrorJson(w, "No public key found for chat", http.StatusBadRequest)
		return
	}

	keyBytes, err := base58.Decode(keyb58[1:])
	if err != nil {
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	key, err := crypto.ParsePublicBytesK256(keyBytes[2:])
	if err != nil {
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	sig, err := base64.StdEncoding.DecodeString(data.Sig)
	if err != nil {
		util.ReplyErrorJson(w, "Invalid base64 for signature", http.StatusBadRequest)
		return
	}

	err = key.HashAndVerify([]byte(data.Did+challenge), sig)
	if err != nil {
		util.ReplyErrorJson(w, "Invalid signature", http.StatusBadRequest)
		return
	}

	// gen jwt
	jwt, err := util.GenerateJWTForDid(data.Did)

	// change error
	if err != nil {
		util.ReplyErrorJson(w, "JWT token failed to generate", http.StatusBadRequest)
		log.Println("token gen error:", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(req.JoinSuccess{
		ChatServer:  *s.chat,
		AccessToken: jwt,
	})

	s.authTokens = append(s.authTokens, jwt)

	log.Println("user join request OK; generated access token")

	s.inServer = append(s.inServer, data.Did)
	log.Println("User", data.Did, "joined server")
	//s.client.
}

func (s *Server) handleChannels(w http.ResponseWriter, r *http.Request) {
	tErr := VerifyToken(s, r)

	// change status code?
	if tErr != nil {
		util.ReplyErrorJson(w, tErr.Error(), http.StatusBadRequest)
		return
	}

	//log.Println("channels")
	if r.Method != http.MethodPost {
		util.ReplyErrorJson(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.Header.Get("Content-Type") != "application/json" {
		util.ReplyErrorJson(w, "Expected application/json", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1048576) // 1MB

	//log.Println("pat:", r.Pattern)

	var data req.SendMessage
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		log.Println("decode fail", err.Error())
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	tokenClaims, err := util.ParseJWT(r.Header.Get("X-Session-Token"))

	if err != nil {
		log.Print("Failed parsing JWT:", err.Error())
		return
	}

	ctx := context.Background()
	diddoc, err := identity.FetchDidDoc(ctx, nil, tokenClaims.UserDid)
	if err != nil {
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	handle := strings.Split(diddoc.AlsoKnownAs[0], "/")

	log.Println("[#"+s.chat.Channels[0].Name+"]", "<"+handle[len(handle)-1]+">", data.Content)

	// TODO: verify socket connection token is actually in server,
	// rn we'd theoretically be broadcasting to all connected clients w/a valid token -
	// whether theyre in this server or not (assuming chat servers can be host to multiple servers, that is)
	for _, conn := range s.authedSockets {
		msg := req.NewChatMessage{
			BaseMessage: req.BaseMessage{"new_message"},

			Author: req.Author{
				Handle: handle[len(handle)-1],
				Did:    diddoc.Id,
			},
			Channel: s.chat.Channels[data.Channel],
			Content: data.Content,
		}

		msgJson, err := json.Marshal(msg)
		if err != nil {
			log.Fatal(err)
			return
		}

		err = conn.WriteMessage(websocket.TextMessage, []byte(msgJson))
		if err != nil {
			log.Fatal("write:", err)
			return
		}
	}
}

func VerifyToken(s *Server, r *http.Request) error {
	token := r.Header.Get("X-Session-Token")

	if token == "" {
		return errors.New("endpoint requires a valid X-Session-Token in header")
	}

	tokenValid := slices.Contains(s.authTokens, token)

	if !tokenValid {
		return errors.New("X-Session-Token is invalid")
	}

	return nil
}

func main() {
	s, err := newServer()
	if err != nil {
		panic(err)
	}

	SetupWebsockets(s)

	http.HandleFunc("/channels/", s.handleChannels)

	http.HandleFunc("/request-join", s.handleJoinRequest)
	http.HandleFunc("/join", s.handleJoin)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Println("dkjfgh")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("404 - Not Found"))
	})

	http.ListenAndServe(":9998", nil)
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Allow all origins
	CheckOrigin: func(r *http.Request) bool { return true },
}

func SetupWebsockets(s *Server) {
	http.HandleFunc("/ws", s.wsHandler)
}

func (s *Server) wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}

	if err := VerifyToken(s, r); err != nil {
		//util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		log.Println("Received unauthenticated socket connection attempt (should make this time out eventually!!)")
		s.unauthedSockets = append(s.unauthedSockets, conn)
	}

	//defer conn.Close()

	for {
		messageType, p, err := conn.ReadMessage()
		if err != nil {
			log.Println("Read error:", err)
			return
		}

		if messageType != websocket.TextMessage {
			closeWithErr(conn, "Message type not text")
			return
		}

		msg, err := req.UnmarshalMessage(p)
		if err != nil {
			closeWithErr(conn, err.Error())
			return
		}

		log.Printf("Received: %s", msg)

		switch m := msg.(type) {
		case req.AuthRequest:
			err = handleAuthReq(m, s.client, s, conn)
			if err != nil {
				log.Println("Auth fail:", err.Error())
				return
			}

		default:
			log.Println("Received unrecognized msg:", msg)
			//closeWithErr(conn, "Unrecognized message type")
			return
		}

		/*if err := conn.WriteMessage(messageType, p); err != nil {
			log.Println("Write error:", err)
			return
		}*/
	}
}

func closeWithErr(conn *websocket.Conn, msg string) {
	err := conn.WriteMessage(websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseUnsupportedData, msg))
	log.Println("write close:", err)
	conn.Close()
}

func handleAuthReq(m req.AuthRequest, h *http.Client, s *Server, conn *websocket.Conn) error {
	if !slices.Contains(s.authTokens, m.Token) {
		err := errors.New("token not valid")
		closeWithErr(conn, err.Error())
		return err
	}

	connIndex := slices.Index(s.unauthedSockets, conn)
	s.unauthedSockets = append(s.unauthedSockets[:connIndex], s.unauthedSockets[connIndex+1:]...)

	s.authedSockets[m.Token] = conn

	return nil
}
