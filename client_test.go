package golifi_test

import (
	"testing"

	"github.com/CodeWizard198/golifi"
)

func TestNewClient(t *testing.T) {
	client := golifi.NewLifiClient("https://li.quest", "test-key")
	if client.BaseURL != "https://li.quest" {
		t.Errorf("Expected base URL https://li.quest, got %s", client.BaseURL)
	}
	if client.APIKey != "test-key" {
		t.Errorf("Expected API key test-key, got %s", client.APIKey)
	}
}

func TestAdvancedRouter(t *testing.T) {
	client := golifi.NewLifiClient("https://li.quest", "")
	resp, err := client.GetAdvancedRoutes(&golifi.RoutesRequest{
		FromChainID: 1,
		FromAmount: "1000000000000000",
		FromTokenAddress: "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
		ToChainID: 56,
		ToTokenAddress: "0x55d398326f99059ff775485246999027b3197955",
		Options: golifi.RouteOptions{
			Order: "FASTEST",
		},
	})
	if err != nil {
		t.Log(err)
		return
	}
	t.Log(resp)
}