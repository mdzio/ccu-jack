package vmodel

import (
	"strings"
	"testing"

	"github.com/mdzio/ccu-jack/rtcfg"
	"github.com/mdzio/go-hmccu/itf"
)

func TestUpdateConfigCustomInterfaces(t *testing.T) {
	cfg := rtcfg.Config{}
	err := updateConfig(&cfg, map[string]interface{}{
		"CCU": map[string]interface{}{
			"Interfaces": []interface{}{"HmIPRF"},
			"CustomInterfaces": []interface{}{
				map[string]interface{}{"Name": "vlx-klf200", "Port": float64(18766)},
				map[string]interface{}{"Name": "other", "Address": "192.168.0.2", "Port": float64(2000), "Path": "/RPC2"},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []itf.CustomInterface{
		{Name: "vlx-klf200", Port: 18766},
		{Name: "other", Address: "192.168.0.2", Port: 2000, Path: "/RPC2"},
	}
	if len(cfg.CCU.CustomInterfaces) != 2 || cfg.CCU.CustomInterfaces[0] != want[0] || cfg.CCU.CustomInterfaces[1] != want[1] {
		t.Fatalf("unexpected custom interfaces: %+v", cfg.CCU.CustomInterfaces)
	}

	// a CCU update without custom interfaces (e.g. from an older web UI) keeps them
	err = updateConfig(&cfg, map[string]interface{}{"CCU": map[string]interface{}{"Interfaces": []interface{}{"BidCosRF"}}})
	if err != nil || len(cfg.CCU.CustomInterfaces) != 2 {
		t.Fatalf("custom interfaces lost: %+v %v", cfg.CCU.CustomInterfaces, err)
	}

	for _, invalid := range []map[string]interface{}{
		{"Name": "HmIP-RF", "Port": float64(1)},
		{"Name": "vlx-klf200", "Port": float64(18766.5)},
		{"Name": "vlx-klf200", "Port": "18766"},
		{"Port": float64(18766)},
	} {
		err = updateConfig(&cfg, map[string]interface{}{"CCU": map[string]interface{}{
			"Interfaces":       []interface{}{},
			"CustomInterfaces": []interface{}{invalid},
		}})
		if err == nil {
			t.Errorf("accepted invalid custom interface %v", invalid)
		}
	}
	if len(cfg.CCU.CustomInterfaces) != 2 || cfg.CCU.CustomInterfaces[0].Name != "vlx-klf200" {
		t.Fatalf("rejected update modified the configuration: %+v", cfg.CCU.CustomInterfaces)
	}

	// an explicitly empty list removes them
	err = updateConfig(&cfg, map[string]interface{}{"CCU": map[string]interface{}{
		"Interfaces": []interface{}{}, "CustomInterfaces": []interface{}{},
	}})
	if err != nil || len(cfg.CCU.CustomInterfaces) != 0 {
		t.Fatalf("custom interfaces not removed: %+v %v", cfg.CCU.CustomInterfaces, err)
	}
	if err := updateConfig(&cfg, map[string]interface{}{"CCU": map[string]interface{}{
		"Interfaces": []interface{}{}, "CustomInterfaces": []interface{}{
			map[string]interface{}{"Name": "a", "Port": float64(1)}, map[string]interface{}{"Name": "A", "Port": float64(2)},
		},
	}}); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate names accepted: %v", err)
	}
}
