package tools

import (
	"context"
	"fmt"

	"bitcoin-mcp/pkg/bitcoin"
	"bitcoin-mcp/pkg/server"
)

// RegisterBlockchainTools registers all blockchain-related tools with the MCP server.
// These tools provide access to blockchain data and operations such as:
// - Querying blockchain information and statistics
// - Retrieving block data and headers
// - Managing mempool operations
// - Verifying blockchain data
func RegisterBlockchainTools(s *server.Server, client *bitcoin.Client) {
	// Register getblockchaininfo tool
	s.RegisterTool("getblockchaininfo", &server.Tool{
		Description: `Returns an object containing various state info regarding blockchain processing.
		
		The returned object includes:
		- chain: The current network name (main, test, regtest)
		- blocks: The current number of blocks processed
		- headers: The current number of headers we have validated
		- bestblockhash: The hash of the currently best block
		- difficulty: The current difficulty
		- mediantime: Median time for the current best block
		- verificationprogress: Estimate of verification progress [0..1]
		- chainwork: Total amount of work in active chain
		- size_on_disk: The estimated size of the block and undo files on disk
		- pruned: If the blocks are subject to pruning
		- pruneheight: Lowest-height complete block stored
		- softforks: Status of softforks in progress
		- warnings: Any network and blockchain warnings`,
		Parameters: map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.GetBlockChainInfo()
		},
	})

	// Register getblockcount tool
	s.RegisterTool("getblockcount", &server.Tool{
		Description: `Returns the number of blocks in the longest blockchain.
		
		This is the current height of the blockchain, which represents the number of blocks
		that have been mined since the genesis block. This value is useful for:
		- Tracking blockchain progress
		- Calculating confirmation times
		- Monitoring network health`,
		Parameters: map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.GetBlockCount()
		},
	})

	// Register getblockhash tool
	s.RegisterTool("getblockhash", &server.Tool{
		Description: `Returns hash of block in best-block-chain at height provided.
		
		This RPC is used to get the block hash for a specific block height. It's commonly used to:
		- Look up specific blocks by height
		- Verify block existence
		- Navigate the blockchain
		
		Example:
		- Height 0 returns the genesis block hash
		- Height 1 returns the first mined block hash`,
		Parameters: map[string]server.Parameter{
			"height": {
				Type:        "number",
				Description: "The height index of the block (0 = genesis block)",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			height, ok := params["height"].(float64)
			if !ok {
				return nil, fmt.Errorf("height must be a number")
			}
			return client.GetBlockHash(int64(height))
		},
	})

	// Register getblock tool
	s.RegisterTool("getblock", &server.Tool{
		Description: `Returns block information for the specified block hash.
		
		This RPC provides detailed information about a specific block, including:
		- Block header information
		- Transaction hashes
		- Block size and weight
		- Timestamp
		- Difficulty
		- Chainwork
		
		When verbose is true, it returns a JSON object with full transaction details.
		When verbose is false, it returns the hex-encoded block data.`,
		Parameters: map[string]server.Parameter{
			"blockhash": {
				Type:        "string",
				Description: "The block hash to look up",
				Required:    true,
			},
			"verbose": {
				Type:        "boolean",
				Description: "If true, returns a JSON object with full transaction details. If false, returns hex-encoded block data",
				Required:    false,
				Default:     true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			blockhash, ok := params["blockhash"].(string)
			if !ok {
				return nil, fmt.Errorf("blockhash must be a string")
			}

			verbose := true
			if v, ok := params["verbose"].(bool); ok {
				verbose = v
			}

			return client.GetBlock(blockhash, verbose)
		},
	})

	// Register getblockfilter tool
	s.RegisterTool("getblockfilter", &server.Tool{
		Description: `Returns the BIP 157 content filter for a particular block.
		
		This RPC is used to retrieve compact block filters for a specific block.
		These filters are used in BIP 157 for light client support, allowing clients to:
		- Efficiently scan for relevant transactions
		- Maintain privacy by downloading only relevant data
		- Verify block contents without downloading full blocks`,
		Parameters: map[string]server.Parameter{
			"blockhash": {
				Type:        "string",
				Description: "The hash of the block to get the filter for",
				Required:    true,
			},
			"filtertype": {
				Type:        "string",
				Description: "The type name of the filter (basic or extended)",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			blockhash, ok := params["blockhash"].(string)
			if !ok {
				return nil, fmt.Errorf("blockhash must be a string")
			}

			filtertype, ok := params["filtertype"].(string)
			if !ok {
				return nil, fmt.Errorf("filtertype must be a string")
			}

			return client.GetBlockFilter(blockhash, filtertype)
		},
	})

	// Register getblockheader tool
	s.RegisterTool("getblockheader", &server.Tool{
		Description: `Returns block header information for the specified block hash.
		
		This RPC provides detailed information about a block's header, including:
		- Version
		- Previous block hash
		- Merkle root
		- Timestamp
		- Difficulty target
		- Nonce
		- Chainwork
		
		When verbose is true, it returns a JSON object with full header details.
		When verbose is false, it returns the hex-encoded header data.`,
		Parameters: map[string]server.Parameter{
			"blockhash": {
				Type:        "string",
				Description: "The block hash to look up",
				Required:    true,
			},
			"verbose": {
				Type:        "boolean",
				Description: "If true, returns a JSON object with full header details. If false, returns hex-encoded header data",
				Required:    false,
				Default:     true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			blockhash, ok := params["blockhash"].(string)
			if !ok {
				return nil, fmt.Errorf("blockhash must be a string")
			}

			verbose := true
			if v, ok := params["verbose"].(bool); ok {
				verbose = v
			}

			return client.GetBlockHeader(blockhash, verbose)
		},
	})

	// Register getblockstats tool
	s.RegisterTool("getblockstats", &server.Tool{
		Description: `Returns block statistics for the specified block hash or height.
		
		This RPC provides detailed statistics about a block, including:
		- Transaction counts
		- Total fees
		- Total size
		- Average fee rate
		- UTXO set changes
		
		The stats parameter allows filtering which statistics to return.`,
		Parameters: map[string]server.Parameter{
			"hash_or_height": {
				Type:        "string",
				Description: "The block hash or height to get statistics for",
				Required:    true,
			},
			"stats": {
				Type:        "array",
				Description: "List of statistics to calculate (optional, returns all if not specified)",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			hashOrHeight, ok := params["hash_or_height"].(string)
			if !ok {
				return nil, fmt.Errorf("hash_or_height must be a string")
			}

			var stats []string
			if s, ok := params["stats"].([]interface{}); ok {
				for _, v := range s {
					if str, ok := v.(string); ok {
						stats = append(stats, str)
					}
				}
			}

			return client.GetBlockStats(hashOrHeight, stats)
		},
	})

	// Register getchaintips tool
	s.RegisterTool("getchaintips", &server.Tool{
		Description: `Returns information about all known tips in the block tree.
		
		This RPC provides information about all known blockchain tips, including:
		- Active chain tips
		- Orphaned blocks
		- Invalid blocks
		
		This is useful for:
		- Monitoring blockchain health
		- Detecting chain splits
		- Understanding network consensus`,
		Parameters: map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.GetChainTips()
		},
	})

	// Register getchaintxstats tool
	s.RegisterTool("getchaintxstats", &server.Tool{
		Description: `Returns statistics about the total number and rate of transactions in the chain.
		
		This RPC provides statistics about transaction rates and counts, including:
		- Total transaction count
		- Transaction rate over time
		- Average transaction rate
		- Window size used for calculations
		
		This is useful for:
		- Analyzing network usage
		- Capacity planning
		- Performance monitoring`,
		Parameters: map[string]server.Parameter{
			"nblocks": {
				Type:        "number",
				Description: "Size of the window in number of blocks (default: one month)",
				Required:    false,
			},
			"blockhash": {
				Type:        "string",
				Description: "The hash of the block that ends the window",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			var nblocks int64
			if n, ok := params["nblocks"].(float64); ok {
				nblocks = int64(n)
			}

			var blockhash string
			if h, ok := params["blockhash"].(string); ok {
				blockhash = h
			}

			return client.GetChainTxStats(nblocks, blockhash)
		},
	})

	// Register getdifficulty tool
	s.RegisterTool("getdifficulty", &server.Tool{
		Description: `Returns the proof-of-work difficulty as a multiple of the minimum difficulty.
		
		This RPC returns the current mining difficulty, which represents:
		- The relative difficulty of finding a valid block
		- Network security level
		- Mining competition intensity
		
		The difficulty is adjusted every 2016 blocks to maintain a target block time.`,
		Parameters: map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.GetDifficulty()
		},
	})

	// Register getmempoolinfo tool
	s.RegisterTool("getmempoolinfo", &server.Tool{
		Description: `Returns details on the active state of the TX memory pool.
		
		This RPC provides information about the current state of the mempool, including:
		- Number of transactions
		- Total size in bytes
		- Memory usage
		- Minimum fee rate
		- Max mempool size
		
		This is useful for:
		- Monitoring transaction backlog
		- Capacity planning
		- Fee estimation`,
		Parameters: map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.GetMempoolInfo()
		},
	})

	// Register getrawmempool tool
	s.RegisterTool("getrawmempool", &server.Tool{
		Description: `Returns all transaction ids in memory pool.
		
		This RPC provides information about transactions currently in the mempool:
		- Transaction IDs
		- Transaction details (when verbose=true)
		- Fee rates
		- Transaction sizes
		
		This is useful for:
		- Monitoring pending transactions
		- Fee estimation
		- Transaction analysis`,
		Parameters: map[string]server.Parameter{
			"verbose": {
				Type:        "boolean",
				Description: "If true, returns full transaction details. If false, returns only transaction IDs",
				Required:    false,
				Default:     false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			verbose := false
			if v, ok := params["verbose"].(bool); ok {
				verbose = v
			}

			return client.GetRawMempool(verbose)
		},
	})

	// Register gettxout tool
	s.RegisterTool("gettxout", &server.Tool{
		Description: `Returns details about an unspent transaction output.
		
		This RPC provides information about a specific UTXO, including:
		- Value in satoshis
		- ScriptPubKey
		- Version
		- Coinbase status
		- Height
		- Best block hash
		
		This is useful for:
		- Verifying transaction inputs
		- Checking UTXO existence
		- Wallet balance verification`,
		Parameters: map[string]server.Parameter{
			"txid": {
				Type:        "string",
				Description: "The transaction id",
				Required:    true,
			},
			"n": {
				Type:        "number",
				Description: "The output number (vout)",
				Required:    true,
			},
			"include_mempool": {
				Type:        "boolean",
				Description: "Whether to include the mempool",
				Required:    false,
				Default:     true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			txid, ok := params["txid"].(string)
			if !ok {
				return nil, fmt.Errorf("txid must be a string")
			}

			n, ok := params["n"].(float64)
			if !ok {
				return nil, fmt.Errorf("n must be a number")
			}

			includeMempool := true
			if v, ok := params["include_mempool"].(bool); ok {
				includeMempool = v
			}

			return client.GetTxOut(txid, int(n), includeMempool)
		},
	})

	// Register gettxoutsetinfo tool
	s.RegisterTool("gettxoutsetinfo", &server.Tool{
		Description: `Returns statistics about the unspent transaction output set.
		
		This RPC provides information about the UTXO set, including:
		- Total number of UTXOs
		- Total amount of bitcoin
		- Total size
		- Height
		- Best block hash
		
		This is useful for:
		- Network analysis
		- Wallet synchronization
		- Blockchain health monitoring`,
		Parameters: map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.GetTxOutSetInfo()
		},
	})

	// Register preciousblock tool
	s.RegisterTool("preciousblock", &server.Tool{
		Description: `Treats a block as if it were received before others with the same work.
		
		This RPC is used to prioritize a specific block in the block tree.
		It's useful for:
		- Testing different chain branches
		- Manual block prioritization
		- Network testing`,
		Parameters: map[string]server.Parameter{
			"blockhash": {
				Type:        "string",
				Description: "The block hash to prioritize",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			blockhash, ok := params["blockhash"].(string)
			if !ok {
				return nil, fmt.Errorf("blockhash must be a string")
			}

			return client.PreciousBlock(blockhash)
		},
	})

	// Register pruneblockchain tool
	s.RegisterTool("pruneblockchain", &server.Tool{
		Description: `Prunes the blockchain up to the specified height.
		
		This RPC is used to prune the blockchain, removing old blocks to save disk space.
		It's useful for:
		- Reducing disk usage
		- Managing storage requirements
		- Light client setup`,
		Parameters: map[string]server.Parameter{
			"height": {
				Type:        "number",
				Description: "The height to prune up to",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			height, ok := params["height"].(float64)
			if !ok {
				return nil, fmt.Errorf("height must be a number")
			}

			return client.PruneBlockChain(int64(height))
		},
	})

	// Register savemempool tool
	s.RegisterTool("savemempool", &server.Tool{
		Description: `Dumps the mempool to disk.
		
		This RPC saves the current mempool state to disk, which is useful for:
		- Persisting transaction data
		- Node recovery
		- Debugging
		
		The mempool is automatically saved on shutdown, but this allows manual saving.`,
		Parameters: map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.SaveMempool()
		},
	})

	// Register scantxoutset tool
	s.RegisterTool("scantxoutset", &server.Tool{
		Description: `Scans the unspent transaction output set for entries that match certain output descriptors.
		
		This RPC is used to scan the UTXO set for specific outputs, which is useful for:
		- Wallet recovery
		- Balance checking
		- Transaction analysis
		
		The scan can be performed using various output descriptors.`,
		Parameters: map[string]server.Parameter{
			"action": {
				Type:        "string",
				Description: "The action to execute (start, abort, status)",
				Required:    true,
			},
			"scanobjects": {
				Type:        "array",
				Description: "The scan objects to use",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			action, ok := params["action"].(string)
			if !ok {
				return nil, fmt.Errorf("action must be a string")
			}

			scanobjects, ok := params["scanobjects"].([]interface{})
			if !ok {
				return nil, fmt.Errorf("scanobjects must be an array")
			}

			return client.ScanTxOutSet(action, scanobjects)
		},
	})

	// Register verifychain tool
	s.RegisterTool("verifychain", &server.Tool{
		Description: `Verifies blockchain database.
		
		This RPC performs a verification of the blockchain database, checking:
		- Block validity
		- Transaction validity
		- Script verification
		- Chain integrity
		
		This is useful for:
		- Database integrity checking
		- Debugging
		- Network health monitoring`,
		Parameters: map[string]server.Parameter{
			"checklevel": {
				Type:        "number",
				Description: "How thorough the block verification is (0-4)",
				Required:    false,
				Default:     3,
			},
			"nblocks": {
				Type:        "number",
				Description: "The number of blocks to check",
				Required:    false,
				Default:     6,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			checklevel := 3
			if v, ok := params["checklevel"].(float64); ok {
				checklevel = int(v)
			}

			nblocks := 6
			if v, ok := params["nblocks"].(float64); ok {
				nblocks = int(v)
			}

			return client.VerifyChain(checklevel, nblocks)
		},
	})

	// Register verifytxoutproof tool
	s.RegisterTool("verifytxoutproof", &server.Tool{
		Description: `Verifies that a proof points to a transaction in a block.
		
		This RPC is used to verify Merkle proofs for transactions, which is useful for:
		- SPV (Simplified Payment Verification)
		- Light client verification
		- Transaction existence proofs`,
		Parameters: map[string]server.Parameter{
			"proof": {
				Type:        "string",
				Description: "The hex-encoded proof",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			proof, ok := params["proof"].(string)
			if !ok {
				return nil, fmt.Errorf("proof must be a string")
			}

			return client.VerifyTxOutProof(proof)
		},
	})
}
