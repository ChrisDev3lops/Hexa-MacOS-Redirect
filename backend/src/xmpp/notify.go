package xmpp

import (
	"encoding/json"

	"evora/src/utils"
)

var disconnectListeners []func(accountID string)

func OnDisconnect(listener func(accountID string)) {
	disconnectListeners = append(disconnectListeners, listener)
}

func IsOnline(accountID string) bool { return hub.get(accountID) != nil }

func OnlineCount() int {
	hub.lock.RLock()
	defer hub.lock.RUnlock()
	return len(hub.clients)
}

func SendMessage(accountID string, body any) {
	client := hub.get(accountID)
	if client == nil {
		return
	}
	data, err := json.Marshal(body)
	if err != nil {
		return
	}
	client.Send(E("message").A("from", AdminJID).A("xmlns", nsClient).A("to", client.JID).A("id", utils.ID()).
		Add(E("body").T(string(data))).String())
}

func SendMessageToMany(accountIDs []string, body any) {
	for _, id := range accountIDs {
		SendMessage(id, body)
	}
}

func ExchangePresence(accountID, otherID string) {
	first, second := hub.get(accountID), hub.get(otherID)
	if first == nil || second == nil {
		return
	}
	if second.presence != nil {
		first.Send(second.presenceFor(first, false))
	}
	if first.presence != nil {
		second.Send(first.presenceFor(second, false))
	}
}

func RemovePresence(accountID, otherID string) {
	first, second := hub.get(accountID), hub.get(otherID)
	if first == nil || second == nil {
		return
	}
	first.Send(second.presenceFor(first, true))
	second.Send(first.presenceFor(second, true))
}
