package main

import (
	"fmt"
	"log"
	"net/http"

	"math-game/hub"

	"github.com/gorilla/websocket"
)

var h *hub.Hub

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

func homePage(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Home Page")
}

func wsEndpoint(w http.ResponseWriter, r *http.Request) {
	fmt.Println("joined")
	fmt.Println(r.Header.Get("name"))

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
	}
	fmt.Printf("ws pointer: %p\n", ws)
	go h.ReadMessages(ws, r.Header.Get("name"))
}

func setupRoutes() {
	http.HandleFunc("/", homePage)
	http.HandleFunc("/ws", wsEndpoint)
}

func Main() {
	h = hub.InitHub()
	setupRoutes()
	log.Fatal(http.ListenAndServe(":80", nil))
}
