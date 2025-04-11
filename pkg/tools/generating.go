package tools

import (
	"context"
	"fmt"

	"bitcoin-mcp/pkg/bitcoin"
	"bitcoin-mcp/pkg/server"
)

// RegisterGeneratingTools registers all generating-related tools with the MCP server
func RegisterGeneratingTools(s *server.Server, client *bitcoin.Client) {
	// Register generateblock tool
	s.RegisterTool("generateblock", &server.Tool{
		Description: "Mine a block with a set of ordered transactions",
		Parameters: map[string]server.Parameter{
			"output": {
				Type:        "string",
				Description: "The address to send the newly generated bitcoin to",
				Required:    true,
			},
			"transactions": {
				Type:        "array",
				Description: "The hex-encoded transactions",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			output, ok := params["output"].(string)
			if !ok {
				return nil, fmt.Errorf("output must be a string")
			}

			transactions, ok := params["transactions"].([]interface{})
			if !ok {
				return nil, fmt.Errorf("transactions must be an array")
			}

			var txs []string
			for _, tx := range transactions {
				if str, ok := tx.(string); ok {
					txs = append(txs, str)
				}
			}

			return client.GenerateBlock(output, txs)
		},
	})

	// Register generatetoaddress tool
	s.RegisterTool("generatetoaddress", &server.Tool{
		Description: "Mine blocks immediately to a specified address",
		Parameters: map[string]server.Parameter{
			"nblocks": {
				Type:        "number",
				Description: "How many blocks are generated immediately",
				Required:    true,
			},
			"address": {
				Type:        "string",
				Description: "The address to send the newly generated bitcoin to",
				Required:    true,
			},
			"maxtries": {
				Type:        "number",
				Description: "How many iterations to try",
				Required:    false,
				Default:     1000000,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			nblocks, ok := params["nblocks"].(float64)
			if !ok {
				return nil, fmt.Errorf("nblocks must be a number")
			}

			address, ok := params["address"].(string)
			if !ok {
				return nil, fmt.Errorf("address must be a string")
			}

			maxtries := 1000000
			if v, ok := params["maxtries"].(float64); ok {
				maxtries = int(v)
			}

			return client.GenerateToAddress(int64(nblocks), address, maxtries)
		},
	})

	// Register generatetodescriptor tool
	s.RegisterTool("generatetodescriptor", &server.Tool{
		Description: "Mine blocks immediately to a specified descriptor",
		Parameters: map[string]server.Parameter{
			"nblocks": {
				Type:        "number",
				Description: "How many blocks are generated immediately",
				Required:    true,
			},
			"descriptor": {
				Type:        "string",
				Description: "The descriptor to send the newly generated bitcoin to",
				Required:    true,
			},
			"maxtries": {
				Type:        "number",
				Description: "How many iterations to try",
				Required:    false,
				Default:     1000000,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			nblocks, ok := params["nblocks"].(float64)
			if !ok {
				return nil, fmt.Errorf("nblocks must be a number")
			}

			descriptor, ok := params["descriptor"].(string)
			if !ok {
				return nil, fmt.Errorf("descriptor must be a string")
			}

			maxtries := 1000000
			if v, ok := params["maxtries"].(float64); ok {
				maxtries = int(v)
			}

			return client.GenerateToDescriptor(int64(nblocks), descriptor, maxtries)
		},
	})
}
