package golifi

// Token represents a token
type Token struct {
	Address  string `json:"address"`
	Decimals int    `json:"decimals"`
	Symbol   string `json:"symbol"`
	ChainID  int    `json:"chainId"`
	CoinKey  string `json:"coinKey,omitempty"`
	Name     string `json:"name"`
	LogoURI  string `json:"logoURI,omitempty"`
	PriceUSD string `json:"priceUSD,omitempty"`
}

// Action describes what happens in a Step
type Action struct {
	FromChainID int     `json:"fromChainId"`
	FromAmount  string  `json:"fromAmount"`
	FromToken   Token   `json:"fromToken"`
	ToChainID   int     `json:"toChainId"`
	ToToken     Token   `json:"toToken"`
	Slippage    float64 `json:"slippage,omitempty"`
	FromAddress string  `json:"fromAddress,omitempty"`
	ToAddress   string  `json:"toAddress,omitempty"`
}

// FeeCost represents fees included in the transfer
type FeeCost struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Percentage  string `json:"percentage"`
	Token       Token  `json:"token"`
	Amount      string `json:"amount,omitempty"`
	AmountUSD   string `json:"amountUSD"`
	Included    bool   `json:"included"`
}

// GasCost represents gas costs
type GasCost struct {
	Type      string `json:"type"`
	Price     string `json:"price,omitempty"`
	Estimate  string `json:"estimate,omitempty"`
	Limit     string `json:"limit,omitempty"`
	Amount    string `json:"amount"`
	AmountUSD string `json:"amountUSD,omitempty"`
	Token     Token  `json:"token"`
}

// Estimate represents an estimate for the transfer
type Estimate struct {
	Tool              string    `json:"tool"`
	FromAmount        string    `json:"fromAmount"`
	FromAmountUSD     string    `json:"fromAmountUSD,omitempty"`
	ToAmount          string    `json:"toAmount"`
	ToAmountMin       string    `json:"toAmountMin"`
	ToAmountUSD       string    `json:"toAmountUSD,omitempty"`
	ApprovalAddress   string    `json:"approvalAddress"`
	FeeCosts          []FeeCost `json:"feeCosts,omitempty"`
	GasCosts          []GasCost `json:"gasCosts,omitempty"`
	ExecutionDuration float64   `json:"executionDuration"`
	Data              any       `json:"data,omitempty"`
}

// Step represents one step of a Route
type Step struct {
	ID                 string              `json:"id"`
	Type               string              `json:"type"`
	Tool               string              `json:"tool"`
	ToolDetails        *ToolDetails        `json:"toolDetails,omitempty"`
	Action             Action              `json:"action"`
	Estimate           Estimate            `json:"estimate"`
	Integrator         string              `json:"integrator,omitempty"`
	IncludedSteps      []IncludedStep      `json:"includedSteps,omitempty"`
	Referrer           string              `json:"referrer,omitempty"`
	Execution          any                 `json:"execution,omitempty"`
	TransactionRequest *TransactionRequest `json:"transactionRequest,omitempty"`
}

// ToolDetails represents details of the tool
type ToolDetails struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	LogoURI string `json:"logoURI,omitempty"`
}

// IncludedStep represents a step in IncludedSteps array
type IncludedStep struct {
	ID          string      `json:"id"`
	Type        string      `json:"type"`
	Tool        string      `json:"tool"`
	ToolDetails ToolDetails `json:"toolDetails"`
	Action      Action      `json:"action"`
	Estimate    Estimate    `json:"estimate"`
}

// TransactionRequest represents an ethers.js TransactionRequest
type TransactionRequest struct {
	ChainId  int64  `json:"chainId,omitempty"`
	To       string `json:"to,omitempty"`
	From     string `json:"from,omitempty"`
	Data     string `json:"data,omitempty"`
	Value    string `json:"value,omitempty"`
	GasPrice string `json:"gasPrice,omitempty"`
	GasLimit string `json:"gasLimit,omitempty"`
}

// ToolError represents an error from a tool
type ToolError struct {
	ErrorType string  `json:"errorType"`
	Code      string  `json:"code"`
	Action    *Action `json:"action,omitempty"`
	Tool      string  `json:"tool"`
	Message   string  `json:"message"`
}

// AllowDenyPrefer defines allowed, denied, and preferred tools
type AllowDenyPrefer struct {
	Allow  []string `json:"allow,omitempty"`
	Deny   []string `json:"deny,omitempty"`
	Prefer []string `json:"prefer,omitempty"`
}

// RouteOptions optional settings for the route
type RouteOptions struct {
	Insurance                bool             `json:"insurance,omitempty"`
	Integrator               string           `json:"integrator,omitempty"`
	Slippage                 float64          `json:"slippage,omitempty"`
	Bridges                  *AllowDenyPrefer `json:"bridges,omitempty"`
	Exchanges                *AllowDenyPrefer `json:"exchanges,omitempty"`
	Order                    string           `json:"order,omitempty"`
	AllowSwitchChain         bool             `json:"allowSwitchChain,omitempty"`
	AllowDestinationCall     bool             `json:"allowDestinationCall,omitempty"`
	Referrer                 string           `json:"referrer,omitempty"`
	Fee                      float64          `json:"fee,omitempty"`
	MaxPriceImpact           float64          `json:"maxPriceImpact,omitempty"`
	SwapStepTimingStrategies []any            `json:"swapStepTimingStrategies,omitempty"`
}

// Route represents a route
type Route struct {
	ID                  string `json:"id"`
	FromChainID         int64  `json:"fromChainId"`
	FromAmountUSD       string `json:"fromAmountUSD"`
	FromAmount          string `json:"fromAmount"`
	FromToken           Token  `json:"fromToken"`
	ToChainID           int64  `json:"toChainId"`
	ToAmountUSD         string `json:"toAmountUSD"`
	ToAmount            string `json:"toAmount"`
	ToAmountMin         string `json:"toAmountMin"`
	ToToken             Token  `json:"toToken"`
	GasCostUSD          string `json:"gasCostUSD,omitempty"`
	Steps               []Step `json:"steps"`
	FromAddress         string `json:"fromAddress,omitempty"`
	ToAddress           string `json:"toAddress,omitempty"`
	ContainsSwitchChain bool   `json:"containsSwitchChain,omitempty"`
}

// RoutesRequest represents the request for routes
type RoutesRequest struct {
	FromChainID      int64         `json:"fromChainId"`
	FromAmount       string        `json:"fromAmount"`
	FromTokenAddress string        `json:"fromTokenAddress"`
	ToChainID        int64         `json:"toChainId"`
	ToTokenAddress   string        `json:"toTokenAddress"`
	FromAddress      string        `json:"fromAddress,omitempty"`
	ToAddress        string        `json:"toAddress,omitempty"`
	Options          *RouteOptions `json:"options,omitempty"`
}

// RoutesResponse represents the response for routes
type RoutesResponse struct {
	Routes []Route `json:"routes"`
}

// QuoteRequest represents the request for quote
type QuoteRequest struct {
	FromChain            string   `json:"fromChain"`
	ToChain              string   `json:"toChain"`
	FromToken            string   `json:"fromToken"`
	ToToken              string   `json:"toToken"`
	FromAddress          string   `json:"fromAddress"`
	ToAddress            string   `json:"toAddress,omitempty"`
	FromAmount           string   `json:"fromAmount"`
	Order                string   `json:"order,omitempty"`
	Slippage             float64  `json:"slippage,omitempty"`
	Integrator           string   `json:"integrator,omitempty"`
	Fee                  float64  `json:"fee,omitempty"`
	Referrer             string   `json:"referrer,omitempty"`
	AllowBridges         []string `json:"allowBridges,omitempty"`
	AllowExchanges       []string `json:"allowExchanges,omitempty"`
	DenyBridges          []string `json:"denyBridges,omitempty"`
	DenyExchanges        []string `json:"denyExchanges,omitempty"`
	PreferBridges        []string `json:"preferBridges,omitempty"`
	PreferExchanges      []string `json:"preferExchanges,omitempty"`
	AllowDestinationCall bool     `json:"allowDestinationCall,omitempty"`
	FromAmountForGas     string   `json:"fromAmountForGas,omitempty"`
	MaxPriceImpact       float64  `json:"maxPriceImpact,omitempty"`
	SkipSimulation       bool     `json:"skipSimulation,omitempty"`
}
