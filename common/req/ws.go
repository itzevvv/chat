package req

import (
	"fmt"
	"encoding/json"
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
	Chat string `json:"chat"`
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
	default:
		return nil, fmt.Errorf("Unknown message type: %s", base.Type)
	}
}
