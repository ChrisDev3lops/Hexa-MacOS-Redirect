package database

import "time"

type User struct {
	AccountID string    `json:"accountId"`
	Email     string    `json:"email"`
	Password  string    `json:"password"`
	Username  string    `json:"username"`
	Banned    bool      `json:"banned"`
	DiscordID string    `json:"discordId,omitempty"`
	Created   time.Time `json:"created"`
	HasFL     bool      `json:"hasFL"`
}

type Token struct {
	AccountID string
	Token     string
	Type      string
}

type Tournament struct {
	AccountID string   `json:"accountId"`
	Hype      float64  `json:"hype"`
	Divisions []string `json:"divisions"`
}

type FriendEntry struct {
	AccountID string `json:"accountId"`
	Created   string `json:"created"`
	Alias     string `json:"alias"`
	Note      string `json:"note"`
	Favorite  bool   `json:"favorite"`
}

type FriendList struct {
	Accepted []FriendEntry `json:"accepted"`
	Incoming []FriendEntry `json:"incoming"`
	Outgoing []FriendEntry `json:"outgoing"`
	Blocked  []FriendEntry `json:"blocked"`
}

type FriendsDoc struct {
	AccountID string     `json:"accountId"`
	List      FriendList `json:"list"`
}
