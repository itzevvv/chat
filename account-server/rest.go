package main

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/not-nan/chat/common/chatty"
	"github.com/not-nan/chat/common/chatty/api"
	"github.com/not-nan/chat/common/util"
)

func (s *AccountServer) HandleChannelMessages(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		util.ReplyErrorJson(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if req.Header.Get("Content-Type") != "application/json" {
		util.ReplyErrorJson(w, "Expected application/json", http.StatusBadRequest)
		return
	}

	req.Body = http.MaxBytesReader(w, req.Body, 1048576) // 1MB

	token := req.Header.Get("X-Chatty-User-Session")

	if token == "" {
		util.ReplyErrorJson(w, "missing token", http.StatusBadRequest)
		return
	}

	did := ""
	//session := UserAccountData{}

	// Loop through accounts, and associated account tokens.
	// Try to get user DID from connection
	for uDid, sessions := range s.activeUserSessions {
		for _, session := range sessions {
			if session.Token == token {
				did = uDid
				break
			}
		}

		if did != "" {
			break
		}
	}

	if did == "" {
		util.ReplyErrorJson(w, "token not valid", http.StatusBadRequest)
		return
	}

	channelId := req.PathValue("channel")
	serverDid := req.PathValue("server")

	// attempt to get server by did
	server, ok := s.activeChatSessions[did][serverDid]

	if !ok {
		log.Println("BBBBBBBBBBBBBBBBBBBBB")
		util.ReplyErrorJson(w, "server not valid", http.StatusBadRequest)
		return
	}

	// attempt to get server jwt by did
	sToken, ok := s.users[did].ServerTokens[serverDid]

	if !ok {
		log.Println("AAAAAAAAAAAAAAAAA ")
		util.ReplyErrorJson(w, "server not valid", http.StatusBadRequest)
		return
	}

	channelValid := false
	for _, channel := range server.ChatData.Channels {
		if channel.Id == channelId {
			channelValid = true
			break
		}
	}

	if !channelValid {
		util.ReplyErrorJson(w, "channel not valid", http.StatusBadRequest)
		return
	}

	headers := make(map[string]string)

	headers["X-Chatty-User-Session"] = sToken

	bytes, err := io.ReadAll(req.Body)
	if err != nil {
		log.Println("err reading body:", err.Error())
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	data, err := util.JsonUnmarshal[chatty.Message](bytes) // json.NewDecoder(req.Body).Decode(&data)
	if err != nil {
		log.Println("WAFFLFLFLFLFFLFLFLFLFLFL")
		log.Println("decode fail", err.Error())
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	// send data to chat server
	bytes, err = util.PostJson(s.httpClient, "http://"+server.ChatData.Address+"/channels/"+channelId+"/messages", headers, data)
	if err != nil {
		log.Println("post fail", err.Error())
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
	}

	log.Println("received:", string(bytes[:]))
}

func (s *AccountServer) HandleSessionCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		util.ReplyErrorJson(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.Header.Get("Content-Type") != "application/json" {
		util.ReplyErrorJson(w, "Expected application/json", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1048576) // 1MB

	var session api.SessionLogin
	err := json.NewDecoder(r.Body).Decode(&session)
	if err != nil {
		log.Println("CJCJCJCJCJCJJIOCJIODFIOJVDFJIOVDFVDFJIOJIO")
		log.Println("decode fail", err.Error())
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	hash := ""

	// try to log in
	// TODO: better probably more secure method, this is just
	// to get a working build going
	for _, uAccount := range s.users {
		if uAccount.UserAccount.Handle == session.Handle {
			hash = uAccount.Hash
			break
		}
	}

	if hash == "" {
		util.ReplyErrorJson(w, "Handle or Password incorrect", http.StatusBadRequest)
		return
	}

	if base64.StdEncoding.EncodeToString([]byte(session.Password)) != hash {
		util.ReplyErrorJson(w, "Handle or Password incorrect", http.StatusBadRequest)
		return
	}

	jwt := ""

	for uDid, uAccount := range s.users {
		if uAccount.UserAccount.Handle == session.Handle {
			token, err := util.GenerateJWTForDid(uAccount.UserAccount.Did)
			if err != nil {
				util.ReplyErrorJson(w, "Could not generate jwt", http.StatusBadRequest)
				return
			}
			newSession := UserSessionData{
				SessionToken: token,
				FriendlyName: "Account @ " + strconv.FormatInt(time.Now().Unix(), 10),
			}
			uAccount.AccountSessions = append(uAccount.AccountSessions, newSession)
			s.users[uDid] = uAccount
			jwt = newSession.SessionToken
			break
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(api.SessionToken{
		Token: jwt,
	})
}
