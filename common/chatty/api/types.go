package api

import "github.com/itzevvv/chat/common/chatty"

type JoinAttemptUseThisOne struct {
	// User's Distributed Identifier (DID)
	Did       string `json:"did"`
	Timestamp string `json:"timestamp"`
	// The join signature is a string comprised of a timestamp
	// and the invite code used for this join attempt.
	// It is signed with a DID's private key
	Signature string `json:"signature"`
}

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
	HostAddress string            `json:"hostAddress"`
	ChatServer  chatty.ChatServer `json:"server"`
	AccessToken string            `json:"access-token"`
}

type SendMessage struct {
	ChannelId int    `json:"channel_id"`
	Content   string `json:"content"`
}

type SessionLogin struct {
	Handle   string `json:"handle"`
	Password string `json:"password"`
}

type SessionToken struct {
	Token string `json:"token"`
}

type PostMessage struct {
	Server  string         `json:"server"`
	Channel string         `json:"channel"`
	Message chatty.Message `json:"message"`
}
