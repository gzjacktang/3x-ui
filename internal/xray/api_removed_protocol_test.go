package xray

import "testing"

func TestRemovedInboundAccount(t *testing.T) {
	for _, p := range []string{"mtproto", "wireguard"} {
		account, err := buildUserAccount(p, map[string]any{"publicKey": "old-key"})
		if err != nil || account != nil {
			t.Fatalf("unexpected %s account: %v, %v", p, account, err)
		}
	}
}
