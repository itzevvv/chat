package main

import (
	"context"
	"errors"

	"github.com/gorilla/websocket"
	"github.com/not-nan/chat/common/chatty"
	"github.com/not-nan/chat/common/identity"
	"github.com/not-nan/chat/common/util"
)

// Represents a Chat Server data object that contains
// client-readable data as well as server-side data,
// such as tokens and a list of users
type ChatServerInternal struct {
	Did string
	// where key = user did, val = token
	Users    map[string]ChatServerInternalUser
	Channels map[string]*ChatServerInternalChannel
	// Represents user websocket connections to this Chat Server.
	// The key is the user's auth token.
	UserConnections map[string]*websocket.Conn
}

type ChatServerInternalChannel struct {
	Id      string
	Name    string
	Invites []ChatServerInvite
}

type ChatServerInternalUser struct {
	Did          string
	Handle       string
	UserSessions []UserSessionData
}

type ChatServerInvite struct {
	InviteId  string
	ChannelId string
}

type UserSessionData struct {
	SessionToken string
	FriendlyName string
}

func (s *ChatServerInternal) GetUserByToken(authToken string) *ChatServerInternalUser {
	for _, userObject := range s.Users {
		for _, userSession := range userObject.UserSessions {
			if userSession.SessionToken == authToken {
				return &userObject
			}
		}
	}

	return nil
}

func (u *ChatServerInternalUser) GetUserDidDoc() (*identity.DidDoc, error) {
	ctx := context.Background()
	diddoc, err := identity.FetchDidDoc(ctx, nil, u.Did)
	if err != nil {
		return nil, err
	}

	return diddoc, nil
}

func (s *ChatServerInternal) verifySessionToken(token string) error {
	if token == "" {
		return errors.New("valid X-Chatty-User-Session required")
	}

	for _, userData := range s.Users {
		for _, userSession := range userData.UserSessions {
			if userSession.SessionToken == token {
				return nil
			}
		}
	}

	return errors.New("X-Chatty-User-Session is invalid")
}

func (s *ChatServerInternal) CreateChannel(channelName string) (*ChatServerInternalChannel, error) {
	// TODO: check for "empty" characters?
	if channelName == "" {
		return nil, errors.New("channel name must not be empty")
	}

	channelId, err := util.GenerateId(16)
	if err != nil {
		return nil, err
	}

	for {
		_, ok := s.Channels[channelId]
		if !ok {
			break
		} else {
			chId, err := util.GenerateId(16)
			if err != nil {
				return nil, err
			} else {
				channelId = chId
			}
		}
	}

	channel := ChatServerInternalChannel{
		Id:   channelId,
		Name: channelName,
	}

	s.Channels[channel.Id] = &channel

	return &channel, nil
}

func (s *ChatServerInternal) CreateInviteForChannel(channelId string) (*ChatServerInvite, error) {
	channel, ok := s.Channels[channelId]
	if !ok {
		return nil, errors.New("channel with provided id does not exist")
	}

	invite, err := channel.CreateInvite()
	if err != nil {
		return nil, err
	}

	return invite, nil
}

func (c *ChatServerInternalChannel) CreateInvite() (*ChatServerInvite, error) {
	invite, err := util.GenerateId(6)
	if err != nil {
		return nil, err
	}

	inv := ChatServerInvite{
		InviteId:  invite,
		ChannelId: c.Id,
	}

	c.Invites = append(c.Invites, inv)

	return &inv, nil
}

func (c *ChatServerInternalChannel) AsUserChannel() chatty.Channel {
	return chatty.Channel{
		Id:   c.Id,
		Name: c.Name,
	}
}

func (s *ChatServerInternal) GetUserChannels() []chatty.Channel {
	channels := []chatty.Channel{}

	for _, channelInternal := range s.Channels {
		channels = append(channels, channelInternal.AsUserChannel())
	}

	return channels
}

func (u *ChatServerInternalUser) AsUser() chatty.User {
	return chatty.User{
		Did:    u.Did,
		Handle: u.Handle,
	}
}

func (s *ChatServerInternal) GetUsers() []chatty.User {
	users := []chatty.User{}

	for _, userInternal := range s.Users {
		users = append(users, userInternal.AsUser())
	}

	return users
}

func (s *ChatServerInternal) AsUserChatServer() chatty.ChatServer {
	return chatty.ChatServer{
		Did:      s.Did,
		Channels: s.GetUserChannels(),
		Users:    s.GetUsers(),
	}
}
