package utils

import (
	"encoding/json"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
)

// ExtractGroupMentions keeps canonical community group IDs in wire order.
func ExtractGroupMentions(msg *waE2E.Message) []string {
	var groups []string
	seen := make(map[string]bool)
	for _, group := range ExtractContextInfo(UnwrapMessage(msg)).GetGroupMentions() {
		raw := group.GetGroupJID()
		jid, err := types.ParseJID(raw)
		if err == nil && jid.Server == types.GroupServer && jid.User != "" && jid.ToNonAD().String() == raw && !seen[raw] {
			groups = append(groups, raw)
			seen[raw] = true
		}
	}
	return groups
}

// ExtractContextMetadata persists reply and mention context independently.
// Empty replays keep previously stored metadata. History retains the original
// user JIDs (including LIDs) without guessing a phone-number mapping.
func ExtractContextMetadata(msg *waE2E.Message) string {
	contextInfo := ExtractContextInfo(UnwrapMessage(msg))
	metadata := struct {
		RepliedToID      string   `json:"replied_to_id,omitempty"`
		RepliedToSender  string   `json:"replied_to_sender,omitempty"`
		MentionedJIDs    []string `json:"mentioned_jids,omitempty"`
		MentionsEveryone bool     `json:"mentions_everyone,omitempty"`
		GroupMentions    []string `json:"group_mentions,omitempty"`
	}{
		RepliedToID:      contextInfo.GetStanzaID(),
		MentionsEveryone: MentionsEveryone(msg),
		GroupMentions:    ExtractGroupMentions(msg),
	}
	if metadata.RepliedToID != "" {
		metadata.RepliedToSender = contextInfo.GetParticipant()
	}
	seen := make(map[string]bool)
	for _, raw := range ExtractMentionedJIDs(msg) {
		jid, err := types.ParseJID(raw)
		if err != nil || jid.User == "" || (jid.Server != types.DefaultUserServer && jid.Server != types.HiddenUserServer) {
			continue
		}
		if id := jid.ToNonAD().String(); !seen[id] {
			metadata.MentionedJIDs = append(metadata.MentionedJIDs, id)
			seen[id] = true
		}
	}
	if metadata.RepliedToID == "" && !metadata.MentionsEveryone && len(metadata.MentionedJIDs) == 0 && len(metadata.GroupMentions) == 0 {
		return ""
	}
	encoded, _ := json.Marshal(metadata)
	return string(encoded)
}
