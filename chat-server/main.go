package main

import (
	"log"
	"net/http"
	"encoding/json"
	"context"
	"crypto/rand"
	"encoding/base64"

	"github.com/not-nan/chat/common/util"

	"github.com/mr-tron/base58"
	"github.com/not-nan/chat/common/req"
	"github.com/not-nan/chat/common/identity"
	"github.com/bluesky-social/indigo/atproto/crypto"
)

type Server struct {
	inServer []string
	challenges map[string]string
}

func newServer() (*Server, error) {
	s := &Server{
		inServer: nil,
		challenges: make(map[string]string),
	}
	return s, nil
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

	var data req.Join
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	if data.Did == "" {
		util.ReplyErrorJson(w, "No did in join", http.StatusBadRequest)
		return
	}

	challengeBytes := make([]byte, 32)
	rand.Read(challengeBytes)
	challenge := base64.StdEncoding.EncodeToString(challengeBytes)

	s.challenges[data.Did] = challenge

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(req.JoinResponse{
		Challenge: challenge,
	})
}

func (s *Server) handleJoinConfirm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		util.ReplyErrorJson(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.Header.Get("Content-Type") != "application/json" {
		util.ReplyErrorJson(w, "Expected application/json", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1048576) // 1MB

	var data req.JoinConfirm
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
		if verification.Id == data.Did + "#chat" {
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

	err = key.HashAndVerify([]byte(data.Did + challenge), sig)
	if err != nil {
		util.ReplyErrorJson(w, "Invalid signature", http.StatusBadRequest)
		return
	}

	s.inServer = append(s.inServer, data.Did)
	log.Println("User", data.Did, "joined server")
}

func main() {
	s, err := newServer()
	if err != nil {
		panic(err)
	}

	http.HandleFunc("/join-confirm", s.handleJoinConfirm)
	http.HandleFunc("/join", s.handleJoin)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Println("dkjfgh")
  	w.WriteHeader(http.StatusNotFound)
  	w.Write([]byte("404 - Not Found"))
  })
	http.ListenAndServe(":9998", nil)
}
