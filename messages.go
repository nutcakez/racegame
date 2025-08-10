package main

import "encoding/json"

type IncomingMessageType int

const (
	JoinedGame IncomingMessageType = iota
	Move
)

type OutgoingMessageType int

const (
	PlayerMoved OutgoingMessageType = iota
	MapUpdated
)

type baseMessage struct {
	MessageType string          `json:"messageType"`
	Data        json.RawMessage `json:"data"`
}
