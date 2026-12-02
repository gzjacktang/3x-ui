package service

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
)

func TestRemovedInboundProtocols(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x-ui.db")
	if err := database.InitDB(path); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })
	svc := &InboundService{}
	for i, protocol := range []model.Protocol{model.WireGuard, model.MTProto} {
		ib := &model.Inbound{Protocol: protocol, Tag: string(protocol), Port: 51820 + i, Enable: true, Settings: "{}"}
		if _, _, err := svc.AddInbound(ib); err == nil {
			t.Fatalf("created %s inbound", protocol)
		}
		if err := database.GetDB().Create(ib).Error; err != nil {
			t.Fatal(err)
		}
		if _, _, err := svc.UpdateInbound(ib); err == nil {
			t.Fatalf("updated %s inbound", protocol)
		}
		if _, err := svc.SetInboundEnable(ib.Id, true); err == nil {
			t.Fatalf("enabled %s inbound", protocol)
		}
	}
	template := `{"inbounds":[{"protocol":"wireguard"},{"protocol":"mtproto"}],"outbounds":[{"tag":"warp","protocol":"wireguard","settings":{}}]}`
	if err := (&XraySettingService{}).CheckXrayConfig(template); err == nil {
		t.Fatal("accepted removed inbound in template")
	}
	if err := (&SettingService{}).saveSetting("xrayTemplateConfig", template); err != nil {
		t.Fatal(err)
	}
	config, err := (&XrayService{}).GetXrayConfig()
	if err != nil {
		t.Fatal(err)
	}
	for _, ib := range config.InboundConfigs {
		if model.Protocol(ib.Protocol).RemovedInbound() {
			t.Fatalf("generated %s inbound", ib.Protocol)
		}
	}
	if err := database.CloseDB(); err != nil {
		t.Fatal(err)
	}
	if err := database.InitDB(path); err != nil {
		t.Fatal(err)
	}
	var legacy []model.Inbound
	if err := database.GetDB().Find(&legacy).Error; err != nil {
		t.Fatal(err)
	}
	if len(legacy) != 2 || legacy[0].Enable || legacy[1].Enable {
		t.Fatalf("legacy rows must both be retained and disabled")
	}
	var out []struct{ Tag, Protocol string }
	if err := json.Unmarshal(config.OutboundConfigs, &out); err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].Protocol != "wireguard" || out[0].Tag != "warp" {
		t.Fatalf("lost WARP outbound: %v", out)
	}
}
