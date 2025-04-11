package main

import (
	"context"
	"fmt"
	"os"

	"github.com/btcsuite/btcd/rpcclient"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	// Connect to local Bitcoin Core RPC server using HTTP post mode.
	connConfig := &rpcclient.ConnConfig{
		Host:         "localhost:8334",
		User:         "yourrpcuser",
		Pass:         "yourrpcpassword",
		HTTPPostMode: true, // Bitcoin core only supports HTTP POST mode
		DisableTLS:   true, // Bitcoin core does not provide TLS by default
	}

	client, err := rpcclient.New(connConfig, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating client: %v\n", err)
		return
	}
	defer client.Shutdown()

	fmt.Println("Successfully connected to Bitcoin node")

	// Create MCP server
	mcpServer := server.NewMCPServer(
		"bitcoin-mcp",
		"0.1.0",
		server.WithToolCapabilities(true),
	)

	// Add tools
	mcpServer.AddTool(
		mcp.NewTool("getblockchaininfo",
			mcp.WithDescription("Get information about the blockchain"),
		),
		server.ToolHandlerFunc(func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			info, err := client.GetBlockChainInfo()
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			return mcp.NewToolResultText(fmt.Sprintf("%+v", info)), nil
		}),
	)

	mcpServer.AddTool(
		mcp.NewTool("getblockcount",
			mcp.WithDescription("Get the current block count"),
		),
		server.ToolHandlerFunc(func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			count, err := client.GetBlockCount()
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			return mcp.FormatNumberResult(float64(count)), nil
		}),
	)

	mcpServer.AddTool(
		mcp.NewTool("getblockhash",
			mcp.WithDescription("Get the hash of a block at a given height"),
			mcp.WithNumber("height",
				mcp.Description("The block height"),
				mcp.Required(),
			),
		),
		server.ToolHandlerFunc(func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			height, ok := req.Params.Arguments["height"].(float64)
			if !ok {
				return mcp.NewToolResultError("height parameter is required and must be a number"), nil
			}
			hash, err := client.GetBlockHash(int64(height))
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			return mcp.NewToolResultText(hash.String()), nil
		}),
	)

	// Create SSE server
	sseServer := server.NewSSEServer(mcpServer,
		server.WithBaseURL("http://localhost:8080"),
		server.WithBasePath("/mcp"),
	)

	// Start the server
	if err := sseServer.Start(":8080"); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting MCP server: %v\n", err)
		return
	}
}
