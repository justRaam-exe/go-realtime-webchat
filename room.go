package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

type room struct {
	clients map[*client]bool
	join    chan *client
	leave   chan *client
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

// each room is a seperate thread that should run independently
func (r *room) run() {
	for {
		select {
		case client := <-r.join: // adding user to the channel
			r.clients[client] = true
		case client := <-r.leave: // removing user from the channel
			delete(r.clients, client)
			close(client.receive)
		case msg := <-r.forward: // sending message to all client in the channel
			for client := range r.clients {
				client.receive <- msg
			}
		}
	}
}

var rooms = make(map[string]*room)
var mu sync.Mutex

func getRoom(name string) *room {
	// prevent creating a room with same name and multiple users do that at the same time
	mu.Lock()
	defer mu.Unlock()
	// if room name already exists
	if r, ok := rooms[name]; ok {
		return r
	}

	//if room name not exists
	r := newRoom()
	rooms[name] = r
	go r.run()
	return r
}

const (
	socketBufferSize  = 1024
	messageBufferSize = 256
)

var upgrader = &websocket.Upgrader{ReadBufferSize: socketBufferSize, WriteBufferSize: messageBufferSize}

func (r *room) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	roomName := req.URL.Query().Get("room")

	if roomName == "" {
		http.Error(w, "Room name required!", http.StatusBadRequest)
	}

	realRoom := getRoom(roomName)

	socket, err := upgrader.Upgrade(w, req, nil)
	if err != nil {
		log.Println("ServeHTTP:", err)
		return
	}

	client := &client{
		socket:  socket,
		receive: make(chan []byte, messageBufferSize),
		room:    r,
		name:    fmt.Sprintf("User_%d", rand.Intn(1000)),
	}

	realRoom.join <- client
	defer func() { realRoom.leave <- client }()
	go client.write()
	client.read()
}
