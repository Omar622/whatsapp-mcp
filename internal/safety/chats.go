package safety

import "strings"

// ParseChatList reads the --read-chat / WHATSAPP_MCP_CHATS value.
//
// Entries are separated by commas. An entry is either a bare chat id, or
// "Name=id|id" to label a chat. A person usually needs two ids, the phone one
// and the hidden @lid one, because WhatsApp can file the chat under either.
// It returns every id, and the label for each id that has one.
func ParseChatList(s string) (ids []string, names map[string]string) {
	names = map[string]string{}
	for _, entry := range strings.Split(s, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		name, list := "", entry
		if i := strings.LastIndex(entry, "="); i >= 0 {
			name, list = strings.TrimSpace(entry[:i]), entry[i+1:]
		}
		for _, id := range strings.Split(list, "|") {
			if id = strings.TrimSpace(id); id == "" {
				continue
			}
			ids = append(ids, id)
			if name != "" {
				names[id] = name
			}
		}
	}
	return ids, names
}
