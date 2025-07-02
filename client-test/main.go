package main

/* 			      Basic Example Chat Client Wee! 				*/
// ( making this a proper CLI client at some point would be cool )

import (
	"bufio"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"

	atutil "github.com/bluesky-social/indigo/util"
	"github.com/gorilla/websocket"
	"github.com/not-nan/chat/common/chatty"
	"github.com/not-nan/chat/common/chatty/api"
	"github.com/not-nan/chat/common/chatty/events"
	"github.com/not-nan/chat/common/util"
)

type ClientState int

const (
	StateLogin = iota
	StateConnecting
	StateInvite
	StateConnected
	StateError
)

const (
	AccountServerAddress          = "127.0.0.1:6969"
	AccountServerAddressHttp      = "http://" + AccountServerAddress
	AccountServerAddressWebsocket = "ws://" + AccountServerAddress
)

var stateName = map[ClientState]string{
	StateLogin:      "idle",
	StateConnecting: "connecting",
	StateInvite:     "waiting for invite",
	StateConnected:  "connected",
	StateError:      "error",
}

func (cs ClientState) String() string {
	return stateName[cs]
}

type ChattyClient struct {
	state             int
	token             string
	httpClient        *http.Client
	accountServerConn *websocket.Conn
	chatServers       []chatty.ChatServer
	activeServer      chatty.ChatServer
	activeChannel     chatty.Channel
}

func NewChattyClient() ChattyClient {
	return ChattyClient{
		state:             StateLogin,
		token:             "",
		httpClient:        atutil.RobustHTTPClient(),
		accountServerConn: nil,
	}
}

func (client *ChattyClient) loginState(scanner *bufio.Scanner) {
	handle := ""
	password := ""

	log.Print("Handle: ")

	for scanner.Scan() {
		if handle == "" {
			handle = scanner.Text()
			log.Print("\nPassword: ")
		} else {
			password = scanner.Text()
		}

		if password != "" {
			endpoint := AccountServerAddressHttp + "/sessions/create"
			log.Println("Attempting to login at", endpoint)

			sessionLogin := api.SessionLogin{
				Handle:   handle,
				Password: password,
			}

			sessionBytes, err := util.PostJson(client.httpClient, endpoint, make(map[string]string), sessionLogin)
			if err != nil {
				log.Fatalln("invalid username/password", err.Error())
			} else {
				log.Println("Logging in...")
				sessionToken, err := util.JsonUnmarshal[api.SessionToken](sessionBytes)
				if err != nil {
					log.Fatalln("failed to parse sessiontoken:", err.Error())
				} else {
					client.token = sessionToken.Token
					client.state = StateConnecting
					log.Println("Received token", client.token)
					break
				}
			}
		}
	}
}

/* TODO:
 * - Establish websocket connection to account server
 * - Listen for events
 * - Send chat messages to account server
 */
func (client *ChattyClient) connectionState(scanner *bufio.Scanner, done chan struct{}, interrupt chan os.Signal) {
	c, _, err := websocket.DefaultDialer.Dial(AccountServerAddressWebsocket+"/ws", nil)
	if err != nil {
		log.Fatal("dial:", err)
	}
	defer func() {
		log.Println("[[client]] closing socket")
		c.Close()
	}()

	// auth
	msg := events.AuthEvent{
		SocketEvent: events.SocketEvent{"Auth"},
		Token:       client.token,
	}

	msgJson, err := json.Marshal(msg)
	if err != nil {
		log.Fatal(err)
		return
	}

	err = c.WriteMessage(websocket.TextMessage, []byte(msgJson))
	if err != nil {
		log.Fatal("write:", err)
		return
	}

	eventManager := EventManager{}

	go func() {
		defer close(done)
		for {
			messageType, message, err := c.ReadMessage()
			if err != nil {
				log.Println("read:", err)
				return
			}

			log.Printf("ASDF   received: %s", message)

			if messageType != websocket.TextMessage {
				log.Println("NOT TEXT")
				//closeWithErr(c, "Message type not text")
				return
			}

			msg, err := events.UnmarshalSocketEvent(message)
			if err != nil {
				log.Println("FAILED TO UNMARSHAL")
				//closeWithErr(c, err.Error())
				return
			}

			//log.Printf("Received: %s", msg)

			switch m := msg.(type) {
			case events.MessageCreateEvent:
				log.Println("MESSAGE_CREATE")
				eventManager.HandleMessageCreateEvent(client, m)
			case events.ReadyEvent:
				log.Println("READY")
				eventManager.HandleReadyEvent(client, m)
			case events.ServerCreateEvent:
				log.Println("SERVER_CREATE")
				eventManager.HandleServerCreateEvent(client, m)
			default:
				log.Println("Received unrecognized msg:", msg)
				//closeWithErr(c, "Unrecognized message type")
				//return
			}
		}
	}()

	go func() {
		inviteLink := ""
		log.Print("Enter invite link: ")

		for scanner.Scan() {
			text := scanner.Text()
			if inviteLink == "" {
				inviteLink = text

				msg := events.JoinEvent{
					SocketEvent: events.SocketEvent{Type: "Join"},
					Invite:      inviteLink,
				}

				msgJson, err := json.Marshal(msg)
				if err != nil {
					log.Fatal(err)
					inviteLink = ""
					continue
				}

				err = c.WriteMessage(websocket.TextMessage, []byte(msgJson))
				if err != nil {
					log.Fatal("write:", err)
					inviteLink = ""
					continue
				} else {
					log.Println("JOINED SERVER")
				}
			}

			msg := chatty.Message{
				Content: text,
			}

			msgJson, err := json.Marshal(msg)
			if err != nil {
				log.Fatal(err)
				return
			}

			log.Println(string(msgJson))

			headers := make(map[string]string)
			headers["X-Chatty-User-Session"] = client.token

			log.Println("Servers:")

			for _, asdf := range client.chatServers {
				log.Println("\t", asdf.Did)
			}

			// TODO: replace `servers/0/` with `/servers/did/` and
			// `channels/0/` with the proper channel ID
			var url = AccountServerAddressHttp + "/servers/" + client.activeServer.Did + "/channels/" + client.activeChannel.Id + "/messages"
			log.Println("Attempting POST to", url)
			log.Println("POST data:", string(msgJson))
			responseBytes, err := util.PostJson(client.httpClient, url, headers, msg)
			if err != nil {
				log.Println("failed to post msg", err.Error())
			} else {
				log.Println("response:", responseBytes)
			}
		}
	}()

	for {
		select {
		case <-done:
			return
		case <-interrupt:
			log.Println("interrupt received - closing connection")

			// Cleanly close the connection
			err := c.WriteMessage(websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
			if err != nil {
				log.Println("write close:", err)
				return
			}
			select {
			case <-done:
			}
			return
		}
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	done := make(chan struct{})

	log.Println("Chatty Client === ( PoC ) ===")

	client := NewChattyClient()

	go func() {
		for {
			switch client.state {
			case StateLogin:
				client.loginState(scanner)
				// login state
			case StateConnecting:
				client.connectionState(scanner, done, interrupt)
				// connecting state
			case StateConnected:
				// connected state
			case StateError:
				// error state
			default:
				log.Println("unknown state:", strconv.Itoa(client.state))
			}
		}
	}()

	for {
		select {
		case <-done:
			return
		case <-interrupt:
			log.Println("interrupt received - closing connection")

			select {
			case <-done:
			}
			return
		}
	}
}
