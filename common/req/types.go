package req

import "github.com/not-nan/chat/common/chatty"

type JoinRequest struct {
	Did string `json:"did"`
}

type JoinChallenge struct {
	Challenge string `json:"challenge"`
}

type JoinChallengeResponse struct {
	Did string `json:"did"`
	// Sig = HashSign(Did + Challenge)
	Sig string `json:"sig"`
}

type JoinSuccess struct {
	ChatServer chatty.ChatServer `json:"server"`
	AccessToken string `json:"access-token"`
}

type SendMessage struct {
	Channel int `json:"channel"`
	Content string `json:"content"`
}
