# Bitcoin MCP Server Specification

## Overview

The Bitcoin MCP (Model Context Protocol) Server is a Go-based service that provides a unified interface to interact with a Bitcoin node through various RPC commands. It organizes Bitcoin RPC functionality into logical categories and provides a clean, well-documented API for accessing blockchain data and operations.

## Architecture

The server is built with the following components:

1. **Bitcoin Client (`pkg/bitcoin/client.go`)**
   - Handles direct communication with the Bitcoin node
   - Implements JSON-RPC protocol
   - Manages authentication and request/response handling

2. **Tool Categories**
   - Blockchain Tools (`pkg/tools/blockchain.go`)
   - Control Tools (`pkg/tools/control.go`)
   - Generating Tools (`pkg/tools/generating.go`)
   - Mining Tools (`pkg/tools/mining.go`)
   - Network Tools (`pkg/tools/network.go`)
   - Raw Transaction Tools (`pkg/tools/rawtransactions.go`)
   - Utility Tools (`pkg/tools/util.go`)

## API Categories

### 1. Blockchain Operations

#### Block Information
- `getblockchaininfo`: Returns blockchain state information
  - Chain name, block count, difficulty, verification progress
  - Pruning status, softfork status, warnings

- `getblockcount`: Returns current blockchain height
- `getblockhash`: Returns block hash for a given height
- `getblock`: Returns detailed block information
- `getblockheader`: Returns block header information
- `getblockstats`: Returns block statistics
- `getblockfilter`: Returns BIP 157 content filters

#### Chain Analysis
- `getchaintips`: Returns information about blockchain tips
- `getchaintxstats`: Returns transaction statistics
- `getdifficulty`: Returns current mining difficulty
- `gettxoutsetinfo`: Returns UTXO set statistics

#### Verification
- `verifychain`: Verifies blockchain database
- `verifytxoutproof`: Verifies transaction proofs

### 2. Mempool Operations

- `getmempoolinfo`: Returns mempool state information
- `getrawmempool`: Returns transaction IDs in mempool
- `savemempool`: Saves mempool to disk

### 3. UTXO Operations

- `gettxout`: Returns UTXO details
- `scantxoutset`: Scans UTXO set for specific outputs

### 4. Blockchain Management

- `preciousblock`: Prioritizes specific blocks
- `pruneblockchain`: Prunes blockchain data

## Error Handling

The server implements comprehensive error handling:
- RPC call failures
- Invalid parameters
- Authentication errors
- Network errors
- JSON parsing errors

## Security

- Basic authentication for Bitcoin RPC access
- Secure parameter validation
- Error message sanitization
- Input validation for all RPC parameters

## Usage Examples

### Getting Blockchain Information
```go
info, err := client.GetBlockChainInfo()
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Current block height: %d\n", info["blocks"])
```

### Retrieving Block Data
```go
block, err := client.GetBlock("0000000000000000000123456789abcdef", true)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Block transactions: %d\n", len(block["tx"]))
```

### Mempool Analysis
```go
mempool, err := client.GetMempoolInfo()
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Mempool size: %d transactions\n", mempool["size"])
```

## Configuration

The server requires the following configuration:
- Bitcoin RPC URL
- RPC username
- RPC password

## Dependencies

- Go standard library
- Bitcoin Core RPC interface
- JSON-RPC 2.0 protocol

## Best Practices

1. **Error Handling**
   - Always check for errors
   - Use appropriate error messages
   - Handle network timeouts

2. **Resource Management**
   - Close connections properly
   - Manage memory efficiently
   - Handle large responses appropriately

3. **Security**
   - Never expose RPC credentials
   - Validate all input parameters
   - Sanitize error messages

4. **Performance**
   - Use appropriate timeouts
   - Cache frequently accessed data
   - Batch operations when possible

## Limitations

1. **Rate Limiting**
   - Bitcoin RPC calls may be rate-limited
   - Consider implementing client-side rate limiting

2. **Resource Usage**
   - Some operations may be resource-intensive
   - Large blockchain queries may require significant memory

3. **Network Dependencies**
   - Requires stable network connection
   - Bitcoin node must be running and accessible

## Future Enhancements

1. **Caching Layer**
   - Implement response caching
   - Cache frequently accessed data

2. **WebSocket Support**
   - Real-time blockchain updates
   - Mempool monitoring

3. **Advanced Analytics**
   - Transaction pattern analysis
   - Network health monitoring

4. **Extended API**
   - Additional Bitcoin RPC methods
   - Custom query capabilities

## Contributing

1. Follow Go coding standards
2. Include comprehensive tests
3. Update documentation
4. Maintain backward compatibility

## License

[Specify License Information] 