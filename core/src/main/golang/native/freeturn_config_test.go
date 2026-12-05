package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestFreeTurnAccountTokenConfig(t *testing.T) {
	for _, token := range []string{"", "vk1.test-token"} {
		args := []string{"-peer", "192.0.2.1:56000", "-vk-link", "https://vk.ru/call/join/EXISTING"}
		if token != "" {
			args = append(args, "-vk-token", token)
		}
		data, err := freeTurnConfigJSONFromLegacyArgs(args, "test-hwid")
		if err != nil {
			t.Fatal(err)
		}
		var cfg freeTurnClientJSON
		if err := json.Unmarshal([]byte(data), &cfg); err != nil {
			t.Fatal(err)
		}
		if cfg.VK.Token != token {
			t.Fatal("token lost in adapter")
		}
		if token == "" && strings.Contains(data, `"token"`) {
			t.Fatal("anonymous config should omit token")
		}
	}
}

func TestFreeTurnLogArgsRedactsToken(t *testing.T) {
	for _, args := range [][]string{
		{"-vk-token", "secret-token", "-peer", "192.0.2.1:56000"},
		{"--vk-token", "secret-token"},
		{"-vk-token=secret-token"},
		{"--vk-token=secret-token"},
		{"-vk-token", "secret-token", "-vk-token=another-secret-token"},
	} {
		before := append([]string(nil), args...)
		line := freeTurnLogArgs(args)
		if strings.Contains(line, "secret-token") || !strings.Contains(line, "<redacted>") {
			t.Fatal("access token leaked in command log")
		}
		if !reflect.DeepEqual(args, before) {
			t.Fatal("redaction mutated actual command arguments")
		}
	}
}
