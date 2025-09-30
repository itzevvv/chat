package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/itzevvv/chat/common/chatty"
	"github.com/itzevvv/chat/common/chatty/api"
	"github.com/itzevvv/chat/common/chatty/events"
	"github.com/itzevvv/chat/common/util"
)

//TODO:
//	Account Server tokens? Should/Could be short lived, have to be renewed every now and then

/* Verify user token exists
 * Verify channel exists
 * Verify token is for server the channel is in
 * Verify user has access to channel
 * Send CreateMessage event to connected websockets
 */
func (s *HostServer) ServersPostMessageNew(w http.ResponseWriter, req *http.Request) {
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

	chatServer := s.GetServerFromChannelId(postMessage.Channel)
	if chatServer == nil {
		util.ReplyErrorJson(w, "could not find server relatate to channel id "+postMessage.Channel, http.StatusBadRequest)
		return
	}

	chatUser := chatServer.GetUserByToken(userToken)
	if chatUser == nil {
		util.ReplyErrorJson(w, "invalid user token", http.StatusBadRequest)
		return
	}

	log.Println("Received message", postMessage.Message, "from", chatUser.Handle)

	// TODO: Verify user can send messages in channel

	uDidDoc, err := chatUser.GetUserDidDoc()
	if err != nil {
		log.Fatal(err)
		return
	}

	msg := events.MessageCreateEvent{
		SocketEvent: events.SocketEvent{Type: "MessageCreate"},

		ChatServerDid: chatServer.Did,
		Channel:       chatServer.Channels[postMessage.Channel].AsUserChannel(),
		Author: chatty.User{
			Did:    chatUser.Did,
			Handle: uDidDoc.AlsoKnownAs[0],
		},
		Content: postMessage.Message.Content,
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

func (s *HostServer) ServersPostMessage(w http.ResponseWriter, req *http.Request) {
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
