package main

import (
	"fmt"
	"net/http"
	"slices"
	"sync"

	"github.com/gorilla/websocket"
)

type Client struct {
	conn     *websocket.Conn
	username string
	canMove  bool
	send     chan string
	moves    [][]int
}

type BroadcastData struct {
	Type   string  `json:"type"`
	Data   any     `json:"data"`
	Client *Client `json:"client"`
}

type RoomProps struct {
	players []*Client
	board   [3][3]string
}

type Hub struct {
	waiting []*Client
	rooms   []*RoomProps
	mu      sync.Mutex
}

var hub = Hub{}

var (
	upgrader  = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	clients   = make(map[*Client]bool)
	broadcast = make(chan BroadcastData)
)

func (h *Hub) addClient(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.waiting = append(h.waiting, c)

	fmt.Println("Added client in the Hub")
	fmt.Println(h.waiting)

	for len(h.waiting) >= 2 {
		p1 := h.waiting[0].username
		p2 := h.waiting[1].username

		fmt.Printf("Matched %s and %s\n", p1, p2)

		room := &RoomProps{players: h.waiting[:2], board: [3][3]string{}}

		go func() {
			handleMatchNotif(room.players[0], room.players[1])
		}()

		h.rooms = append(h.rooms, room)
		h.waiting = h.waiting[2:]
	}
}

func handleMatchNotif(c1 *Client, c2 *Client) {
	msg1 := []byte("Paired with " + c2.username)
	msg2 := []byte("Paired with " + c1.username)

	c1.conn.WriteMessage(websocket.TextMessage, msg1)
	c2.conn.WriteMessage(websocket.TextMessage, msg2)
}

func handlMove(cl *Client, data any) {
	if !cl.canMove {
		cl.conn.WriteMessage(websocket.TextMessage, []byte("Cannot move yet"))

		return
	}

	if data, ok := data.([]interface{}); ok {
		fmt.Println("Yes", data)
	}

	for _, room := range hub.rooms {
		if slices.Contains(room.players, cl) {
			for _, c := range room.players {
				msg := []byte(cl.username + " is making a move")
				c.conn.WriteMessage(websocket.TextMessage, msg)

				if c == cl {
					c.canMove = false
				} else {
					c.canMove = true
				}
			}
		}
	}
}

func handleBroadcast() {
	for {
		msg := <-broadcast
		switch msg.Type {
		case "Move":
			handlMove(msg.Client, msg.Data)
		}
	}
}

func initWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Unable to initialize WS, err:", err)

		return
	}

	client := &Client{conn: conn, username: "", send: make(chan string)}
	clients[client] = true

	fmt.Println("Number of clients:", len(clients))

	go listenClients(client, &hub)
}

func listenClients(cl *Client, h *Hub) {
	defer func() {
		delete(clients, cl)
		cl.conn.Close()
	}()

	for {
		var data BroadcastData

		err := cl.conn.ReadJSON(&data)

		if data.Type == "Login" {
			fmt.Println("Trying to login as", data.Data)
			if username, ok := data.Data.(string); ok {
				cl.username = username
				cl.canMove = true
			}

			if !slices.Contains(hub.waiting, cl) {
				h.addClient(cl)
			} else {
				fmt.Println("Already in waiting")
			}

			continue
		}

		data.Client = cl

		if err != nil {
			fmt.Println("Cannot read messages:", err)
			cl.conn.Close()
			close(cl.send)
			delete(clients, cl)

			return
		}

		broadcast <- data
	}
}

func main() {
	http.HandleFunc("/ws/", initWS)

	go func() {
		handleBroadcast()
	}()

	fmt.Println("Listening from localhost:8882")
	http.ListenAndServe(":8882", nil)
}
