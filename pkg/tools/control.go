package tools

import (
	"context"

	"bitcoin-mcp/pkg/bitcoin"
	"bitcoin-mcp/pkg/server"
)

// RegisterControlTools registers all control-related tools with the MCP server
func RegisterControlTools(s *server.Server, client *bitcoin.Client) {
	// Register getmemoryinfo tool
	s.RegisterTool("getmemoryinfo", &server.Tool{
		Description: "Returns an object containing information about memory usage",
		Parameters: map[string]server.Parameter{
			"mode": {
				Type:        "string",
				Description: "Determines what kind of information is returned",
				Required:    false,
				Default:     "stats",
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			mode := "stats"
			if v, ok := params["mode"].(string); ok {
				mode = v
			}

			return client.GetMemoryInfo(mode)
		},
	})

	// Register getrpcinfo tool
	s.RegisterTool("getrpcinfo", &server.Tool{
		Description: "Returns details about the RPC server",
		Parameters:  map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.GetRPCInfo()
		},
	})

	// Register help tool
	s.RegisterTool("help", &server.Tool{
		Description: "List all commands, or get help for a specified command",
		Parameters: map[string]server.Parameter{
			"command": {
				Type:        "string",
				Description: "The command to get help on",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			var command string
			if v, ok := params["command"].(string); ok {
				command = v
			}

			return client.Help(command)
		},
	})

	// Register logging tool
	s.RegisterTool("logging", &server.Tool{
		Description: "Gets and sets the logging configuration",
		Parameters: map[string]server.Parameter{
			"include": {
				Type:        "array",
				Description: "The categories to include in logging",
				Required:    false,
			},
			"exclude": {
				Type:        "array",
				Description: "The categories to exclude from logging",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			var include, exclude []string
			if i, ok := params["include"].([]interface{}); ok {
				for _, v := range i {
					if str, ok := v.(string); ok {
						include = append(include, str)
					}
				}
			}
			if e, ok := params["exclude"].([]interface{}); ok {
				for _, v := range e {
					if str, ok := v.(string); ok {
						exclude = append(exclude, str)
					}
				}
			}

			return client.Logging(include, exclude)
		},
	})

	// Register stop tool
	s.RegisterTool("stop", &server.Tool{
		Description: "Stop Bitcoin server",
		Parameters:  map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.Stop()
		},
	})

	// Register uptime tool
	s.RegisterTool("uptime", &server.Tool{
		Description: "Returns the total uptime of the server",
		Parameters:  map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.Uptime()
		},
	})
}
