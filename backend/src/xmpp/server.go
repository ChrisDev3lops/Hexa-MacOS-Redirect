package xmpp

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"evora/src/config"
	"evora/src/database"
	"evora/src/managers"
	"evora/src/utils"
)

const (
	writeTimeout     = 10 * time.Second
	socketBufferSize = 4096
)

type Client struct {
	conn          *websocket.Conn
	writeLock     sync.Mutex
	AccountID     string
	DisplayName   string
	Token         string
	Resource      string
	JID           string
	Authenticated bool
	presence      *Node
	rooms         map[string]bool
}

type Hub struct {
	lock    sync.RWMutex
	clients map[string]*Client
	rooms   map[string]map[string]*Client
}

var hub = &Hub{clients: map[string]*Client{}, rooms: map[string]map[string]*Client{}}

var Upgrader = websocket.Upgrader{
	Subprotocols:    []string{"xmpp"},
	CheckOrigin:     func(*http.Request) bool { return true },
	ReadBufferSize:  socketBufferSize,
	WriteBufferSize: socketBufferSize,
}

func (c *Client) Send(stanza string) {
	c.writeLock.Lock()
	defer c.writeLock.Unlock()
	_ = c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
	if err := c.conn.WriteMessage(websocket.TextMessage, []byte(stanza)); err != nil {
		return
	}
	if config.Get().LogXMPP {
		utils.LogXMPP("-> " + c.AccountID + " " + stanza)
	}
}

func (c *Client) close() {
	c.Send(E("close").A("xmlns", nsFraming).String())
	_ = c.conn.Close()
}

func Serve(w http.ResponseWriter, r *http.Request) {
	conn, err := Upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	client := &Client{conn: conn, rooms: map[string]bool{}}
	defer client.disconnect()

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if config.Get().LogXMPP {
			utils.LogXMPP("<- " + client.AccountID + " " + string(data))
		}
		node, err := Parse(data)
		if err != nil {
			continue
		}
		if !client.handle(node) {
			return
		}
	}
}

func (c *Client) handle(node *Node) bool {
	switch node.Name() {
	case "open":
		c.handleOpen()
	case "auth":
		return c.handleAuth(node)
	case "iq":
		c.handleIQ(node)
	case "presence":
		if c.ready() {
			c.handlePresence(node)
		}
	case "message":
		if c.ready() {
			c.handleMessage(node)
		}
	case "close":
		c.close()
		return false
	}
	return true
}

func (c *Client) ready() bool { return c.Authenticated && c.JID != "" }

func (c *Client) handleOpen() {
	c.Send(E("open").
		A("xmlns", nsFraming).
		A("from", Domain).
		A("id", utils.ID()).
		A("version", "1.0").
		A("xml:lang", "en").String())

	features := E("stream:features").A("xmlns:stream", "http://etherx.jabber.org/streams")
	if c.Authenticated {
		features.Add(
			E("ver").A("xmlns", "urn:xmpp:features:rosterver"),
			E("starttls").A("xmlns", "urn:ietf:params:xml:ns:xmpp-tls"),
			E("bind").A("xmlns", nsBind),
			E("compression").A("xmlns", "http://jabber.org/features/compress").Add(E("method").T("zlib")),
			E("session").A("xmlns", nsSession),
		)
	} else {
		features.Add(
			E("mechanisms").A("xmlns", nsSASL).Add(E("mechanism").T("PLAIN")),
			E("ver").A("xmlns", "urn:xmpp:features:rosterver"),
			E("starttls").A("xmlns", "urn:ietf:params:xml:ns:xmpp-tls"),
			E("compression").A("xmlns", "http://jabber.org/features/compress").Add(E("method").T("zlib")),
			E("auth").A("xmlns", "http://jabber.org/features/iq-auth"),
		)
	}
	c.Send(features.String())
}

func (c *Client) fail() bool {
	c.Send(E("failure").A("xmlns", nsSASL).Add(E("not-authorized"), E("text").A("xml:lang", "eng").T("Password not verified")).String())
	c.close()
	return false
}

func (c *Client) handleAuth(node *Node) bool {
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(node.Text))
	if err != nil {
		return c.fail()
	}
	parts := strings.Split(string(decoded), "\x00")
	if len(parts) != 3 {
		return c.fail()
	}
	accountID, token := parts[1], parts[2]
	if managers.AccountFromToken(token) != accountID {
		return c.fail()
	}
	user, err := database.UserByID(accountID)
	if err != nil || user.Banned {
		return c.fail()
	}
	c.AccountID = user.AccountID
	c.DisplayName = user.Username
	c.Token = token
	c.Authenticated = true
	c.Send(E("success").A("xmlns", nsSASL).String())
	utils.LogXMPP(c.DisplayName + " logged in")
	return true
}

func (c *Client) iqResult(id string, children ...*Element) {
	iq := E("iq").A("type", "result").A("id", id).A("xmlns", nsClient)
	if c.JID != "" {
		iq.A("to", c.JID)
	}
	iq.A("from", Domain)
	c.Send(iq.Add(children...).String())
}

func (c *Client) handleIQ(node *Node) {
	id := node.Attr("id")
	switch {
	case node.Child("bind") != nil:
		if !c.Authenticated {
			return
		}
		resource := node.Child("bind").ChildText("resource")
		if resource == "" {
			resource = "V2:Fortnite:WIN::" + utils.ID()
		}
		c.Resource = resource
		c.JID = c.AccountID + "@" + Domain + "/" + resource
		hub.register(c)
		c.Send(E("iq").A("to", c.JID).A("id", id).A("xmlns", nsClient).A("type", "result").
			Add(E("bind").A("xmlns", nsBind).Add(E("jid").T(c.JID))).String())
	case node.Child("session") != nil:
		c.iqResult(id)
		c.sendFriendPresences()
	default:
		c.iqResult(id)
	}
}

func (c *Client) handleMessage(node *Node) {
	body := node.ChildText("body")
	to := node.Attr("to")
	switch node.Attr("type") {
	case "chat":
		target := hub.get(AccountFromJID(to))
		if target == nil || body == "" || !areFriends(c.AccountID, target.AccountID) {
			return
		}
		target.Send(E("message").A("to", target.JID).A("from", c.JID).A("xmlns", nsClient).A("type", "chat").
			Add(E("body").T(body)).String())
	case "groupchat":
		room := AccountFromJID(to)
		if !c.rooms[room] || body == "" {
			return
		}
		for _, member := range hub.roomMembers(room) {
			member.Send(E("message").A("to", member.JID).A("from", room+"@"+MUCDomain+"/"+nickname(c)).
				A("xmlns", nsClient).A("type", "groupchat").Add(E("body").T(body)).String())
		}
	default:
		if to == "" || body == "" {
			return
		}
		var parsed map[string]any
		if json.Unmarshal([]byte(body), &parsed) != nil {
			return
		}
		target := hub.get(AccountFromJID(to))
		if target == nil {
			return
		}
		target.Send(E("message").A("from", c.JID).A("id", node.Attr("id")).A("to", target.JID).A("xmlns", nsClient).
			Add(E("body").T(body)).String())
	}
}

func nickname(c *Client) string { return c.DisplayName + ":" + c.AccountID + ":" + c.Resource }

func (c *Client) handlePresence(node *Node) {
	to := node.Attr("to")
	if strings.HasSuffix(BareJID(to), "@"+MUCDomain) {
		room := AccountFromJID(to)
		if node.Attr("type") == "unavailable" {
			c.leaveRoom(room)
		} else {
			c.joinRoom(room)
		}
		return
	}
	if node.Attr("type") == "unavailable" {
		c.presence = nil
		c.broadcastPresence(true)
		return
	}
	c.presence = node
	c.broadcastPresence(false)
}

func (c *Client) presenceFor(target *Client, offline bool) string {
	stanza := E("presence").A("to", target.JID).A("xmlns", nsClient).A("from", c.JID)
	if offline || c.presence == nil {
		return stanza.A("type", "unavailable").String()
	}
	stanza.A("type", "available")
	if show := c.presence.ChildText("show"); show != "" {
		stanza.Add(E("show").T(show))
	}
	stanza.Add(E("status").T(c.presence.ChildText("status")))
	return stanza.String()
}

func (c *Client) broadcastPresence(offline bool) {
	for _, friendID := range acceptedFriends(c.AccountID) {
		if friend := hub.get(friendID); friend != nil {
			friend.Send(c.presenceFor(friend, offline))
		}
	}
}

func (c *Client) sendFriendPresences() {
	for _, friendID := range acceptedFriends(c.AccountID) {
		if friend := hub.get(friendID); friend != nil && friend.presence != nil {
			c.Send(friend.presenceFor(c, false))
		}
	}
}

func roomPresence(from, to, role string, statuses []string, unavailable bool) string {
	item := E("item").A("affiliation", "none").A("role", role)
	x := E("x").A("xmlns", nsMUCUser).Add(item)
	for _, code := range statuses {
		x.Add(E("status").A("code", code))
	}
	stanza := E("presence").A("to", to).A("from", from).A("xmlns", nsClient)
	if unavailable {
		stanza.A("type", "unavailable")
	}
	return stanza.Add(x).String()
}

func (c *Client) joinRoom(room string) {
	if c.rooms[room] {
		return
	}
	members := hub.joinRoom(room, c)
	c.rooms[room] = true
	self := room + "@" + MUCDomain + "/" + nickname(c)
	for _, member := range members {
		if member.AccountID == c.AccountID {
			continue
		}
		c.Send(roomPresence(room+"@"+MUCDomain+"/"+nickname(member), c.JID, "participant", nil, false))
		member.Send(roomPresence(self, member.JID, "participant", nil, false))
	}
	c.Send(roomPresence(self, c.JID, "participant", []string{"110", "100", "170", "201"}, false))
}

func (c *Client) leaveRoom(room string) {
	if !c.rooms[room] {
		return
	}
	delete(c.rooms, room)
	self := room + "@" + MUCDomain + "/" + nickname(c)
	for _, member := range hub.leaveRoom(room, c.AccountID) {
		member.Send(roomPresence(self, member.JID, "none", nil, true))
	}
	c.Send(roomPresence(self, c.JID, "none", []string{"110"}, true))
}

func (c *Client) disconnect() {
	if c.AccountID == "" || hub.get(c.AccountID) != c {
		_ = c.conn.Close()
		return
	}
	for room := range c.rooms {
		c.leaveRoom(room)
	}
	hub.unregister(c)
	c.broadcastPresence(true)
	_ = c.conn.Close()
	utils.LogXMPP(c.DisplayName + " logged out")
	for _, listener := range disconnectListeners {
		listener(c.AccountID)
	}
}

func (h *Hub) register(c *Client) {
	h.lock.Lock()
	previous := h.clients[c.AccountID]
	h.clients[c.AccountID] = c
	h.lock.Unlock()
	if previous != nil && previous != c {
		previous.close()
	}
}

func (h *Hub) unregister(c *Client) {
	h.lock.Lock()
	defer h.lock.Unlock()
	if h.clients[c.AccountID] == c {
		delete(h.clients, c.AccountID)
	}
}

func (h *Hub) get(accountID string) *Client {
	h.lock.RLock()
	defer h.lock.RUnlock()
	return h.clients[accountID]
}

func (h *Hub) joinRoom(room string, c *Client) []*Client {
	h.lock.Lock()
	defer h.lock.Unlock()
	if h.rooms[room] == nil {
		h.rooms[room] = map[string]*Client{}
	}
	h.rooms[room][c.AccountID] = c
	members := make([]*Client, 0, len(h.rooms[room]))
	for _, member := range h.rooms[room] {
		members = append(members, member)
	}
	return members
}

func (h *Hub) leaveRoom(room, accountID string) []*Client {
	h.lock.Lock()
	defer h.lock.Unlock()
	delete(h.rooms[room], accountID)
	members := make([]*Client, 0, len(h.rooms[room]))
	for _, member := range h.rooms[room] {
		members = append(members, member)
	}
	if len(h.rooms[room]) == 0 {
		delete(h.rooms, room)
	}
	return members
}

func (h *Hub) roomMembers(room string) []*Client {
	h.lock.RLock()
	defer h.lock.RUnlock()
	members := make([]*Client, 0, len(h.rooms[room]))
	for _, member := range h.rooms[room] {
		members = append(members, member)
	}
	return members
}

func acceptedFriends(accountID string) []string {
	doc, err := database.GetFriends(accountID)
	if err != nil {
		return nil
	}
	ids := make([]string, 0, len(doc.List.Accepted))
	for _, friend := range doc.List.Accepted {
		ids = append(ids, friend.AccountID)
	}
	return ids
}

func areFriends(accountID, otherID string) bool {
	for _, id := range acceptedFriends(accountID) {
		if id == otherID {
			return true
		}
	}
	return false
}
