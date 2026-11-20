package services

import (
	"log"
	"sync"
	"encoding/json"

	"github.com/gofiber/contrib/websocket"
)

type Hub struct {
	clients    map[*websocket.Conn]bool
	broadcast  chan []byte
	register   chan *websocket.Conn
	unregister chan *websocket.Conn
	lock       sync.RWMutex
}

var WSHub = Hub{
	clients:    make(map[*websocket.Conn]bool),
	broadcast:  make(chan []byte),
	register:   make(chan *websocket.Conn),
	unregister: make(chan *websocket.Conn),
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.lock.Lock()
			h.clients[client] = true
			h.lock.Unlock()
			log.Println("[ws] New client connected")
		case client := <-h.unregister:
			h.lock.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				client.Close()
			}
			h.lock.Unlock()
			log.Println("[ws] Client disconnected")
		case message := <-h.broadcast:
			h.lock.RLock()
			for client := range h.clients {
				if err := client.WriteMessage(websocket.TextMessage, message); err != nil {
					client.Close()
					delete(h.clients, client)
				}
			}
			h.lock.RUnlock()
		}
	}
}

func (h *Hub) RegisterClient(c *websocket.Conn) {
	h.register <- c
}

func (h *Hub) UnregisterClient(c *websocket.Conn) {
	h.unregister <- c
}

func BroadcastStatusUpdate(message string) {
	WSHub.broadcast <- []byte(message)
}

func (h *Hub) Broadcast(data interface{}) {
	bytes, err := json.Marshal(data)
	if err == nil {
		h.broadcast <- bytes
	}
}