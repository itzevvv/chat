package main

import (
	"log"

	"github.com/not-nan/chat/common/chatty/events"
)

type EventManager struct {
}

func (e *EventManager) HandleServerCreateEvent(client *ChattyClient, serverCreate events.ServerCreateEvent) {
	client.chatServers = append(client.chatServers, serverCreate.Server)
	client.activeChannel = serverCreate.Server.Channels[0]
	client.activeServer = serverCreate.Server

	log.Println("Received server", serverCreate.Server)
}

func (e *EventManager) HandleReadyEvent(client *ChattyClient, readyEvent events.ReadyEvent) {

}

func (e *EventManager) HandleMessageCreateEvent(client *ChattyClient, messageCreateEvent events.MessageCreateEvent) {
	log.Println("[#"+messageCreateEvent.Channel.Name+"]", "<"+messageCreateEvent.Author.Handle+">", messageCreateEvent.Content)
}
