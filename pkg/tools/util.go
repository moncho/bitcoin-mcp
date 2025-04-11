package tools

import (
	"context"
	"fmt"

	"bitcoin-mcp/pkg/bitcoin"
	"bitcoin-mcp/pkg/server"
)

// RegisterUtilTools registers all utility-related tools with the MCP server
func RegisterUtilTools(s *server.Server, client *bitcoin.Client) {
	// Register createmultisig tool
	s.RegisterTool("createmultisig", &server.Tool{
		Description: "Creates a multi-signature address with n signature of m keys required",
		Parameters: map[string]server.Parameter{
			"nrequired": {
				Type:        "number",
				Description: "The number of required signatures out of the n keys",
				Required:    true,
			},
			"keys": {
				Type:        "array",
				Description: "A json array of keys which are bitcoin addresses or hex-encoded public keys",
				Required:    true,
			},
			"address_type": {
				Type:        "string",
				Description: "The address type to use",
				Required:    false,
				Default:     "legacy",
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			nrequired, ok := params["nrequired"].(float64)
			if !ok {
				return nil, fmt.Errorf("nrequired must be a number")
			}

			keys, ok := params["keys"].([]interface{})
			if !ok {
				return nil, fmt.Errorf("keys must be an array")
			}

			var keyStrings []string
			for _, key := range keys {
				if str, ok := key.(string); ok {
					keyStrings = append(keyStrings, str)
				}
			}

			addressType := "legacy"
			if v, ok := params["address_type"].(string); ok {
				addressType = v
			}

			return client.CreateMultiSig(int(nrequired), keyStrings, addressType)
		},
	})

	// Register deriveaddresses tool
	s.RegisterTool("deriveaddresses", &server.Tool{
		Description: "Derives one or more addresses corresponding to an output descriptor",
		Parameters: map[string]server.Parameter{
			"descriptor": {
				Type:        "string",
				Description: "The descriptor",
				Required:    true,
			},
			"range": {
				Type:        "array",
				Description: "If a ranged descriptor is used, this specifies the start and end of the range",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			descriptor, ok := params["descriptor"].(string)
			if !ok {
				return nil, fmt.Errorf("descriptor must be a string")
			}

			var range_ []int64
			if v, ok := params["range"].([]interface{}); ok {
				for _, r := range v {
					if num, ok := r.(float64); ok {
						range_ = append(range_, int64(num))
					}
				}
			}

			return client.DeriveAddresses(descriptor, range_)
		},
	})

	// Register estimatesmartfee tool
	s.RegisterTool("estimatesmartfee", &server.Tool{
		Description: "Estimates the approximate fee per kilobyte needed for a transaction to begin confirmation",
		Parameters: map[string]server.Parameter{
			"conf_target": {
				Type:        "number",
				Description: "Confirmation target in blocks",
				Required:    true,
			},
			"estimate_mode": {
				Type:        "string",
				Description: "Whether to return a more conservative estimate",
				Required:    false,
				Default:     "CONSERVATIVE",
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			confTarget, ok := params["conf_target"].(float64)
			if !ok {
				return nil, fmt.Errorf("conf_target must be a number")
			}

			estimateMode := "CONSERVATIVE"
			if v, ok := params["estimate_mode"].(string); ok {
				estimateMode = v
			}

			return client.EstimateSmartFee(int64(confTarget), estimateMode)
		},
	})

	// Register getdescriptorinfo tool
	s.RegisterTool("getdescriptorinfo", &server.Tool{
		Description: "Analyses a descriptor",
		Parameters: map[string]server.Parameter{
			"descriptor": {
				Type:        "string",
				Description: "The descriptor",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			descriptor, ok := params["descriptor"].(string)
			if !ok {
				return nil, fmt.Errorf("descriptor must be a string")
			}

			return client.GetDescriptorInfo(descriptor)
		},
	})

	// Register getindexinfo tool
	s.RegisterTool("getindexinfo", &server.Tool{
		Description: "Returns the status of one or all available indices currently running in the node",
		Parameters: map[string]server.Parameter{
			"index_name": {
				Type:        "string",
				Description: "Filter results for an index with a specific name",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			var indexName string
			if v, ok := params["index_name"].(string); ok {
				indexName = v
			}

			return client.GetIndexInfo(indexName)
		},
	})

	// Register signmessagewithprivkey tool
	s.RegisterTool("signmessagewithprivkey", &server.Tool{
		Description: "Sign a message with the private key of an address",
		Parameters: map[string]server.Parameter{
			"privkey": {
				Type:        "string",
				Description: "The private key to sign the message with",
				Required:    true,
			},
			"message": {
				Type:        "string",
				Description: "The message to create a signature of",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			privkey, ok := params["privkey"].(string)
			if !ok {
				return nil, fmt.Errorf("privkey must be a string")
			}

			message, ok := params["message"].(string)
			if !ok {
				return nil, fmt.Errorf("message must be a string")
			}

			return client.SignMessageWithPrivKey(privkey, message)
		},
	})

	// Register validateaddress tool
	s.RegisterTool("validateaddress", &server.Tool{
		Description: "Return information about the given bitcoin address",
		Parameters: map[string]server.Parameter{
			"address": {
				Type:        "string",
				Description: "The bitcoin address to validate",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			address, ok := params["address"].(string)
			if !ok {
				return nil, fmt.Errorf("address must be a string")
			}

			return client.ValidateAddress(address)
		},
	})

	// Register verifymessage tool
	s.RegisterTool("verifymessage", &server.Tool{
		Description: "Verify a signed message",
		Parameters: map[string]server.Parameter{
			"address": {
				Type:        "string",
				Description: "The bitcoin address to use for the signature",
				Required:    true,
			},
			"signature": {
				Type:        "string",
				Description: "The signature provided by the signer in base 64 encoding",
				Required:    true,
			},
			"message": {
				Type:        "string",
				Description: "The message that was signed",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			address, ok := params["address"].(string)
			if !ok {
				return nil, fmt.Errorf("address must be a string")
			}

			signature, ok := params["signature"].(string)
			if !ok {
				return nil, fmt.Errorf("signature must be a string")
			}

			message, ok := params["message"].(string)
			if !ok {
				return nil, fmt.Errorf("message must be a string")
			}

			return client.VerifyMessage(address, signature, message)
		},
	})
}
