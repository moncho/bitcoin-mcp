package tools

import (
	"context"
	"fmt"

	"bitcoin-mcp/pkg/bitcoin"
	"bitcoin-mcp/pkg/server"
)

// RegisterRawTransactionTools registers all raw transaction-related tools with the MCP server
func RegisterRawTransactionTools(s *server.Server, client *bitcoin.Client) {
	// Register analyzepsbt tool
	s.RegisterTool("analyzepsbt", &server.Tool{
		Description: "Analyzes and provides information about the current status of a PSBT and its inputs",
		Parameters: map[string]server.Parameter{
			"psbt": {
				Type:        "string",
				Description: "A base64 string of a PSBT",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			psbt, ok := params["psbt"].(string)
			if !ok {
				return nil, fmt.Errorf("psbt must be a string")
			}

			return client.AnalyzePSBT(psbt)
		},
	})

	// Register combinepsbt tool
	s.RegisterTool("combinepsbt", &server.Tool{
		Description: "Combine multiple partially signed Bitcoin transactions into one transaction",
		Parameters: map[string]server.Parameter{
			"txs": {
				Type:        "array",
				Description: "A json array of base64 strings of partially signed transactions",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			txs, ok := params["txs"].([]interface{})
			if !ok {
				return nil, fmt.Errorf("txs must be an array")
			}

			var psbts []string
			for _, tx := range txs {
				if str, ok := tx.(string); ok {
					psbts = append(psbts, str)
				}
			}

			return client.CombinePSBT(psbts)
		},
	})

	// Register combinerawtransaction tool
	s.RegisterTool("combinerawtransaction", &server.Tool{
		Description: "Combine multiple partially signed transactions into one transaction",
		Parameters: map[string]server.Parameter{
			"txs": {
				Type:        "array",
				Description: "A json array of hex strings of partially signed transactions",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			txs, ok := params["txs"].([]interface{})
			if !ok {
				return nil, fmt.Errorf("txs must be an array")
			}

			var hexTxs []string
			for _, tx := range txs {
				if str, ok := tx.(string); ok {
					hexTxs = append(hexTxs, str)
				}
			}

			return client.CombineRawTransaction(hexTxs)
		},
	})

	// Register converttopsbt tool
	s.RegisterTool("converttopsbt", &server.Tool{
		Description: "Converts a network serialized transaction to a PSBT",
		Parameters: map[string]server.Parameter{
			"hexstring": {
				Type:        "string",
				Description: "The hex string of the raw transaction",
				Required:    true,
			},
			"permitsigdata": {
				Type:        "boolean",
				Description: "If true, any signatures in the input will be discarded and conversion will continue",
				Required:    false,
				Default:     false,
			},
			"iswitness": {
				Type:        "boolean",
				Description: "Whether the transaction hex is a serialized witness transaction",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			hexstring, ok := params["hexstring"].(string)
			if !ok {
				return nil, fmt.Errorf("hexstring must be a string")
			}

			permitsigdata := false
			if v, ok := params["permitsigdata"].(bool); ok {
				permitsigdata = v
			}

			var iswitness *bool
			if v, ok := params["iswitness"].(bool); ok {
				iswitness = &v
			}

			return client.ConvertToPSBT(hexstring, permitsigdata, iswitness)
		},
	})

	// Register createpsbt tool
	s.RegisterTool("createpsbt", &server.Tool{
		Description: "Creates a transaction in the Partially Signed Transaction format",
		Parameters: map[string]server.Parameter{
			"inputs": {
				Type:        "array",
				Description: "A json array of json objects",
				Required:    true,
			},
			"outputs": {
				Type:        "array",
				Description: "A json array with outputs",
				Required:    true,
			},
			"locktime": {
				Type:        "number",
				Description: "Raw locktime. Non-0 value also locktime-activates inputs",
				Required:    false,
				Default:     0,
			},
			"replaceable": {
				Type:        "boolean",
				Description: "Marks this transaction as BIP125 replaceable",
				Required:    false,
				Default:     false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			inputs, ok := params["inputs"].([]interface{})
			if !ok {
				return nil, fmt.Errorf("inputs must be an array")
			}

			outputs, ok := params["outputs"].([]interface{})
			if !ok {
				return nil, fmt.Errorf("outputs must be an array")
			}

			locktime := 0
			if v, ok := params["locktime"].(float64); ok {
				locktime = int(v)
			}

			replaceable := false
			if v, ok := params["replaceable"].(bool); ok {
				replaceable = v
			}

			return client.CreatePSBT(inputs, outputs, locktime, replaceable)
		},
	})

	// Register createrawtransaction tool
	s.RegisterTool("createrawtransaction", &server.Tool{
		Description: "Create a transaction spending the given inputs and creating new outputs",
		Parameters: map[string]server.Parameter{
			"inputs": {
				Type:        "array",
				Description: "A json array of json objects",
				Required:    true,
			},
			"outputs": {
				Type:        "array",
				Description: "A json array with outputs",
				Required:    true,
			},
			"locktime": {
				Type:        "number",
				Description: "Raw locktime. Non-0 value also locktime-activates inputs",
				Required:    false,
				Default:     0,
			},
			"replaceable": {
				Type:        "boolean",
				Description: "Marks this transaction as BIP125 replaceable",
				Required:    false,
				Default:     false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			inputs, ok := params["inputs"].([]interface{})
			if !ok {
				return nil, fmt.Errorf("inputs must be an array")
			}

			outputs, ok := params["outputs"].([]interface{})
			if !ok {
				return nil, fmt.Errorf("outputs must be an array")
			}

			locktime := 0
			if v, ok := params["locktime"].(float64); ok {
				locktime = int(v)
			}

			replaceable := false
			if v, ok := params["replaceable"].(bool); ok {
				replaceable = v
			}

			return client.CreateRawTransaction(inputs, outputs, locktime, replaceable)
		},
	})

	// Register decodepsbt tool
	s.RegisterTool("decodepsbt", &server.Tool{
		Description: "Return a JSON object representing the serialized, base64-encoded partially signed Bitcoin transaction",
		Parameters: map[string]server.Parameter{
			"psbt": {
				Type:        "string",
				Description: "A base64 string of a PSBT",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			psbt, ok := params["psbt"].(string)
			if !ok {
				return nil, fmt.Errorf("psbt must be a string")
			}

			return client.DecodePSBT(psbt)
		},
	})

	// Register decoderawtransaction tool
	s.RegisterTool("decoderawtransaction", &server.Tool{
		Description: "Return a JSON object representing the serialized, hex-encoded transaction",
		Parameters: map[string]server.Parameter{
			"hexstring": {
				Type:        "string",
				Description: "The transaction hex string",
				Required:    true,
			},
			"iswitness": {
				Type:        "boolean",
				Description: "Whether the transaction hex is a serialized witness transaction",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			hexstring, ok := params["hexstring"].(string)
			if !ok {
				return nil, fmt.Errorf("hexstring must be a string")
			}

			var iswitness *bool
			if v, ok := params["iswitness"].(bool); ok {
				iswitness = &v
			}

			return client.DecodeRawTransaction(hexstring, iswitness)
		},
	})

	// Register decodescript tool
	s.RegisterTool("decodescript", &server.Tool{
		Description: "Decode a hex-encoded script",
		Parameters: map[string]server.Parameter{
			"hexstring": {
				Type:        "string",
				Description: "The hex-encoded script",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			hexstring, ok := params["hexstring"].(string)
			if !ok {
				return nil, fmt.Errorf("hexstring must be a string")
			}

			return client.DecodeScript(hexstring)
		},
	})

	// Register finalizepsbt tool
	s.RegisterTool("finalizepsbt", &server.Tool{
		Description: "Finalize the inputs of a PSBT",
		Parameters: map[string]server.Parameter{
			"psbt": {
				Type:        "string",
				Description: "A base64 string of a PSBT",
				Required:    true,
			},
			"extract": {
				Type:        "boolean",
				Description: "If true and the transaction is complete, extract and return the complete transaction in normal network serialization instead of the PSBT",
				Required:    false,
				Default:     true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			psbt, ok := params["psbt"].(string)
			if !ok {
				return nil, fmt.Errorf("psbt must be a string")
			}

			extract := true
			if v, ok := params["extract"].(bool); ok {
				extract = v
			}

			return client.FinalizePSBT(psbt, extract)
		},
	})

	// Register fundrawtransaction tool
	s.RegisterTool("fundrawtransaction", &server.Tool{
		Description: "Add inputs to a transaction until it has enough in value to meet its out value",
		Parameters: map[string]server.Parameter{
			"hexstring": {
				Type:        "string",
				Description: "The hex string of the raw transaction",
				Required:    true,
			},
			"options": {
				Type:        "object",
				Description: "A json object with options",
				Required:    false,
			},
			"iswitness": {
				Type:        "boolean",
				Description: "Whether the transaction hex is a serialized witness transaction",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			hexstring, ok := params["hexstring"].(string)
			if !ok {
				return nil, fmt.Errorf("hexstring must be a string")
			}

			var options map[string]interface{}
			if v, ok := params["options"].(map[string]interface{}); ok {
				options = v
			}

			var iswitness *bool
			if v, ok := params["iswitness"].(bool); ok {
				iswitness = &v
			}

			return client.FundRawTransaction(hexstring, options, iswitness)
		},
	})

	// Register getrawtransaction tool
	s.RegisterTool("getrawtransaction", &server.Tool{
		Description: "Return the raw transaction data",
		Parameters: map[string]server.Parameter{
			"txid": {
				Type:        "string",
				Description: "The transaction id",
				Required:    true,
			},
			"verbose": {
				Type:        "boolean",
				Description: "If false, return a string, otherwise return a json object",
				Required:    false,
				Default:     false,
			},
			"blockhash": {
				Type:        "string",
				Description: "The block in which to look for the transaction",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			txid, ok := params["txid"].(string)
			if !ok {
				return nil, fmt.Errorf("txid must be a string")
			}

			verbose := false
			if v, ok := params["verbose"].(bool); ok {
				verbose = v
			}

			var blockhash string
			if v, ok := params["blockhash"].(string); ok {
				blockhash = v
			}

			return client.GetRawTransaction(txid, verbose, blockhash)
		},
	})

	// Register joinpsbts tool
	s.RegisterTool("joinpsbts", &server.Tool{
		Description: "Joins multiple distinct PSBTs with different inputs and outputs into one PSBT with inputs and outputs from all of the PSBTs",
		Parameters: map[string]server.Parameter{
			"txs": {
				Type:        "array",
				Description: "A json array of base64 strings of partially signed transactions",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			txs, ok := params["txs"].([]interface{})
			if !ok {
				return nil, fmt.Errorf("txs must be an array")
			}

			var psbts []string
			for _, tx := range txs {
				if str, ok := tx.(string); ok {
					psbts = append(psbts, str)
				}
			}

			return client.JoinPSBTs(psbts)
		},
	})

	// Register sendrawtransaction tool
	s.RegisterTool("sendrawtransaction", &server.Tool{
		Description: "Submits raw transaction (serialized, hex-encoded) to local node and network",
		Parameters: map[string]server.Parameter{
			"hexstring": {
				Type:        "string",
				Description: "The hex string of the raw transaction",
				Required:    true,
			},
			"maxfeerate": {
				Type:        "number",
				Description: "Reject transactions whose fee rate is higher than the specified value",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			hexstring, ok := params["hexstring"].(string)
			if !ok {
				return nil, fmt.Errorf("hexstring must be a string")
			}

			var maxfeerate float64
			if v, ok := params["maxfeerate"].(float64); ok {
				maxfeerate = v
			}

			return client.SendRawTransaction(hexstring, maxfeerate)
		},
	})

	// Register signrawtransactionwithkey tool
	s.RegisterTool("signrawtransactionwithkey", &server.Tool{
		Description: "Sign inputs for raw transaction (serialized, hex-encoded)",
		Parameters: map[string]server.Parameter{
			"hexstring": {
				Type:        "string",
				Description: "The transaction hex string",
				Required:    true,
			},
			"privkeys": {
				Type:        "array",
				Description: "A json array of base58-encoded private keys for signing",
				Required:    true,
			},
			"prevtxs": {
				Type:        "array",
				Description: "A json array of previous dependent transaction outputs",
				Required:    false,
			},
			"sighashtype": {
				Type:        "string",
				Description: "The signature hash type",
				Required:    false,
				Default:     "ALL",
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			hexstring, ok := params["hexstring"].(string)
			if !ok {
				return nil, fmt.Errorf("hexstring must be a string")
			}

			privkeys, ok := params["privkeys"].([]interface{})
			if !ok {
				return nil, fmt.Errorf("privkeys must be an array")
			}

			var keys []string
			for _, key := range privkeys {
				if str, ok := key.(string); ok {
					keys = append(keys, str)
				}
			}

			var prevtxs []map[string]interface{}
			if v, ok := params["prevtxs"].([]interface{}); ok {
				for _, tx := range v {
					if m, ok := tx.(map[string]interface{}); ok {
						prevtxs = append(prevtxs, m)
					}
				}
			}

			sighashtype := "ALL"
			if v, ok := params["sighashtype"].(string); ok {
				sighashtype = v
			}

			return client.SignRawTransactionWithKey(hexstring, keys, prevtxs, sighashtype)
		},
	})

	// Register testmempoolaccept tool
	s.RegisterTool("testmempoolaccept", &server.Tool{
		Description: "Returns result of mempool acceptance tests indicating if raw transaction would be accepted by mempool",
		Parameters: map[string]server.Parameter{
			"rawtxs": {
				Type:        "array",
				Description: "An array of hex strings of raw transactions",
				Required:    true,
			},
			"maxfeerate": {
				Type:        "number",
				Description: "Reject transactions whose fee rate is higher than the specified value",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			rawtxs, ok := params["rawtxs"].([]interface{})
			if !ok {
				return nil, fmt.Errorf("rawtxs must be an array")
			}

			var txs []string
			for _, tx := range rawtxs {
				if str, ok := tx.(string); ok {
					txs = append(txs, str)
				}
			}

			var maxfeerate float64
			if v, ok := params["maxfeerate"].(float64); ok {
				maxfeerate = v
			}

			return client.TestMempoolAccept(txs, maxfeerate)
		},
	})

	// Register utxoupdatepsbt tool
	s.RegisterTool("utxoupdatepsbt", &server.Tool{
		Description: "Updates all segwit inputs and outputs in a PSBT with data from output descriptors, the UTXO set or the mempool",
		Parameters: map[string]server.Parameter{
			"psbt": {
				Type:        "string",
				Description: "A base64 string of a PSBT",
				Required:    true,
			},
			"descriptors": {
				Type:        "array",
				Description: "An array of either strings or objects",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			psbt, ok := params["psbt"].(string)
			if !ok {
				return nil, fmt.Errorf("psbt must be a string")
			}

			var descriptors []interface{}
			if v, ok := params["descriptors"].([]interface{}); ok {
				descriptors = v
			}

			return client.UTXOUpdatePSBT(psbt, descriptors)
		},
	})
}
