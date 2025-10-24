package main

import (
	"encoding/json"
	"fmt"

	"github.com/gorilla/websocket"
)

type client struct {
	// a web socket for this user
	socket *websocket.Conn

	// receive is a channel to receive messages from other clients
	receive chan []byte

	room *room
	name string
}

// send messages from the client to the room
func (c *client) read() {

	// close the connection when the we are done
	defer c.socket.Close()

	// as long as there is an input, forward it to the room
	for {
		_, msg, err := c.socket.ReadMessage()

		if err != nil {
			return
		}

		outgoing := map[string]string{
			"name":    c.name,
			"message": string(msg),
		}

		jsMessage, err := json.Marshal(outgoing)

		if err != nil {
			fmt.Println("Encoding failed:", err)
			continue
		}

		c.room.forward <- jsMessage
	}
}

func (c *client) write() {
	defer c.socket.Close()

	for msg := range c.receive {
		err := c.socket.WriteMessage(websocket.TextMessage, msg)
		if err != nil {
			return
		}

	}
}
