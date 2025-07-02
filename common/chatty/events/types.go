package events

import (
	"encoding/json"
	"fmt"

	"github.com/not-nan/chat/common/chatty"
)

type Event interface {
	GetType() string
}

// Base struct for Websocket events
type SocketEvent struct {
	Type string `json:"type"`
}

func (ev SocketEvent) GetType() string {
	return ev.Type
}

// Emitted when a user attempts to join a server.
// Invite is a string formatted like so:
// https://example.com/invites/XXXXX
type JoinEvent struct {
	SocketEvent

	Did    string `json:"did"`
	Invite string `json:"invite"`
}

type PingEvent struct {
	SocketEvent
}

type PongEvent struct {
	SocketEvent
}

// Authentication event
type AuthEvent struct {
	SocketEvent

	Token string `json:"token"`
}

// Emitted after a successful authentication event.
// Contains initial server data.
type ReadyEvent struct {
	SocketEvent
}

// Emitted when a message is created.
type MessageCreateEvent struct {
	SocketEvent

	ChatServerDid string         `json:"chatServerDid"`
	Channel       chatty.Channel `json:"channel"`
	Author        chatty.User    `json:"author"`
	Content       string         `json:"content"`
}

// Emitted when a user joins a server.
type UserJoinEvent struct {
	SocketEvent

	User chatty.User `json:"user"`
}

// Emitted when a user leaves a server
type UserLeaveEvent struct {
	SocketEvent

	User chatty.User `json:"user"`
}

type ServerCreateEvent struct {
	SocketEvent

	Server chatty.ChatServer `json:"server"`
}

func unmarshalnternal[I Event](data []byte) (Event, error) {
	var ev I
	if err := json.Unmarshal(data, &ev); err != nil {
		return nil, err
	}
	return ev, nil
}

func UnmarshalSocketEvent(data []byte) (Event, error) {
	var base SocketEvent
	if err := json.Unmarshal(data, &base); err != nil {
		return nil, err
	}

	switch base.Type {
	case "Auth":
		return unmarshalnternal[AuthEvent](data)
	case "Join":
		return unmarshalnternal[JoinEvent](data)
	case "Ready":
		return unmarshalnternal[ReadyEvent](data)
	case "MessageCreate":
		return unmarshalnternal[MessageCreateEvent](data)
	case "UserJoin":
		return unmarshalnternal[UserJoinEvent](data)
	case "UserLeave":
		return unmarshalnternal[UserLeaveEvent](data)
	case "ServerCreate":
		return unmarshalnternal[ServerCreateEvent](data)
	default:
		return nil, fmt.Errorf("unknown message type: %s", base.Type)
	}
}
