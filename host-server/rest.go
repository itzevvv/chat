package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/websocket"
	"github.com/not-nan/chat/common/chatty"
	"github.com/not-nan/chat/common/chatty/api"
	"github.com/not-nan/chat/common/chatty/events"
	"github.com/not-nan/chat/common/identity"
	"github.com/not-nan/chat/common/util"
)

func (s *HostServer) handleInvite(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		util.ReplyErrorJson(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if req.Header.Get("Content-Type") != "application/json" {
		util.ReplyErrorJson(w, "Expected application/json", http.StatusBadRequest)
		return
	}

	req.Body = http.MaxBytesReader(w, req.Body, 1048576) // 1MB

	var data api.JoinAttemptUseThisOne
	err := json.NewDecoder(req.Body).Decode(&data)
	if err != nil {
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	//data.Timestamp
	inviteId := req.PathValue("invite")
	valid := false
	foundChatServer := ChatServerInternal{}

	for _, serverInvite := range s.invites {
		if inviteId == serverInvite.Invite.InviteId {
			foundChatServer = *s.chatServers[serverInvite.ChatServerDid]
			valid = true
			break
		}
	}

	if !valid {
		util.ReplyErrorJson(w, "Invalid invite", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	diddoc, err := identity.FetchDidDoc(ctx, nil, data.Did)
	if err != nil {
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	pubKey, err := util.GetPublicKeyForDid(diddoc, data.Did)
	if err != nil {
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Println("TESTESTESTSETESTESTESTSETEST")

	log.Println("Received invite:", inviteId, "and", data.Timestamp, "|", data.Signature)

	sig, err := base64.StdEncoding.DecodeString(data.Signature)
	if err != nil {
		log.Println("invalid sig:", string(sig))
		util.ReplyErrorJson(w, "Invalid base64 for signature", http.StatusBadRequest)
		return
	}

	log.Println("Received invite:", inviteId, "and", data.Timestamp)

	err = pubKey.HashAndVerify([]byte(inviteId+data.Timestamp), sig)
	if err != nil {
		util.ReplyErrorJson(w, "Invalid signature", http.StatusBadRequest)
		return
	}

	// convert timestamp string from string to int
	timestampInt, err := strconv.ParseInt(data.Timestamp, 10, 64)
	if err != nil {
		util.ReplyErrorJson(w, "error converting timestamp from string to int", http.StatusBadRequest)
		return
	}

	timestamp := time.Unix(timestampInt, 0)
	timestampDiff := time.Since(timestamp).Seconds()

	if timestampDiff > 30 || timestampDiff < 0 {
		util.ReplyErrorJson(w, "timestamp not allowed", http.StatusBadRequest)
		return
	}

	jwt, err := util.GenerateJWTForDid(data.Did)
	if err != nil {
		util.ReplyErrorJson(w, "JWT failed to generate", http.StatusBadRequest)
		log.Println("token gen error:", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(api.JoinSuccess{
		HostAddress: s.address,
		AccessToken: jwt,
		ChatServer:  foundChatServer.AsUserChatServer(),
	})

	sessions := []UserSessionData{}
	userSession := UserSessionData{
		SessionToken: jwt,
		FriendlyName: "default",
	}

	sessions = append(sessions, userSession)

	s.chatServers[foundChatServer.Did].Users[data.Did] = ChatServerInternalUser{
		Did:          data.Did,
		Handle:       diddoc.AlsoKnownAs[0],
		UserSessions: sessions,
	}
}

//TODO:
//	Account Server tokens? Should/Could be short lived, have to be renewed every now and then

/* Verify user token exists
 * Verify channel exists
 * Verify token is for server the channel is in
 * Verify user has access to channel
 * Send CreateMessage event to connected websockets
 */
func (s *HostServer) handleChannelMessage(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		util.ReplyErrorJson(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if req.Header.Get("Content-Type") != "application/json" {
		util.ReplyErrorJson(w, "Expected application/json", http.StatusBadRequest)
		return
	}

	req.Body = http.MaxBytesReader(w, req.Body, 1048576) // 1MB

	userToken := req.Header.Get("X-Chatty-User-Session")

	if userToken == "" {
		util.ReplyErrorJson(w, "missing user token", http.StatusBadRequest)
		return
	}

	channelId := req.PathValue("channel")

	chatServer := s.GetServerFromChannelId(channelId)
	if chatServer == nil {
		util.ReplyErrorJson(w, "could not find server related to channel id "+channelId, http.StatusBadRequest)
		return
	}

	chatUser := chatServer.GetUserByToken(userToken)
	if chatUser == nil {
		util.ReplyErrorJson(w, "invalid user token", http.StatusBadRequest)
		return
	}

	bytes, err := io.ReadAll(req.Body)
	if err != nil {
		log.Println("err reading body:", err.Error())
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	message, err := util.JsonUnmarshal[chatty.Message]([]byte(bytes))
	if err != nil {
		log.Println("err decoding body:", err.Error())
		util.ReplyErrorJson(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Println("Received message", message, "from", chatUser.Handle)

	// TODO: Verify user can send messages in channel

	uDidDoc, err := chatUser.GetUserDidDoc()
	if err != nil {
		log.Fatal(err)
		return
	}
	msg := events.MessageCreateEvent{
		SocketEvent: events.SocketEvent{Type: "MessageCreate"},

		ChatServerDid: chatServer.Did,
		Channel:       chatServer.Channels[channelId].AsUserChannel(),
		Author: chatty.User{
			Did:    chatUser.Did,
			Handle: uDidDoc.AlsoKnownAs[0],
		},
		Content: message.Content,
	}

	msgJson, err := json.Marshal(msg)
	if err != nil {
		log.Fatal(err)
		return
	}

	//s.serverConnections

	log.Println("ok yay")
	for uJwt, socketConnection := range chatServer.UserConnections {
		chatUser := chatServer.GetUserByToken(uJwt)
		if chatUser != nil {
			log.Println("\t*", chatUser.Did)

			err = socketConnection.WriteMessage(websocket.TextMessage, []byte(msgJson))
			if err != nil {
				log.Fatal("write:", err)
				return
			}
		} else {
			log.Println("No user found ?!")
		}
	}
}

/*
	What we need to do:
		* Store account server websocket connection
		* Have some way of identifying account server address?
			* Something unique to identify account servers by at the least,
			  so we don't have multiple connections to the same AS
			* We only need to
*/
