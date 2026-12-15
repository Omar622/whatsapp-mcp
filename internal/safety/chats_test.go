package safety

import (
	"reflect"
	"testing"
)

func TestParseChatList(t *testing.T) {
	ids, names := ParseChatList(" Team=1@g.us , Sara Ali=2@s.whatsapp.net|3@lid,4@lid,, ")

	if want := []string{"1@g.us", "2@s.whatsapp.net", "3@lid", "4@lid"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("ids: want %v, got %v", want, ids)
	}
	want := map[string]string{"1@g.us": "Team", "2@s.whatsapp.net": "Sara Ali", "3@lid": "Sara Ali"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("names: want %v, got %v", want, names)
	}
}
