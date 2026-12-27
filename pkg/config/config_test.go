package config

import "testing"

func newTestConfig(t *testing.T) *Config {
	t.Helper()
	cfg, err := NewConfig()
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// A path with a single segment must return an error instead of panicking.
func TestRemoveOptionByPathSingleSegment(t *testing.T) {
	c := newTestConfig(t)
	for _, p := range []string{"hub", "foo", "device_map"} {
		if err := c.RemoveOptionByPath(p); err == nil {
			t.Errorf("RemoveOptionByPath(%q): expected error", p)
		}
	}
}

// Addressing a map option without a key must return an error instead of panicking.
func TestGetValueByPathMapWithoutKey(t *testing.T) {
	c := newTestConfig(t)
	c.DeviceMap["lamp"] = "light.lamp"
	c.MediaMap["tv"] = "media_player.tv"
	for _, p := range []string{"device_map", "media_map"} {
		if _, err := c.GetValueByPath(p); err == nil {
			t.Errorf("GetValueByPath(%q): expected error", p)
		}
	}
}
