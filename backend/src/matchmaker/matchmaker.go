package matchmaker

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"

	"evora/src/utils"
	"evora/src/xmpp"
)

const (
	stepDelay        = 800 * time.Millisecond
	queueDelay       = 2 * time.Second
	estimatedWaitSec = 3
	joinDelaySec     = 1
)

var (
	upgrader = websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	queued   atomic.Int64
)

type status struct {
	Payload map[string]any `json:"payload"`
	Name    string         `json:"name"`
}

func send(conn *websocket.Conn, name string, payload map[string]any) bool {
	data, _ := json.Marshal(status{Payload: payload, Name: name})
	return conn.WriteMessage(websocket.TextMessage, data) == nil
}

func pause(duration time.Duration, closed <-chan struct{}) bool {
	select {
	case <-time.After(duration):
		return true
	case <-closed:
		return false
	}
}

func ServeMatchmaker(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	closed := make(chan struct{})
	go func() {
		defer close(closed)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	ticketID, matchID, sessionID := utils.ID(), utils.ID(), utils.ID()
	queued.Add(1)
	defer queued.Add(-1)
	utils.LogMatchmaker("ticket " + ticketID + " connected")

	steps := []struct {
		delay   time.Duration
		payload map[string]any
		name    string
	}{
		{stepDelay, map[string]any{"state": "Connecting"}, "StatusUpdate"},
		{stepDelay, map[string]any{"totalPlayers": 1, "connectedPlayers": 1, "state": "Waiting"}, "StatusUpdate"},
		{stepDelay, map[string]any{"ticketId": ticketID, "queuedPlayers": queued.Load(), "estimatedWaitSec": estimatedWaitSec, "status": map[string]any{}, "state": "Queued"}, "StatusUpdate"},
		{queueDelay, map[string]any{"matchId": matchID, "state": "SessionAssignment"}, "StatusUpdate"},
		{stepDelay, map[string]any{"matchId": matchID, "sessionId": sessionID, "joinDelaySec": joinDelaySec}, "Play"},
	}
	for _, step := range steps {
		if !pause(step.delay, closed) || !send(conn, step.name, step.payload) {
			return
		}
	}
	<-closed
}

func Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !websocket.IsWebSocketUpgrade(r) {
			w.Header().Set("Content-Type", "application/json")
			data, _ := json.Marshal(map[string]any{
				"xmppClients":       xmpp.OnlineCount(),
				"matchmakerClients": queued.Load(),
			})
			_, _ = w.Write(data)
			return
		}
		if strings.Contains(strings.ToLower(r.Header.Get("Sec-WebSocket-Protocol")), "xmpp") {
			xmpp.Serve(w, r)
			return
		}
		ServeMatchmaker(w, r)
	})
}
