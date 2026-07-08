package smp

import "encoding/json"

type Player struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

func Named(name string) Player { return Player{Name: name} }

func WithID(id string) Player { return Player{ID: id} }

type Operator struct {
	Player              Player `json:"player"`
	PermissionLevel     int    `json:"permissionLevel,omitempty"`
	BypassesPlayerLimit bool   `json:"bypassesPlayerLimit,omitempty"`
}

type Message struct {
	Literal            string   `json:"literal,omitempty"`
	Translatable       string   `json:"translatable,omitempty"`
	TranslatableParams []string `json:"translatableParams,omitempty"`
}

func Literal(s string) *Message { return &Message{Literal: s} }

type KickPlayer struct {
	Player  Player   `json:"player"`
	Message *Message `json:"message,omitempty"`
}

type SystemMessage struct {
	Message          Message  `json:"message"`
	Overlay          bool     `json:"overlay"`
	ReceivingPlayers []Player `json:"receivingPlayers,omitempty"`
}

type UserBan struct {
	Player  Player `json:"player"`
	Reason  string `json:"reason,omitempty"`
	Source  string `json:"source,omitempty"`
	Expires string `json:"expires,omitempty"`
}

type IPBan struct {
	IP      string `json:"ip"`
	Reason  string `json:"reason,omitempty"`
	Source  string `json:"source,omitempty"`
	Expires string `json:"expires,omitempty"`
}

type IncomingIPBan struct {
	IP      string  `json:"ip,omitempty"`
	Player  *Player `json:"player,omitempty"`
	Reason  string  `json:"reason,omitempty"`
	Source  string  `json:"source,omitempty"`
	Expires string  `json:"expires,omitempty"`
}

type ServerState struct {
	Started bool     `json:"started"`
	Players []Player `json:"players"`
	Version Version  `json:"version"`
}

type Version struct {
	Name     string `json:"name"`
	Protocol int    `json:"protocol"`
}

type GameRule struct {
	Key   string          `json:"key"`
	Type  string          `json:"type,omitempty"`
	Value json.RawMessage `json:"value"`
}

type Difficulty = string

const (
	Peaceful Difficulty = "peaceful"
	Easy     Difficulty = "easy"
	Normal   Difficulty = "normal"
	Hard     Difficulty = "hard"
)

type GameMode = string

const (
	Survival  GameMode = "survival"
	Creative  GameMode = "creative"
	Adventure GameMode = "adventure"
	Spectator GameMode = "spectator"
)
