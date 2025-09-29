# golifi

A Go client library for the LI.FI API, based on OpenAPI specifications.

## Features

- Reusable HTTP client for API calls
- Support for both `/v1/quote` (GET) and `/v1/advanced/routes` (POST) endpoints
- Type-safe request and response structures
- Minimal and non-bloated code

## Usage

```go
package main

import (
    "fmt"
    "log"

    "github.com/yourusername/golifi"
)

func main() {
    client := golifi.NewClient("https://li.quest", "your-api-key")

    // Get a quote
    quoteReq := &golifi.QuoteRequest{
        FromChain:   "100",
        ToChain:     "137",
        FromToken:   "0x63e62989d9eb2d37dfdb1f93a22f063635b07d51",
        ToToken:     "0xc0b2983a17573660053beeed6fdb1053107cf387",
        FromAddress: "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
        FromAmount:  "1000000000000000000",
    }

    step, err := client.GetQuote(quoteReq)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Quote: %+v\n", step)

    // Get advanced routes
    routesReq := &golifi.RoutesRequest{
        FromChainID:     100,
        FromAmount:      "1000000000000000000",
        FromTokenAddress: "0x63e62989d9eb2d37dfdb1f93a22f063635b07d51",
        ToChainID:       137,
        ToTokenAddress:   "0xc0b2983a17573660053beeed6fdb1053107cf387",
        FromAddress:     "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
    }

    routesResp, err := client.GetAdvancedRoutes(routesReq)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Routes: %+v\n", routesResp)
}
```

## Installation

```bash
go get github.com/yourusername/golifi
```

## API Reference

### Client

- `NewClient(baseURL, apiKey string) *Client`: Creates a new client instance.

### Methods

- `GetQuote(req *QuoteRequest) (*Step, error)`: Retrieves a quote for a token transfer.
- `GetAdvancedRoutes(req *RoutesRequest) (*RoutesResponse, error)`: Retrieves advanced routes for a token transfer.

### Types

See `types.go` for all defined types based on the OpenAPI specifications.