package main

import (
	"bufio"
	"encoding/json"
	"log"
	"os"
	"os/signal"

	"github.com/gorilla/websocket"
	"github.com/not-nan/chat/common/req"
)

func main() {
	args := os.Args[1:]

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	url := "ws://localhost:" + args[0] + "/ws"

	c, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		log.Fatal("dial:", err)
	}
	defer c.Close()

	done := make(chan struct{})

	go func() {
		defer close(done)
		for {
			/*_, message, err := c.ReadMessage()
			if err != nil {
				log.Println("read:", err)
				return
			}

			log.Printf("received: %s", message)*/

			messageType, p, err := c.ReadMessage()
			if err != nil {
				log.Println("Read error:", err)
				return
			}

			if messageType != websocket.TextMessage {
				//closeWithErr(c, "Message type not text")
				return
			}

			msg, err := req.UnmarshalMessage(p)
			if err != nil {
				//closeWithErr(c, err.Error())
				return
			}

			//log.Printf("Received: %s", msg)

			switch m := msg.(type) {
			case req.NewChatMessage:
				log.Println("[#"+m.Channel.Name+"]", "<"+m.Author.Handle+">", m.Content)
			default:
				//log.Println("Received unrecognized msg:", msg)
				//closeWithErr(c, "Unrecognized message type")
				//return
			}
		}
	}()

	scanner := bufio.NewScanner(os.Stdin)

	msg := req.JoinMessage{
		BaseMessage: req.BaseMessage{"join"},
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

	go func() {
		for scanner.Scan() {
			text := scanner.Text()
			msg := req.ChatMessage{
				BaseMessage: req.BaseMessage{"message"},
				Channel:     0,
				Content:     text,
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
