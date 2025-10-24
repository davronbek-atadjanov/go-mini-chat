package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

type room struct {
	// hold all current clients in this room
	clients map[*client]bool

	// join is a channel for clients wishing to join the room
	join chan *client

	// leave is a channel for clients wishing to leave the room
	leave chan *client

	// forward is a channel for incoming messages
	forward chan []byte
}

func newRoom() *room {
	return &room{
		forward: make(chan []byte),
		join:    make(chan *client),
		leave:   make(chan *client),
		clients: make(map[*client]bool),
	}
}

// each room is a separate thread that should be run independently (but as long as the main server is running)
func (r *room) run() {
	for {
		select {
		// adding a user to a channel
		case client := <-r.join:
			r.clients[client] = true

		// removing a user from a channel
		case client := <-r.leave:
			delete(r.clients, client)
			close(client.receive)

		// send a message to all clients in the room
		case msg := <-r.forward:
			for client := range r.clients {
				client.receive <- msg
			}
		}
	}
}

// upgrade a basic http connection to a web socket connection

var rooms = make(map[string]*room)

var mu sync.Mutex

func getRoom(name string) *room{

	mu.Lock()	
	defer mu.Unlock()

	// check if the room already exists
	if r, ok := rooms[name]; ok {
		return r
	}

	// if not 
	r:=newRoom()
	rooms[name]=r

	go r.run()
	return r
}

const (
	socketBufferSize  = 1024
	messageBufferSize = 1024
)

var upgrader = &websocket.Upgrader{
	ReadBufferSize:  socketBufferSize,
	WriteBufferSize: messageBufferSize,
}

func (r *room) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	roomName := req.URL.Query().Get("room")

	if roomName == "" {
		http.Error(w, "Room name is required", http.StatusBadRequest	)
	}

	realRoom := getRoom(roomName)

	socket, err := upgrader.Upgrade(w, req, nil)

	if err != nil {
		log.Fatal("ServerHTTP:", err)
		return
	}

	client := &client{
		socket:  socket,
		receive: make(chan []byte, messageBufferSize),
		room:    r,
		name:    fmt.Sprintf("User_%d", len(r.clients)+1),
	}

	realRoom.join <- client
	defer func() { r.leave <- client }()

	go client.write()
	client.read()

}
