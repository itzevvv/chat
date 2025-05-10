package req

import (
	"encoding/json"
	"fmt"

	"github.com/not-nan/chat/common/chatty"
)

type Message interface {
	GetType() string
}

type BaseMessage struct {
	Type string `json:"type"`
}

func (b BaseMessage) GetType() string {
	return b.Type
}

type JoinMessage struct {
	BaseMessage
}

type ChatMessage struct {
	BaseMessage

	Channel int    `json:"channel"`
	Content string `json:"content"`
}

type Author struct {
	Handle string `json:"handle"`
	Did    string `json:"did"`
}

// TODO: Better message types
type NewChatMessage struct {
	BaseMessage

	Author  Author             `json:"author"`
	Channel chatty.ChatChannel `json:"channel"`
	Content string             `json:"content"`
}

type AuthRequest struct {
	BaseMessage

	Token string `json:"token"`
}

func UnmarshalMessage(data []byte) (Message, error) {
	var base BaseMessage
	if err := json.Unmarshal(data, &base); err != nil {
		return nil, err
	}

	switch base.Type {
	case "join":
		var jm JoinMessage
		if err := json.Unmarshal(data, &jm); err != nil {
			return nil, err
		}
		return jm, nil
	case "message":
		var cm ChatMessage
		if err := json.Unmarshal(data, &cm); err != nil {
			return nil, err
		}
		return cm, nil
	case "new_message":
		var nm NewChatMessage
		if err := json.Unmarshal(data, &nm); err != nil {
			return nil, err
		}

		return nm, nil
	case "auth":
		var au AuthRequest
		if err := json.Unmarshal(data, &au); err != nil {
			return nil, err
		}

		return au, nil
	default:
		return nil, fmt.Errorf("Unknown message type: %s", base.Type)
	}
}
