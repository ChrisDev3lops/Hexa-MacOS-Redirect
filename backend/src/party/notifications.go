package party

import (
	"evora/src/server"
	"evora/src/utils"
	"evora/src/xmpp"
)

type O = server.O

func notify(recipients []string, kind string, fields O) {
	body := append(O{}, fields...)
	body = append(body, server.KV{K: "ns", V: namespace}, server.KV{K: "sent", V: utils.ISO()}, server.KV{K: "type", V: notifyPrefix + kind})
	xmpp.SendMessageToMany(recipients, body)
}

func notifyMemberJoined(party *Party, member *Member) {
	notify(party.memberIDs(), "MEMBER_JOINED", O{
		{"account_id", member.AccountID},
		{"account_dn", displayName(member.AccountID)},
		{"connection", member.Connections[0]},
		{"joined_at", member.JoinedAt},
		{"member_state_updated", member.Meta},
		{"party_id", party.ID},
		{"revision", member.Revision},
		{"updated_at", member.UpdatedAt},
	})
}

func notifyMemberUpdated(party *Party, member *Member, updated map[string]any, removed []any) {
	if removed == nil {
		removed = []any{}
	}
	notify(party.memberIDs(), "MEMBER_STATE_UPDATED", O{
		{"account_id", member.AccountID},
		{"account_dn", displayName(member.AccountID)},
		{"member_state_removed", removed},
		{"member_state_updated", updated},
		{"member_state_overridden", O{}},
		{"party_id", party.ID},
		{"updated_at", member.UpdatedAt},
		{"revision", member.Revision},
		{"joined_at", member.JoinedAt},
	})
}

func notifyPartyUpdated(party *Party, updated map[string]any, removed []any) {
	if removed == nil {
		removed = []any{}
	}
	captainID := ""
	if captain := party.captain(); captain != nil {
		captainID = captain.AccountID
	}
	notify(party.memberIDs(), "PARTY_UPDATED", O{
		{"captain_id", captainID},
		{"created_at", party.CreatedAt},
		{"invite_ttl_seconds", party.Config["invite_ttl"]},
		{"max_number_of_members", party.Config["max_size"]},
		{"party_id", party.ID},
		{"party_privacy_type", party.Config["joinability"]},
		{"party_state_overriden", O{}},
		{"party_state_removed", removed},
		{"party_state_updated", updated},
		{"party_sub_type", party.Config["sub_type"]},
		{"party_type", party.Config["type"]},
		{"revision", party.Revision},
		{"updated_at", party.UpdatedAt},
	})
}

func notifyMemberLeft(recipients []string, party *Party, accountID string, kicked bool) {
	kind := "MEMBER_LEFT"
	if kicked {
		kind = "MEMBER_KICKED"
	}
	notify(recipients, kind, O{
		{"account_id", accountID},
		{"member_state_update", O{}},
		{"party_id", party.ID},
		{"revision", party.Revision},
	})
}

func notifyNewCaptain(party *Party, accountID string) {
	notify(party.memberIDs(), "MEMBER_NEW_CAPTAIN", O{
		{"account_id", accountID},
		{"account_dn", displayName(accountID)},
		{"member_state_update", O{}},
		{"party_id", party.ID},
		{"revision", party.Revision},
	})
}

func notifyInvite(party *Party, invite *Invite) {
	notify([]string{invite.SentTo}, "INITIAL_INVITE", O{
		{"meta", invite.Meta},
		{"party_id", party.ID},
		{"inviter_id", invite.SentBy},
		{"inviter_dn", displayName(invite.SentBy)},
		{"invitee_id", invite.SentTo},
		{"sent_at", invite.SentAt},
		{"updated_at", invite.UpdatedAt},
		{"friends_ids", party.memberIDs()},
		{"members_count", len(party.Members)},
	})
}

func notifyInviteCancelled(party *Party, invite *Invite) {
	notify([]string{invite.SentTo}, "INVITE_CANCELLED", O{
		{"meta", invite.Meta},
		{"party_id", party.ID},
		{"inviter_id", invite.SentBy},
		{"inviter_dn", displayName(invite.SentBy)},
		{"invitee_id", invite.SentTo},
		{"cancelation_reason", "CANCELED_BY_INVITER"},
		{"sent_at", invite.SentAt},
		{"updated_at", utils.ISO()},
		{"expires_at", invite.ExpiresAt},
	})
}

func notifyInviteDeclined(party *Party, invite *Invite) {
	notify(party.memberIDs(), "INVITE_DECLINED", O{
		{"party_id", party.ID},
		{"inviter_id", invite.SentBy},
		{"invitee_id", invite.SentTo},
		{"invitee_dn", displayName(invite.SentTo)},
		{"sent_at", invite.SentAt},
		{"updated_at", utils.ISO()},
		{"expires_at", invite.ExpiresAt},
	})
}

func notifyPing(ping *Ping) {
	notify([]string{ping.SentTo}, "PING", O{
		{"pinger_id", ping.SentBy},
		{"pinger_dn", displayName(ping.SentBy)},
		{"pingee_id", ping.SentTo},
		{"expires", ping.ExpiresAt},
		{"meta", ping.Meta},
	})
}

func notifyIntention(intention *Intention) {
	notify([]string{intention.RequesteeID}, "INITIAL_INTENTION", O{
		{"requester_id", intention.RequesterID},
		{"requester_dn", displayName(intention.RequesterID)},
		{"requester_pl", "win"},
		{"requester_pl_dn", "PC"},
		{"requestee_id", intention.RequesteeID},
		{"meta", intention.Meta},
		{"expires_at", intention.ExpiresAt},
		{"sent_at", intention.SentAt},
	})
}
