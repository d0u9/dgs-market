package market

import (
	"encoding/json/v2"
	"strings"
	"testing"
)

// TestDecode: an error says where, never the value that was sent.
func TestDecode(t *testing.T) {
	const sent = "hunter2"
	for name, raw := range map[string]string{
		"time":     `{"items":[{"as_of":"` + sent + `"}]}`,
		"number":   `{"items":[{"price":"` + sent + `"}]}`,
		"not JSON": sent,
	} {
		var into struct {
			Items []Quote `json:"items"`
		}
		err := Decode([]byte(raw), &into, json.RejectUnknownMembers(true))
		if err == nil || strings.Contains(err.Error(), sent) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
