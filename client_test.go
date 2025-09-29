package golifi

import (
	"testing"
)

func TestNewClient(t *testing.T) {
	client := NewLifiClient("https://li.quest", "test-key")
	if client.BaseURL != "https://li.quest" {
		t.Errorf("Expected base URL https://li.quest, got %s", client.BaseURL)
	}
	if client.APIKey != "test-key" {
		t.Errorf("Expected API key test-key, got %s", client.APIKey)
	}
}
