package main

import (
	"errors"
	"net/http"

	atutil "github.com/bluesky-social/indigo/util"
	"github.com/gorilla/websocket"
)

type HostServerInvite struct {
	ChatServerDid string
	Invite        ChatServerInvite
}

type UserConnection struct {
	Token            string
	SocketConnection *websocket.Conn
}

// TODO: tie account server connection TO THE SERVERS
// related to the chat server JWTs
type HostServer struct {
	httpClient *http.Client

	invites     map[string]HostServerInvite
	chatServers map[string]*ChatServerInternal
	address     string
}

func NewHostServer() (*HostServer, error) {
	s := &HostServer{
		httpClient:  atutil.RobustHTTPClient(),
		chatServers: make(map[string]*ChatServerInternal),
		invites:     make(map[string]HostServerInvite),
		address:     "127.0.0.1:9998",
	}

	return s, nil
}

func (s *HostServer) GetChannel(channelId string) *ChatServerInternalChannel {
	for _, serverObject := range s.chatServers {
		if serverObject.Channels[channelId] != nil {
			return serverObject.Channels[channelId]
		}
	}

	return nil
}

func (s *HostServer) GetServerFromChannelId(channelId string) *ChatServerInternal {
	for _, serverObject := range s.chatServers {
		if serverObject.Channels[channelId] != nil {
			return serverObject
		}
	}

	return nil
}

func (s *HostServer) CreateServerInviteForChannel(serverDid string, channelId string) (*ChatServerInvite, error) {
	chatServer, ok := s.chatServers[serverDid]
	if !ok {
		return nil, errors.New("chat server did not found")
	}

	invite, err := chatServer.CreateInviteForChannel(channelId)
	if err != nil {
		return nil, err
	}

	s.invites[serverDid] = HostServerInvite{
		ChatServerDid: serverDid,
		Invite:        *invite,
	}

	return invite, nil
}
