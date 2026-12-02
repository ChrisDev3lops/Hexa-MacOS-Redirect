package friends

import (
	"net/http"
	"strings"

	"evora/src/database"
	"evora/src/server"
	"evora/src/utils"
	"evora/src/xmpp"
)

type O = server.O

const (
	friendType        = "com.epicgames.friends.core.apiobjects.Friend"
	friendRemovalType = "com.epicgames.friends.core.apiobjects.FriendRemoval"
	blockType         = "com.epicgames.friends.core.apiobjects.BlockListEntryAdded"
	unblockType       = "com.epicgames.friends.core.apiobjects.BlockListEntryRemoved"
	maxAliasLength    = 16
	maxNoteLength     = 255
)

func Register(app *server.App) {
	app.GET("/friends/api/v1/:accountId/summary", summary)
	app.GET("/friends/api/public/friends/:accountId", publicFriends)
	app.GET("/friends/api/v1/:accountId/friends", acceptedList)
	app.GET("/friends/api/v1/:accountId/incoming", incomingList)
	app.GET("/friends/api/v1/:accountId/outgoing", outgoingList)
	app.GET("/friends/api/v1/:accountId/suggested", emptyList)
	app.GET("/friends/api/v1/:accountId/blocklist", blockList)
	app.GET("/epic/friends/v1/:accountId/blocklist", blockList)
	app.GET("/friends/api/public/blocklist/:accountId", publicBlockList)
	app.GET("/friends/api/v1/:accountId/settings", settings)
	app.PUT("/friends/api/v1/:accountId/settings", settings)
	app.GET("/friends/api/v1/:accountId/recent/fortnite", emptyList)
	app.GET("/friends/api/public/list/fortnite/:accountId/recentPlayers", emptyList)
	app.GET("/friends/api/v1/:accountId/friends/:friendId", friendInfo)

	app.POST("/friends/api/v1/:accountId/friends/:friendId", addFriend)
	app.POST("/friends/api/public/friends/:accountId/:friendId", addFriend)
	app.DELETE("/friends/api/v1/:accountId/friends/:friendId", removeFriend)
	app.DELETE("/friends/api/public/friends/:accountId/:friendId", removeFriend)
	app.DELETE("/friends/api/v1/:accountId/friends", clearFriends)

	app.POST("/friends/api/v1/:accountId/blocklist/:friendId", blockUser)
	app.POST("/friends/api/public/blocklist/:accountId/:friendId", blockUser)
	app.DELETE("/friends/api/v1/:accountId/blocklist/:friendId", unblockUser)
	app.DELETE("/friends/api/public/blocklist/:accountId/:friendId", unblockUser)

	app.PUT("/friends/api/v1/:accountId/friends/:friendId/alias", setAlias)
	app.DELETE("/friends/api/v1/:accountId/friends/:friendId/alias", clearAlias)
	app.PUT("/friends/api/v1/:accountId/friends/:friendId/note", setNote)
	app.DELETE("/friends/api/v1/:accountId/friends/:friendId/note", clearNote)
}

func friendError(c *server.Ctx, status int, code, message string) {
	c.JSON(O{
		{"errorCode", code},
		{"errorMessage", message},
		{"messageVars", []string{}},
		{"numericErrorCode", status},
		{"originatingService", "friends"},
		{"intent", "prod"},
	}, status)
}

func emptyList(c *server.Ctx) { c.JSON([]any{}) }

func settings(c *server.Ctx) {
	c.JSON(O{{"acceptInvites", "public"}, {"mutualPrivacy", "ALL"}})
}

func load(c *server.Ctx, accountID string) *database.FriendsDoc {
	doc, err := database.GetFriends(accountID)
	if err != nil {
		c.Error(err)
		return nil
	}
	return doc
}

func find(list []database.FriendEntry, accountID string) int {
	for i, entry := range list {
		if entry.AccountID == accountID {
			return i
		}
	}
	return -1
}

func without(list []database.FriendEntry, accountID string) []database.FriendEntry {
	kept := []database.FriendEntry{}
	for _, entry := range list {
		if entry.AccountID != accountID {
			kept = append(kept, entry)
		}
	}
	return kept
}

func friendView(entry database.FriendEntry) O {
	return O{
		{"accountId", entry.AccountID},
		{"groups", []any{}},
		{"mutual", 0},
		{"alias", entry.Alias},
		{"note", entry.Note},
		{"favorite", entry.Favorite},
		{"created", entry.Created},
	}
}

func requestView(entry database.FriendEntry) O {
	return O{{"accountId", entry.AccountID}, {"mutual", 0}, {"favorite", entry.Favorite}, {"created", entry.Created}}
}

func views(list []database.FriendEntry, view func(database.FriendEntry) O) []O {
	out := make([]O, 0, len(list))
	for _, entry := range list {
		out = append(out, view(entry))
	}
	return out
}

func summary(c *server.Ctx) {
	doc := load(c, c.Param("accountId"))
	if doc == nil {
		return
	}
	blocked := make([]O, 0, len(doc.List.Blocked))
	for _, entry := range doc.List.Blocked {
		blocked = append(blocked, O{{"accountId", entry.AccountID}})
	}
	c.JSON(O{
		{"friends", views(doc.List.Accepted, friendView)},
		{"incoming", views(doc.List.Incoming, requestView)},
		{"outgoing", views(doc.List.Outgoing, requestView)},
		{"suggested", []any{}},
		{"blocklist", blocked},
		{"settings", O{{"acceptInvites", "public"}}},
	})
}

func publicEntry(entry database.FriendEntry, status, direction string) O {
	return O{
		{"accountId", entry.AccountID},
		{"status", status},
		{"direction", direction},
		{"created", entry.Created},
		{"favorite", entry.Favorite},
	}
}

func publicFriends(c *server.Ctx) {
	doc := load(c, c.Param("accountId"))
	if doc == nil {
		return
	}
	out := []O{}
	for _, entry := range doc.List.Accepted {
		out = append(out, publicEntry(entry, "ACCEPTED", "OUTBOUND"))
	}
	for _, entry := range doc.List.Incoming {
		out = append(out, publicEntry(entry, "PENDING", "INBOUND"))
	}
	for _, entry := range doc.List.Outgoing {
		out = append(out, publicEntry(entry, "PENDING", "OUTBOUND"))
	}
	c.JSON(out)
}

func acceptedList(c *server.Ctx) {
	if doc := load(c, c.Param("accountId")); doc != nil {
		c.JSON(views(doc.List.Accepted, friendView))
	}
}

func incomingList(c *server.Ctx) {
	if doc := load(c, c.Param("accountId")); doc != nil {
		c.JSON(views(doc.List.Incoming, requestView))
	}
}

func outgoingList(c *server.Ctx) {
	if doc := load(c, c.Param("accountId")); doc != nil {
		c.JSON(views(doc.List.Outgoing, requestView))
	}
}

func blockList(c *server.Ctx) {
	doc := load(c, c.Param("accountId"))
	if doc == nil {
		return
	}
	out := make([]O, 0, len(doc.List.Blocked))
	for _, entry := range doc.List.Blocked {
		out = append(out, O{{"accountId", entry.AccountID}, {"created", entry.Created}})
	}
	c.JSON(out)
}

func publicBlockList(c *server.Ctx) {
	doc := load(c, c.Param("accountId"))
	if doc == nil {
		return
	}
	ids := make([]string, 0, len(doc.List.Blocked))
	for _, entry := range doc.List.Blocked {
		ids = append(ids, entry.AccountID)
	}
	c.JSON(O{{"blockedUsers", ids}})
}

func friendInfo(c *server.Ctx) {
	doc := load(c, c.Param("accountId"))
	if doc == nil {
		return
	}
	if i := find(doc.List.Accepted, c.Param("friendId")); i >= 0 {
		c.JSON(friendView(doc.List.Accepted[i]))
		return
	}
	friendError(c, http.StatusNotFound, "errors.com.epicgames.friends.friendship_not_found", "Friendship between "+c.Param("accountId")+" and "+c.Param("friendId")+" does not exist")
}

func notifyFriend(recipient, otherID, status, direction, created string) {
	xmpp.SendMessage(recipient, O{
		{"payload", O{
			{"accountId", otherID},
			{"status", status},
			{"direction", direction},
			{"created", created},
			{"favorite", false},
		}},
		{"type", friendType},
		{"timestamp", utils.ISO()},
	})
}

func notifyRemoval(recipient, otherID, reason string) {
	xmpp.SendMessage(recipient, O{
		{"payload", O{{"accountId", otherID}, {"reason", reason}}},
		{"type", friendRemovalType},
		{"timestamp", utils.ISO()},
	})
}

func addFriend(c *server.Ctx) {
	accountID, friendID := c.Param("accountId"), c.Param("friendId")
	if accountID == friendID {
		friendError(c, http.StatusBadRequest, "errors.com.epicgames.friends.self_friendship", "You cannot be friend with yourself")
		return
	}
	if _, err := database.UserByID(friendID); err != nil {
		friendError(c, http.StatusNotFound, "errors.com.epicgames.friends.account_not_found", "Account "+friendID+" does not exist")
		return
	}
	mine, theirs := load(c, accountID), load(c, friendID)
	if mine == nil || theirs == nil {
		return
	}
	if find(mine.List.Accepted, friendID) >= 0 {
		friendError(c, http.StatusConflict, "errors.com.epicgames.friends.duplicate_friendship", "Friendship between "+accountID+" and "+friendID+" already exists")
		return
	}
	if find(theirs.List.Blocked, accountID) >= 0 || find(mine.List.Blocked, friendID) >= 0 {
		friendError(c, http.StatusForbidden, "errors.com.epicgames.friends.friendship_blocked", "Friendship between "+accountID+" and "+friendID+" is blocked")
		return
	}

	now := utils.ISO()
	if find(mine.List.Incoming, friendID) >= 0 {
		mine.List.Incoming = without(mine.List.Incoming, friendID)
		theirs.List.Outgoing = without(theirs.List.Outgoing, accountID)
		mine.List.Accepted = append(mine.List.Accepted, database.FriendEntry{AccountID: friendID, Created: now})
		theirs.List.Accepted = append(theirs.List.Accepted, database.FriendEntry{AccountID: accountID, Created: now})
		if !save(c, mine, theirs) {
			return
		}
		notifyFriend(accountID, friendID, "ACCEPTED", "OUTBOUND", now)
		notifyFriend(friendID, accountID, "ACCEPTED", "OUTBOUND", now)
		xmpp.ExchangePresence(accountID, friendID)
		c.NoContent()
		return
	}

	if find(mine.List.Outgoing, friendID) < 0 {
		mine.List.Outgoing = append(mine.List.Outgoing, database.FriendEntry{AccountID: friendID, Created: now})
		theirs.List.Incoming = append(theirs.List.Incoming, database.FriendEntry{AccountID: accountID, Created: now})
		if !save(c, mine, theirs) {
			return
		}
		notifyFriend(accountID, friendID, "PENDING", "OUTBOUND", now)
		notifyFriend(friendID, accountID, "PENDING", "INBOUND", now)
	}
	c.NoContent()
}

func save(c *server.Ctx, docs ...*database.FriendsDoc) bool {
	for _, doc := range docs {
		if err := database.SaveFriends(doc); err != nil {
			c.Error(err)
			return false
		}
	}
	return true
}

func unlink(mine, theirs *database.FriendsDoc) bool {
	accountID, friendID := mine.AccountID, theirs.AccountID
	wasFriend := find(mine.List.Accepted, friendID) >= 0
	mine.List.Accepted = without(mine.List.Accepted, friendID)
	mine.List.Incoming = without(mine.List.Incoming, friendID)
	mine.List.Outgoing = without(mine.List.Outgoing, friendID)
	theirs.List.Accepted = without(theirs.List.Accepted, accountID)
	theirs.List.Incoming = without(theirs.List.Incoming, accountID)
	theirs.List.Outgoing = without(theirs.List.Outgoing, accountID)
	return wasFriend
}

func removeFriend(c *server.Ctx) {
	accountID, friendID := c.Param("accountId"), c.Param("friendId")
	mine, theirs := load(c, accountID), load(c, friendID)
	if mine == nil || theirs == nil {
		return
	}
	wasFriend := unlink(mine, theirs)
	if !save(c, mine, theirs) {
		return
	}
	notifyRemoval(accountID, friendID, "DELETED")
	notifyRemoval(friendID, accountID, "DELETED")
	if wasFriend {
		xmpp.RemovePresence(accountID, friendID)
	}
	c.NoContent()
}

func clearFriends(c *server.Ctx) {
	accountID := c.Param("accountId")
	mine := load(c, accountID)
	if mine == nil {
		return
	}
	for _, entry := range append([]database.FriendEntry{}, mine.List.Accepted...) {
		theirs := load(c, entry.AccountID)
		if theirs == nil {
			return
		}
		unlink(mine, theirs)
		if !save(c, theirs) {
			return
		}
		notifyRemoval(entry.AccountID, accountID, "DELETED")
		xmpp.RemovePresence(accountID, entry.AccountID)
	}
	if save(c, mine) {
		c.NoContent()
	}
}

func blockUser(c *server.Ctx) {
	accountID, friendID := c.Param("accountId"), c.Param("friendId")
	mine, theirs := load(c, accountID), load(c, friendID)
	if mine == nil || theirs == nil {
		return
	}
	wasFriend := unlink(mine, theirs)
	if find(mine.List.Blocked, friendID) < 0 {
		mine.List.Blocked = append(mine.List.Blocked, database.FriendEntry{AccountID: friendID, Created: utils.ISO()})
	}
	if !save(c, mine, theirs) {
		return
	}
	if wasFriend {
		notifyRemoval(accountID, friendID, "DELETED")
		notifyRemoval(friendID, accountID, "DELETED")
		xmpp.RemovePresence(accountID, friendID)
	}
	xmpp.SendMessage(accountID, O{{"payload", O{{"accountId", friendID}}}, {"type", blockType}, {"timestamp", utils.ISO()}})
	c.NoContent()
}

func unblockUser(c *server.Ctx) {
	accountID, friendID := c.Param("accountId"), c.Param("friendId")
	mine := load(c, accountID)
	if mine == nil {
		return
	}
	mine.List.Blocked = without(mine.List.Blocked, friendID)
	if !save(c, mine) {
		return
	}
	xmpp.SendMessage(accountID, O{{"payload", O{{"accountId", friendID}}}, {"type", unblockType}, {"timestamp", utils.ISO()}})
	c.NoContent()
}

func updateEntry(c *server.Ctx, apply func(entry *database.FriendEntry)) {
	mine := load(c, c.Param("accountId"))
	if mine == nil {
		return
	}
	i := find(mine.List.Accepted, c.Param("friendId"))
	if i < 0 {
		friendError(c, http.StatusNotFound, "errors.com.epicgames.friends.friendship_not_found", "Friendship does not exist")
		return
	}
	apply(&mine.List.Accepted[i])
	if save(c, mine) {
		c.NoContent()
	}
}

func bodyText(c *server.Ctx, limit int) (string, bool) {
	text := strings.TrimSpace(string(c.Body()))
	if len(text) > limit {
		friendError(c, http.StatusBadRequest, "errors.com.epicgames.validation.validation_failed", "Value is too long")
		return "", false
	}
	return text, true
}

func setAlias(c *server.Ctx) {
	if alias, ok := bodyText(c, maxAliasLength); ok {
		updateEntry(c, func(entry *database.FriendEntry) { entry.Alias = alias })
	}
}

func clearAlias(c *server.Ctx) {
	updateEntry(c, func(entry *database.FriendEntry) { entry.Alias = "" })
}

func setNote(c *server.Ctx) {
	if note, ok := bodyText(c, maxNoteLength); ok {
		updateEntry(c, func(entry *database.FriendEntry) { entry.Note = note })
	}
}

func clearNote(c *server.Ctx) {
	updateEntry(c, func(entry *database.FriendEntry) { entry.Note = "" })
}
