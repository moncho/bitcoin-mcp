package tools

import (
	"context"
	"fmt"

	"bitcoin-mcp/pkg/bitcoin"
	"bitcoin-mcp/pkg/server"
)

// RegisterMiningTools registers all mining-related tools with the MCP server
func RegisterMiningTools(s *server.Server, client *bitcoin.Client) {
	// Register getblocktemplate tool
	s.RegisterTool("getblocktemplate", &server.Tool{
		Description: "Returns data needed to construct a block to work on",
		Parameters: map[string]server.Parameter{
			"template_request": {
				Type:        "object",
				Description: "A json object in the following spec",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			var templateRequest map[string]interface{}
			if v, ok := params["template_request"].(map[string]interface{}); ok {
				templateRequest = v
			}

			return client.GetBlockTemplate(templateRequest)
		},
	})

	// Register getmininginfo tool
	s.RegisterTool("getmininginfo", &server.Tool{
		Description: "Returns a json object containing mining-related information",
		Parameters:  map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.GetMiningInfo()
		},
	})

	// Register getnetworkhashps tool
	s.RegisterTool("getnetworkhashps", &server.Tool{
		Description: "Returns the estimated network hashes per second",
		Parameters: map[string]server.Parameter{
			"nblocks": {
				Type:        "number",
				Description: "The number of blocks, or -1 for blocks since last difficulty change",
				Required:    false,
				Default:     120,
			},
			"height": {
				Type:        "number",
				Description: "To estimate at the time of the given height",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			nblocks := 120
			if v, ok := params["nblocks"].(float64); ok {
				nblocks = int(v)
			}

			var height int64
			if v, ok := params["height"].(float64); ok {
				height = int64(v)
			}

			return client.GetNetworkHashPS(nblocks, height)
		},
	})

	// Register prioritisetransaction tool
	s.RegisterTool("prioritisetransaction", &server.Tool{
		Description: "Accepts the transaction into mined blocks at a higher priority",
		Parameters: map[string]server.Parameter{
			"txid": {
				Type:        "string",
				Description: "The transaction id",
				Required:    true,
			},
			"dummy": {
				Type:        "number",
				Description: "API-Compatibility for previous API. Must be zero or null",
				Required:    false,
				Default:     0,
			},
			"fee_delta": {
				Type:        "number",
				Description: "The fee value to add (or subtract, if negative)",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			txid, ok := params["txid"].(string)
			if !ok {
				return nil, fmt.Errorf("txid must be a string")
			}

			dummy := 0
			if v, ok := params["dummy"].(float64); ok {
				dummy = int(v)
			}

			feeDelta, ok := params["fee_delta"].(float64)
			if !ok {
				return nil, fmt.Errorf("fee_delta must be a number")
			}

			return client.PrioritiseTransaction(txid, dummy, feeDelta)
		},
	})

	// Register submitblock tool
	s.RegisterTool("submitblock", &server.Tool{
		Description: "Attempts to submit new block to network",
		Parameters: map[string]server.Parameter{
			"hexdata": {
				Type:        "string",
				Description: "The hex-encoded block data to submit",
				Required:    true,
			},
			"dummy": {
				Type:        "string",
				Description: "Dummy value, for compatibility with BIP22. This value is ignored",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			hexdata, ok := params["hexdata"].(string)
			if !ok {
				return nil, fmt.Errorf("hexdata must be a string")
			}

			var dummy string
			if v, ok := params["dummy"].(string); ok {
				dummy = v
			}

			return client.SubmitBlock(hexdata, dummy)
		},
	})

	// Register submitheader tool
	s.RegisterTool("submitheader", &server.Tool{
		Description: "Decode the given hexdata as a header and submit it as a candidate chain tip if valid",
		Parameters: map[string]server.Parameter{
			"hexdata": {
				Type:        "string",
				Description: "The hex-encoded block header data",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			hexdata, ok := params["hexdata"].(string)
			if !ok {
				return nil, fmt.Errorf("hexdata must be a string")
			}

			return client.SubmitHeader(hexdata)
		},
	})
}
