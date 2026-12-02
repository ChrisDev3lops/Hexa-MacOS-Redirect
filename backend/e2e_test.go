package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

const clientBasic = "basic ZWM2ODRiOGM2ODdmNDc5ZmFkZWEzY2IyYWQ4M2Y1YzY6ZTFmMzFjMjExZjI4NDEzMTg2MjYyZDM3YTEzZmM4NGQ="

type player struct {
	t         *testing.T
	base      string
	token     string
	accountID string
	name      string
	jid       string
	socket    *websocket.Conn
}

func call(t *testing.T, method, address, token, contentType string, body []byte) (int, map[string]any, string) {
	request, _ := http.NewRequest(method, address, bytes.NewReader(body))
	request.Header.Set("User-Agent", userAgent)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	if token != "" {
		request.Header.Set("Authorization", token)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(response.Body)
	parsed := map[string]any{}
	_ = json.Unmarshal(raw, &parsed)
	return response.StatusCode, parsed, string(raw)
}

func (p *player) json(method, path string, body any) (int, map[string]any, string) {
	data, _ := json.Marshal(body)
	return call(p.t, method, p.base+path, "bearer "+p.token, "application/json", data)
}

func login(t *testing.T, base, email string) *player {
	form := url.Values{"grant_type": {"password"}, "username": {email}, "password": {"anything"}}
	status, body, raw := call(t, "POST", base+"/account/api/oauth/token", clientBasic, "application/x-www-form-urlencoded", []byte(form.Encode()))
	if status != 200 || body["account_id"] == nil {
		t.Fatalf("login %s: %d %s", email, status, raw)
	}
	return &player{t: t, base: base, token: strings.TrimPrefix(body["access_token"].(string), "eg1~"), accountID: body["account_id"].(string), name: body["displayName"].(string)}
}

func (p *player) connect(xmppURL string) {
	dialer := websocket.Dialer{Subprotocols: []string{"xmpp"}}
	socket, _, err := dialer.Dial(xmppURL, nil)
	if err != nil {
		p.t.Fatal(err)
	}
	p.socket = socket
	p.send(`<open xmlns="urn:ietf:params:xml:ns:xmpp-framing" to="prod.ol.epicgames.com" version="1.0"/>`)
	p.expect("<open", "")
	p.expect("PLAIN", "")
	auth := base64.StdEncoding.EncodeToString([]byte("\x00" + p.accountID + "\x00" + p.token))
	p.send(`<auth mechanism="PLAIN" xmlns="urn:ietf:params:xml:ns:xmpp-sasl">` + auth + `</auth>`)
	p.expect("<success", "")
	p.send(`<open xmlns="urn:ietf:params:xml:ns:xmpp-framing" to="prod.ol.epicgames.com" version="1.0"/>`)
	p.expect("<open", "")
	p.expect("<bind", "")
	p.send(`<iq id="bind" type="set"><bind xmlns="urn:ietf:params:xml:ns:xmpp-bind"><resource>V2:Fortnite:WIN::TEST</resource></bind></iq>`)
	p.jid = p.accountID + "@prod.ol.epicgames.com/V2:Fortnite:WIN::TEST"
	p.expect("<jid>"+p.jid+"</jid>", "")
	p.send(`<iq id="session" type="set"><session xmlns="urn:ietf:params:xml:ns:xmpp-session"/></iq>`)
	p.expect(`id="session"`, "")
	p.send(`<presence><status>{"Status":"Lobby"}</status></presence>`)
}

func (p *player) send(stanza string) {
	if err := p.socket.WriteMessage(websocket.TextMessage, []byte(stanza)); err != nil {
		p.t.Fatal(err)
	}
}

func (p *player) expect(first, second string) string {
	deadline := time.Now().Add(5 * time.Second)
	for {
		_ = p.socket.SetReadDeadline(deadline)
		_, message, err := p.socket.ReadMessage()
		if err != nil {
			p.t.Fatalf("%s waiting for %q %q: %v", p.name, first, second, err)
		}
		text := string(message)
		if strings.Contains(text, first) && strings.Contains(text, second) {
			return text
		}
	}
}

func TestEndToEnd(t *testing.T) {
	base := os.Getenv("EVORA_E2E")
	if base == "" {
		t.Skip("set EVORA_E2E to a running Evora URL")
	}
	xmppURL := os.Getenv("EVORA_E2E_XMPP")

	form := url.Values{"email": {"launcher@evora.local"}, "password": {"x"}}
	status, body, raw := call(t, "POST", base+"/evora/login", "", "application/x-www-form-urlencoded", []byte(form.Encode()))
	if status != 200 || body["Status"] != "Success" || body["Username"] != "launcher" {
		t.Fatalf("launcher login: %d %s", status, raw)
	}

	alice := login(t, base, "alice@evora.local")
	bob := login(t, base, "bob@evora.local")
	again := login(t, base, "alice@evora.local")
	if again.accountID != alice.accountID {
		t.Fatalf("same email produced a new account")
	}

	path := "/fortnite/api/game/v2/profile/" + alice.accountID + "/client/"
	status, _, raw = alice.json("POST", path+"QueryProfile?profileId=athena&rvn=-1", map[string]any{})
	if status != 200 || !strings.Contains(raw, "fullProfileUpdate") || !strings.Contains(raw, "Evora0-loadout") {
		t.Fatalf("QueryProfile: %d %.300s", status, raw)
	}
	status, _, raw = alice.json("POST", path+"EquipBattleRoyaleCustomization?profileId=athena", map[string]any{"slotName": "Character", "itemToSlot": "AthenaCharacter:CID_029_Athena_Commando_F_Halloween"})
	if status != 200 || !strings.Contains(raw, "CID_029_Athena_Commando_F_Halloween") {
		t.Fatalf("Equip: %d %.300s", status, raw)
	}
	status, _, raw = alice.json("POST", path+"QueryProfile?profileId=common_core", map[string]any{})
	if status != 200 || !strings.Contains(raw, "Currency:MtxPurchased") {
		t.Fatalf("common_core: %d %.300s", status, raw)
	}
	form = url.Values{"email": {"alice@evora.local"}, "password": {"x"}}
	_, body, _ = call(t, "POST", base+"/evora/login", "", "application/x-www-form-urlencoded", []byte(form.Encode()))
	if !strings.Contains(body["Skin"].(string), "cid_029_athena_commando_f_halloween") {
		t.Fatalf("launcher skin did not follow the equipped outfit: %v", body)
	}

	alice.connect(xmppURL)
	bob.connect(xmppURL)

	status, _, raw = alice.json("POST", "/friends/api/v1/"+alice.accountID+"/friends/"+bob.accountID, nil)
	if status != 204 {
		t.Fatalf("friend request: %d %s", status, raw)
	}
	bob.expect("com.epicgames.friends.core.apiobjects.Friend", "PENDING")
	status, _, _ = bob.json("POST", "/friends/api/v1/"+bob.accountID+"/friends/"+alice.accountID, nil)
	if status != 204 {
		t.Fatalf("friend accept: %d", status)
	}
	alice.expect("com.epicgames.friends.core.apiobjects.Friend", "ACCEPTED")
	alice.expect("<presence", bob.accountID)
	_, _, raw = alice.json("GET", "/friends/api/v1/"+alice.accountID+"/summary", nil)
	if !strings.Contains(raw, bob.accountID) {
		t.Fatalf("summary missing bob: %s", raw)
	}

	alice.send(`<message to="` + bob.accountID + `@prod.ol.epicgames.com" type="chat"><body>hey bob</body></message>`)
	bob.expect("hey bob", `type="chat"`)

	status, party, raw := alice.json("POST", "/party/api/v1/Fortnite/parties", map[string]any{
		"config":    map[string]any{"join_confirmation": false, "joinability": "OPEN", "max_size": 16},
		"join_info": map[string]any{"connection": map[string]any{"id": alice.jid, "meta": map[string]any{}, "yield_leadership": false}, "meta": map[string]any{}},
		"meta":      map[string]any{"urn:epic:cfg:party-type-id_s": "default"},
	})
	if status != 200 || party["id"] == nil {
		t.Fatalf("create party: %d %s", status, raw)
	}
	partyID := party["id"].(string)

	status, _, raw = alice.json("POST", "/party/api/v1/Fortnite/parties/"+partyID+"/invites/"+bob.accountID+"?sendPing=true", map[string]any{"urn:epic:invite:platformdata_s": ""})
	if status != 204 {
		t.Fatalf("invite: %d %s", status, raw)
	}
	bob.expect("INITIAL_INVITE", partyID)
	bob.expect(".PING", alice.accountID)

	status, _, raw = bob.json("POST", "/party/api/v1/Fortnite/parties/"+partyID+"/members/"+bob.accountID+"/join", map[string]any{
		"connection": map[string]any{"id": bob.jid, "meta": map[string]any{}, "yield_leadership": false},
		"meta":       map[string]any{"urn:epic:member:dn_s": bob.name},
	})
	if status != 200 || !strings.Contains(raw, "JOINED") {
		t.Fatalf("join: %d %s", status, raw)
	}
	alice.expect("MEMBER_JOINED", bob.accountID)

	status, _, _ = bob.json("PATCH", "/party/api/v1/Fortnite/parties/"+partyID+"/members/"+bob.accountID+"/meta", map[string]any{"delete": []any{}, "update": map[string]any{"Default:Ready_s": "Ready"}, "revision": 0})
	if status != 204 {
		t.Fatalf("member meta: %d", status)
	}
	alice.expect("MEMBER_STATE_UPDATED", "Ready")

	room := "Party-" + partyID + "@muc.prod.ol.epicgames.com"
	alice.send(`<presence to="` + room + `/alice"><x xmlns="http://jabber.org/protocol/muc"/></presence>`)
	alice.expect(`code="110"`, "")
	bob.send(`<presence to="` + room + `/bob"><x xmlns="http://jabber.org/protocol/muc"/></presence>`)
	bob.expect(`code="110"`, "")
	alice.send(`<message to="` + room + `" type="groupchat"><body>gg</body></message>`)
	bob.expect(">gg<", "groupchat")

	status, _, _ = alice.json("POST", "/party/api/v1/Fortnite/parties/"+partyID+"/members/"+bob.accountID+"/promote", nil)
	if status != 204 {
		t.Fatalf("promote: %d", status)
	}
	bob.expect("MEMBER_NEW_CAPTAIN", bob.accountID)

	bob.socket.Close()
	alice.expect("MEMBER_LEFT", bob.accountID)
	alice.socket.Close()
}
