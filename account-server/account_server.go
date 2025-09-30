package main

import (
	"errors"
	"net/http"
	"os"
	"sync"

	"github.com/bluesky-social/indigo/atproto/crypto"
	atutil "github.com/bluesky-social/indigo/util"
	"github.com/gorilla/websocket"
	"github.com/itzevvv/chat/common/chatty"
	_ "modernc.org/sqlite"
)

type AccountServer struct {
	httpClient *http.Client
	mutex      sync.RWMutex
	users      map[string]UserAccountData
	// Represents a user's active connections to an Account Server.
	// Can be multiple devices. The key is the users DID.
	activeUserSessions map[string][]AccountServerSession
	// Represents a user's active connection to a Chat Server.
	// The key is the users DID.
	activeChatSessions map[string]map[string]ChatServerSession
}

type AccountServerSession struct {
	Token        string
	FriendlyName string
	Socket       *websocket.Conn
}

type ChatServerSession struct {
	Token    string
	ChatData ChatServer
	Socket   *websocket.Conn
}

type UserAccountData struct {
	AccountSessions []UserSessionData
	// where key = server did, val = tokens
	ServerTokens map[string]string
	UserAccount  chatty.User
	Key          *crypto.PrivateKeyK256
	Hash         string
}

type UserSessionData struct {
	SessionToken string
	FriendlyName string
}

type ChatServer struct {
	Did           string
	Address       string
	Channels      []chatty.Channel
	UsersInServer []string
}

func loadKey(path string) (*crypto.PrivateKeyK256, error) {
	rkbytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	rk, err := crypto.ParsePrivateBytesK256(rkbytes)
	if err != nil {
		return nil, err
	}

	return rk, nil
}

func NewAccountServer() (*AccountServer, error) {
	s := &AccountServer{
		httpClient:         atutil.RobustHTTPClient(),
		users:              make(map[string]UserAccountData),
		activeUserSessions: make(map[string][]AccountServerSession),
		activeChatSessions: make(map[string]map[string]ChatServerSession),
	}

	return s, nil
}

func (s *AccountServer) verifySessionToken(token string) (UserAccountData, error) {
	if token == "" {
		return UserAccountData{}, errors.New("endpoint requires a valid X-Chatty-User-Session in header")
	}

	// Loop through accounts
	for _, account := range s.users {
		for _, session := range account.AccountSessions {
			if session.SessionToken == token {
				return account, nil
			}
		}
	}

	return UserAccountData{}, errors.New("endpoint requires a valid X-Chatty-User-Session in headerd")
}

func (s *AccountServer) getUserDidFromUserToken(token string) (string, error) {
	for userDid, sessions := range s.activeUserSessions {
		for _, session := range sessions {
			if session.Token == token {
				return userDid, nil
			}
		}
	}
	return "", errors.New("token not found")
}
