package hub

import (
	"fmt"

	"github.com/gorilla/websocket"
)

type Hub struct {
	connections map[*websocket.Conn]string
	currentMap  [][]int
	timeTrack   int
	Speed       int
}

func InitHub() *Hub {
	h := Hub{
		connections: make(map[*websocket.Conn]string),
	}

	mapp := make([][]int, 10)
	for i := range len(mapp) {
		for j := range len(mapp[i]) {
			fmt.Println(i, j)
		}
	}

	return &h
}
