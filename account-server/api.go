package main

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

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

	r.Body = http.MaxBytesReader(w, r.Body, 1048576) // 1MB

	var session api.SessionLogin
	err := json.NewDecoder(r.Body).Decode(&session)
	if err != nil {
		log.Println("decode fail", err.Error())
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	hash := ""

	// get did
	// pass to function
	//data.CheckIfAccountExistsWithPassword()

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
