package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/itzevvv/chat/account-server/data"
	"github.com/itzevvv/chat/common/chatty"
	"github.com/itzevvv/chat/common/chatty/api"
	"github.com/itzevvv/chat/common/util"
)

func (s *AccountServer) ServersPostMessage(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		util.ReplyErrorJson(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if req.Header.Get("Content-Type") != "application/json" {
		util.ReplyErrorJson(w, "Expected application/json", http.StatusBadRequest)
		return
	}

	token := req.Header.Get("X-Chatty-User-Session")

	if token == "" {
		util.ReplyErrorJson(w, "missing token", http.StatusBadRequest)
		return
	}

	if userDid, err := s.getUserDidFromUserToken(token); err == nil {
		bytes, err := io.ReadAll(req.Body)
		if err != nil {
			log.Println("err reading body:", err.Error())
			util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
			return
		}

		postMessage, err := util.JsonUnmarshal[api.PostMessage](bytes) // json.NewDecoder(req.Body).Decode(&data)
		if err != nil {
			log.Println("WAFFLFLFLFLFFLFLFLFLFLFL")
			log.Println("decode fail", err.Error())
			util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
			return
		}

		// attempt to get server by did
		server, ok := s.activeChatSessions[userDid][postMessage.Server]

		if !ok {
			util.ReplyErrorJson(w, "server not valid", http.StatusBadRequest)
			return
		}

		// attempt to get server jwt by did
		sToken, ok := s.users[userDid].ServerTokens[postMessage.Server]

		if !ok {
			log.Println("AAAAAAAAAAAAAAAAA ")
			util.ReplyErrorJson(w, "server not valid", http.StatusBadRequest)
			return
		}

		channelValid := false
		for _, channel := range server.ChatData.Channels {
			if channel.Id == postMessage.Channel {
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

		// send data to chat server
		bytes, err = util.PostJson(s.httpClient, "http://"+server.ChatData.Address+"/api/server.postMessage", headers, postMessage)
		if err != nil {
			log.Println("post fail", err.Error())
			util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		}

		log.Println("received:", string(bytes[:]))
	} else {
		util.ReplyErrorJson(w, "Token invalid", http.StatusBadRequest)
	}
}

func (s *AccountServer) SessionsCreateSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		util.ReplyErrorJson(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.Header.Get("Content-Type") != "application/json" {
		util.ReplyErrorJson(w, "Expected application/json", http.StatusBadRequest)
		return
	}

	log.Println("received:", r.Body)

	r.Body = http.MaxBytesReader(w, r.Body, 1048576) // 1MB

	var json_str string
	if err := json.NewDecoder(r.Body).Decode(&json_str); err != nil {
		log.Println("json decode err:", err)
		return
	}

	var session api.SessionLogin
	if err := json.Unmarshal([]byte(json_str), &session); err != nil {
		log.Println("decode fail", err.Error())
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	//hash := ""

	// get did
	// pass to function
	//data.CheckIfAccountExistsWithPassword()

	uDid, err := util.GetDidFromHandle(session.Handle)
	if err != nil {
		util.ReplyErrorJson(w, "Could not resolve handle", http.StatusBadRequest)
		return
	}

	if data.CheckIfAccountExistsWithPassword(uDid, session.Password) != nil {
		util.ReplyErrorJson(w, "Handle or Password incorrect", http.StatusBadRequest)
		return
	} else {
		log.Println("found acc")
	}

	uAccount, ok := s.users[uDid]
	log.Println("a", uAccount, "| b", ok)
	if !ok {
		log.Println("no user, creating session data")
		s.users[uDid] = UserAccountData{
			AccountSessions: make([]UserSessionData, 0),
			ServerTokens:    make(map[string]string),
			UserAccount: chatty.User{
				Handle: session.Handle,
				Did:    uDid,
			},
		}
	}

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

	jwt := newSession.SessionToken

	if jwt == "" {
		util.ReplyErrorJson(w, "Failed to generate jwt", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(api.SessionToken{
		Token: jwt,
	})
}
