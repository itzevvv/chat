package main

import (
	"log"
	"os"
	"os/signal"
	"bufio"
	"encoding/json"

	"github.com/not-nan/chat/common/req"
	"github.com/gorilla/websocket"
)

func main() {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	url := "ws://localhost:9999/ws"

	c, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		log.Fatal("dial:", err)
	}
	defer c.Close()

	done := make(chan struct{})

	go func() {
		defer close(done)
		for {
			_, message, err := c.ReadMessage()
			if err != nil {
				log.Println("read:", err)
				return
			}
			log.Printf("received: %s", message)
		}
	}()

	scanner := bufio.NewScanner(os.Stdin)

	go func() {
		for scanner.Scan() {
			text := scanner.Text()
			msg := req.JoinMessage{
				BaseMessage: req.BaseMessage{"join"},
				Chat: text,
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
