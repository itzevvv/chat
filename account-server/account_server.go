package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/bluesky-social/indigo/atproto/crypto"
	atutil "github.com/bluesky-social/indigo/util"
	"github.com/gorilla/websocket"
	"github.com/itzevvv/chat/common/chatty"
	"github.com/itzevvv/chat/common/util"
	_ "modernc.org/sqlite"
)

type UserAccountInfo struct {
	Handle  string `json:"handle"`
	Did     string `json:"did"`
	KeyPath string `json:"keyPath"`
	Hash    string `json:"hash"`
}

type AccountFileData struct {
	UserInfo []UserAccountInfo `json:"users"`
}

/*type AccountServer struct {
	httpClient *http.Client
	// Active websocket connections to chat servers.
	// The 'string' key is the JWT used to login.
	chatConnections map[string]*websocket.Conn
	chatServers     map[string]ChatServer
	// Key = did
	users map[string]UserAccountData
	// Active websocket connections to user clients.
	// The 'string' key is the DID of the user.
	userConnections map[string]*websocket.Conn

	userSessions map[string]AccountServerSessions
	mutex        sync.RWMutex
}*/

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

func loadUserAccounts(filePath string) (map[string]UserAccountData, error) {
	log.Println("loading accounts")
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		log.Println("could not find user accounts file")
		return nil, err
	}

	accounts, err := util.JsonUnmarshal[AccountFileData](bytes)
	if err != nil {
		log.Println("could not read user accounts file")
		return nil, err
	}

	var accountData = make(map[string]UserAccountData)

	for _, account := range accounts.UserInfo {
		key, err := loadKey(account.KeyPath)
		if err != nil {
			log.Println("Could not load key for "+account.Handle+":", err.Error())
			continue
		}

		accountData[account.Did] = UserAccountData{
			ServerTokens: make(map[string]string),
			UserAccount: chatty.User{
				Did:    account.Did,
				Handle: account.Handle,
			},
			Key:  key,
			Hash: account.Hash,
		}

		log.Println("loaded account", account.Handle, "("+account.Did+")")
	}

	return accountData, nil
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

func NewAccountServer(accountsPath string) (*AccountServer, error) {
	accounts, err := loadUserAccounts(accountsPath)
	if err != nil {
		return nil, err
	}

	s := &AccountServer{
		httpClient:         atutil.RobustHTTPClient(),
		users:              accounts,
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

	return UserAccountData{}, errors.New("X-Chatty-User-Session is invalid")
}

// https://accountserver.mrrp.lol/
//		- https://accountserver.mrrp.lol/sessions/create
//		- 	- POST { "handle": "example.accountserver.mrrp.lol", "password": "example123" }
//			- receive token
//			- token used
// 				- to sign in to ws w/Auth event,
//				- used in "X-Chatty-User-Session" header for HTTP requests
//		- https://accountserver.mrrp.lol/servers/{server}/channels/{channel}/messages
//			- { "content": "asdf" }
//			- Verify if request OK
//			- If request OK,
// 				- POST https://chatserver.mrrp.lol/channels/{channel}/messages
//				- Using session token
// https://chatserver.mrrp.lol/
//		- https://accountserver.mrrp.lol/channels/{channel}
//			- Verify request
//			- if OK,
// 				- write to channel
//				- send "MessageCreate" event to appropriate websocket clients
