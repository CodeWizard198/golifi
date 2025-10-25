package golifi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Client represents the LI.FI API client
type LifiClient struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

// NewClient creates a new LI.FI API client
func NewLifiClient(baseURL, apiKey string) *LifiClient {
	return &LifiClient{
		BaseURL:    strings.TrimSuffix(baseURL, "/"),
		APIKey:     apiKey,
		HTTPClient: &http.Client{},
	}
}

// doRequest performs an HTTP request and decodes the response
func (c *LifiClient) doRequest(method, path string, params url.Values, body interface{}, result interface{}) error {
	fullURL := c.BaseURL + path
	if params != nil && method == "GET" {
		fullURL += "?" + params.Encode()
	}

	var reqBody *strings.Reader
	if body != nil && method == "POST" {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reqBody = strings.NewReader(string(jsonBody))
	}

	req, err := http.NewRequest(method, fullURL, reqBody)
	if err != nil {
		return err
	}

	if c.APIKey != "" {
		req.Header.Set("x-lifi-api-key", c.APIKey)
	}

	if method == "POST" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		fmt.Println(string(body))
		return fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}

	return json.NewDecoder(resp.Body).Decode(result)
}

// GetQuote retrieves a quote for a token transfer
func (c *LifiClient) GetQuote(req *QuoteRequest) (*Step, error) {
	params := url.Values{}
	params.Set("fromChain", req.FromChain)
	params.Set("toChain", req.ToChain)
	params.Set("fromToken", req.FromToken)
	params.Set("toToken", req.ToToken)
	params.Set("fromAddress", req.FromAddress)
	if req.ToAddress != "" {
		params.Set("toAddress", req.ToAddress)
	}
	params.Set("fromAmount", req.FromAmount)
	if req.Order != "" {
		params.Set("order", req.Order)
	}
	if req.Slippage > 0 {
		params.Set("slippage", fmt.Sprintf("%.6f", req.Slippage))
	}
	if req.Integrator != "" {
		params.Set("integrator", req.Integrator)
	}
	if req.Fee > 0 {
		params.Set("fee", fmt.Sprintf("%.6f", req.Fee))
	}
	if req.Referrer != "" {
		params.Set("referrer", req.Referrer)
	}
	if len(req.AllowBridges) > 0 {
		params.Set("allowBridges", strings.Join(req.AllowBridges, ","))
	}
	if len(req.AllowExchanges) > 0 {
		params.Set("allowExchanges", strings.Join(req.AllowExchanges, ","))
	}
	if len(req.DenyBridges) > 0 {
		params.Set("denyBridges", strings.Join(req.DenyBridges, ","))
	}
	if len(req.DenyExchanges) > 0 {
		params.Set("denyExchanges", strings.Join(req.DenyExchanges, ","))
	}
	if len(req.PreferBridges) > 0 {
		params.Set("preferBridges", strings.Join(req.PreferBridges, ","))
	}
	if len(req.PreferExchanges) > 0 {
		params.Set("preferExchanges", strings.Join(req.PreferExchanges, ","))
	}
	if req.AllowDestinationCall {
		params.Set("allowDestinationCall", "true")
	}
	if req.FromAmountForGas != "" {
		params.Set("fromAmountForGas", req.FromAmountForGas)
	}
	if req.MaxPriceImpact > 0 {
		params.Set("maxPriceImpact", fmt.Sprintf("%.6f", req.MaxPriceImpact))
	}
	if req.SkipSimulation {
		params.Set("skipSimulation", "true")
	}

	var step Step
	err := c.doRequest("GET", "/v1/quote", params, nil, &step)
	return &step, err
}

// GetAdvancedRoutes retrieves advanced routes for a token transfer
func (c *LifiClient) GetAdvancedRoutes(req *RoutesRequest) (*RoutesResponse, error) {
	var resp RoutesResponse
	err := c.doRequest("POST", "/v1/advanced/routes", nil, req, &resp)
	return &resp, err
}
