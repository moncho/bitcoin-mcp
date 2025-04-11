package bitcoin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

// Client represents a Bitcoin RPC client
type Client struct {
	URL      string
	Username string
	Password string
}

// NewClient creates a new Bitcoin RPC client
func NewClient(url, username, password string) *Client {
	return &Client{
		URL:      url,
		Username: username,
		Password: password,
	}
}

// call makes an RPC call to the Bitcoin node
func (c *Client) call(method string, params []any) (json.RawMessage, error) {
	request := struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
		Method  string `json:"method"`
		Params  []any  `json:"params"`
	}{
		JSONRPC: "2.0",
		ID:      1,
		Method:  method,
		Params:  params,
	}

	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %v", err)
	}

	req, err := http.NewRequest("POST", c.URL, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	req.SetBasicAuth(c.Username, c.Password)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	var result struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	if result.Error != nil {
		return nil, fmt.Errorf("RPC error: %s", result.Error.Message)
	}

	return result.Result, nil
}

// GetBlockChainInfo returns information about the blockchain
func (c *Client) GetBlockChainInfo() (map[string]any, error) {
	result, err := c.call("getblockchaininfo", nil)
	if err != nil {
		return nil, err
	}

	var info map[string]any
	if err := json.Unmarshal(result, &info); err != nil {
		return nil, fmt.Errorf("failed to unmarshal result: %v", err)
	}

	return info, nil
}

// GetBlockCount returns the current block count
func (c *Client) GetBlockCount() (int64, error) {
	result, err := c.call("getblockcount", nil)
	if err != nil {
		return 0, err
	}

	var count int64
	if err := json.Unmarshal(result, &count); err != nil {
		return 0, fmt.Errorf("failed to unmarshal result: %v", err)
	}

	return count, nil
}

// GetBlockHash returns the hash of a block at a given height
func (c *Client) GetBlockHash(height int64) (string, error) {
	result, err := c.call("getblockhash", []any{height})
	if err != nil {
		return "", err
	}

	var hash string
	if err := json.Unmarshal(result, &hash); err != nil {
		return "", fmt.Errorf("failed to unmarshal result: %v", err)
	}

	return hash, nil
}

// GetBlock returns a block by its hash
func (c *Client) GetBlock(hash string, verbose bool) (any, error) {
	result, err := c.call("getblock", []any{hash, verbose})
	if err != nil {
		return nil, err
	}

	if verbose {
		var block map[string]any
		if err := json.Unmarshal(result, &block); err != nil {
			return nil, fmt.Errorf("failed to unmarshal result: %v", err)
		}
		return block, nil
	}

	var block string
	if err := json.Unmarshal(result, &block); err != nil {
		return nil, fmt.Errorf("failed to unmarshal result: %v", err)
	}
	return block, nil
}

// GetBlockFilter returns the BIP 157 content filter for a particular block
func (c *Client) GetBlockFilter(blockhash, filtertype string) (map[string]any, error) {
	result, err := c.call("getblockfilter", []any{blockhash, filtertype})
	if err != nil {
		return nil, err
	}

	var filter map[string]any
	if err := json.Unmarshal(result, &filter); err != nil {
		return nil, fmt.Errorf("failed to unmarshal result: %v", err)
	}

	return filter, nil
}

// GetBlockHeader returns block header information for the specified block hash
func (c *Client) GetBlockHeader(blockhash string, verbose bool) (any, error) {
	result, err := c.call("getblockheader", []any{blockhash, verbose})
	if err != nil {
		return nil, err
	}

	if verbose {
		var header map[string]any
		if err := json.Unmarshal(result, &header); err != nil {
			return nil, fmt.Errorf("failed to unmarshal result: %v", err)
		}
		return header, nil
	}

	var header string
	if err := json.Unmarshal(result, &header); err != nil {
		return nil, fmt.Errorf("failed to unmarshal result: %v", err)
	}
	return header, nil
}

// GetBlockStats returns block statistics for the specified block hash or height
func (c *Client) GetBlockStats(hashOrHeight string, stats []string) (map[string]any, error) {
	params := []any{hashOrHeight}
	if len(stats) > 0 {
		params = append(params, stats)
	}

	result, err := c.call("getblockstats", params)
	if err != nil {
		return nil, err
	}

	var statsResult map[string]any
	if err := json.Unmarshal(result, &statsResult); err != nil {
		return nil, fmt.Errorf("failed to unmarshal result: %v", err)
	}

	return statsResult, nil
}

// GetChainTips returns information about all known tips in the block tree
func (c *Client) GetChainTips() ([]map[string]any, error) {
	result, err := c.call("getchaintips", nil)
	if err != nil {
		return nil, err
	}

	var tips []map[string]any
	if err := json.Unmarshal(result, &tips); err != nil {
		return nil, fmt.Errorf("failed to unmarshal result: %v", err)
	}

	return tips, nil
}

// GetChainTxStats returns statistics about the total number and rate of transactions in the chain
func (c *Client) GetChainTxStats(nblocks int64, blockhash string) (map[string]any, error) {
	params := []any{}
	if nblocks > 0 {
		params = append(params, nblocks)
	}
	if blockhash != "" {
		params = append(params, blockhash)
	}

	result, err := c.call("getchaintxstats", params)
	if err != nil {
		return nil, err
	}

	var stats map[string]any
	if err := json.Unmarshal(result, &stats); err != nil {
		return nil, fmt.Errorf("failed to unmarshal result: %v", err)
	}

	return stats, nil
}

// GetDifficulty returns the proof-of-work difficulty as a multiple of the minimum difficulty
func (c *Client) GetDifficulty() (float64, error) {
	result, err := c.call("getdifficulty", nil)
	if err != nil {
		return 0, err
	}

	var difficulty float64
	if err := json.Unmarshal(result, &difficulty); err != nil {
		return 0, fmt.Errorf("failed to unmarshal result: %v", err)
	}

	return difficulty, nil
}

// GetMempoolInfo returns details on the active state of the TX memory pool
func (c *Client) GetMempoolInfo() (map[string]any, error) {
	result, err := c.call("getmempoolinfo", nil)
	if err != nil {
		return nil, err
	}

	var info map[string]any
	if err := json.Unmarshal(result, &info); err != nil {
		return nil, fmt.Errorf("failed to unmarshal result: %v", err)
	}

	return info, nil
}

// GetRawMempool returns all transaction ids in memory pool
func (c *Client) GetRawMempool(verbose bool) (any, error) {
	result, err := c.call("getrawmempool", []any{verbose})
	if err != nil {
		return nil, err
	}

	if verbose {
		var mempool map[string]any
		if err := json.Unmarshal(result, &mempool); err != nil {
			return nil, fmt.Errorf("failed to unmarshal result: %v", err)
		}
		return mempool, nil
	}

	var txids []string
	if err := json.Unmarshal(result, &txids); err != nil {
		return nil, fmt.Errorf("failed to unmarshal result: %v", err)
	}
	return txids, nil
}

// GetTxOut returns details about an unspent transaction output
func (c *Client) GetTxOut(txid string, n int, includeMempool bool) (map[string]any, error) {
	result, err := c.call("gettxout", []any{txid, n, includeMempool})
	if err != nil {
		return nil, err
	}

	var txout map[string]any
	if err := json.Unmarshal(result, &txout); err != nil {
		return nil, fmt.Errorf("failed to unmarshal result: %v", err)
	}

	return txout, nil
}

// GetTxOutSetInfo returns statistics about the unspent transaction output set
func (c *Client) GetTxOutSetInfo() (map[string]any, error) {
	result, err := c.call("gettxoutsetinfo", nil)
	if err != nil {
		return nil, err
	}

	var info map[string]any
	if err := json.Unmarshal(result, &info); err != nil {
		return nil, fmt.Errorf("failed to unmarshal result: %v", err)
	}

	return info, nil
}

// PreciousBlock treats a block as if it were received before others with the same work
func (c *Client) PreciousBlock(blockhash string) error {
	_, err := c.call("preciousblock", []any{blockhash})
	return err
}

// PruneBlockChain prunes the blockchain up to the specified height
func (c *Client) PruneBlockChain(height int64) (int64, error) {
	result, err := c.call("pruneblockchain", []any{height})
	if err != nil {
		return 0, err
	}

	var prunedHeight int64
	if err := json.Unmarshal(result, &prunedHeight); err != nil {
		return 0, fmt.Errorf("failed to unmarshal result: %v", err)
	}

	return prunedHeight, nil
}

// SaveMempool dumps the mempool to disk
func (c *Client) SaveMempool() error {
	_, err := c.call("savemempool", nil)
	return err
}

// ScanTxOutSet scans the unspent transaction output set for entries that match certain output descriptors
func (c *Client) ScanTxOutSet(action string, scanobjects []any) (map[string]any, error) {
	result, err := c.call("scantxoutset", []any{action, scanobjects})
	if err != nil {
		return nil, err
	}

	var scanResult map[string]any
	if err := json.Unmarshal(result, &scanResult); err != nil {
		return nil, fmt.Errorf("failed to unmarshal result: %v", err)
	}

	return scanResult, nil
}

// VerifyChain verifies blockchain database
func (c *Client) VerifyChain(checklevel, nblocks int) (bool, error) {
	result, err := c.call("verifychain", []any{checklevel, nblocks})
	if err != nil {
		return false, err
	}

	var verified bool
	if err := json.Unmarshal(result, &verified); err != nil {
		return false, fmt.Errorf("failed to unmarshal result: %v", err)
	}

	return verified, nil
}

// VerifyTxOutProof verifies that a proof points to a transaction in a block
func (c *Client) VerifyTxOutProof(proof string) ([]string, error) {
	result, err := c.call("verifytxoutproof", []any{proof})
	if err != nil {
		return nil, err
	}

	var txids []string
	if err := json.Unmarshal(result, &txids); err != nil {
		return nil, fmt.Errorf("failed to unmarshal result: %v", err)
	}

	return txids, nil
}
