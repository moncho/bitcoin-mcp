package tools

import (
	"context"
	"fmt"

	"bitcoin-mcp/pkg/bitcoin"
	"bitcoin-mcp/pkg/server"
)

// RegisterNetworkTools registers all network-related tools with the MCP server
func RegisterNetworkTools(s *server.Server, client *bitcoin.Client) {
	// Register addnode tool
	s.RegisterTool("addnode", &server.Tool{
		Description: "Attempts to add or remove a node from the addnode list",
		Parameters: map[string]server.Parameter{
			"node": {
				Type:        "string",
				Description: "The node (see getpeerinfo for nodes)",
				Required:    true,
			},
			"command": {
				Type:        "string",
				Description: "'add' to add a node to the list, 'remove' to remove a node from the list, 'onetry' to try a connection to the node once",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			node, ok := params["node"].(string)
			if !ok {
				return nil, fmt.Errorf("node must be a string")
			}

			command, ok := params["command"].(string)
			if !ok {
				return nil, fmt.Errorf("command must be a string")
			}

			return client.AddNode(node, command)
		},
	})

	// Register clearbanned tool
	s.RegisterTool("clearbanned", &server.Tool{
		Description: "Clear all banned IPs",
		Parameters:  map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.ClearBanned()
		},
	})

	// Register disconnectnode tool
	s.RegisterTool("disconnectnode", &server.Tool{
		Description: "Immediately disconnects from the specified peer node",
		Parameters: map[string]server.Parameter{
			"address": {
				Type:        "string",
				Description: "The IP address/port of the node",
				Required:    false,
			},
			"nodeid": {
				Type:        "number",
				Description: "The node ID",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			var address string
			if v, ok := params["address"].(string); ok {
				address = v
			}

			var nodeid int64
			if v, ok := params["nodeid"].(float64); ok {
				nodeid = int64(v)
			}

			return client.DisconnectNode(address, nodeid)
		},
	})

	// Register getaddednodeinfo tool
	s.RegisterTool("getaddednodeinfo", &server.Tool{
		Description: "Returns information about the given added node, or all added nodes",
		Parameters: map[string]server.Parameter{
			"node": {
				Type:        "string",
				Description: "If provided, return information about this specific node, otherwise all nodes are returned",
				Required:    false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			var node string
			if v, ok := params["node"].(string); ok {
				node = v
			}

			return client.GetAddedNodeInfo(node)
		},
	})

	// Register getconnectioncount tool
	s.RegisterTool("getconnectioncount", &server.Tool{
		Description: "Returns the number of connections to other nodes",
		Parameters:  map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.GetConnectionCount()
		},
	})

	// Register getnettotals tool
	s.RegisterTool("getnettotals", &server.Tool{
		Description: "Returns information about network traffic, including bytes in, bytes out, and current time",
		Parameters:  map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.GetNetTotals()
		},
	})

	// Register getnetworkinfo tool
	s.RegisterTool("getnetworkinfo", &server.Tool{
		Description: "Returns an object containing various state info regarding P2P networking",
		Parameters:  map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.GetNetworkInfo()
		},
	})

	// Register getnodeaddresses tool
	s.RegisterTool("getnodeaddresses", &server.Tool{
		Description: "Return known addresses which can potentially be used to find new nodes in the network",
		Parameters: map[string]server.Parameter{
			"count": {
				Type:        "number",
				Description: "How many addresses to return. Limited to the smaller of 2500 or the number of known addresses",
				Required:    false,
				Default:     1,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			count := 1
			if v, ok := params["count"].(float64); ok {
				count = int(v)
			}

			return client.GetNodeAddresses(count)
		},
	})

	// Register getpeerinfo tool
	s.RegisterTool("getpeerinfo", &server.Tool{
		Description: "Returns data about each connected network node as a json array of objects",
		Parameters:  map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.GetPeerInfo()
		},
	})

	// Register listbanned tool
	s.RegisterTool("listbanned", &server.Tool{
		Description: "List all banned IPs/Subnets",
		Parameters:  map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.ListBanned()
		},
	})

	// Register ping tool
	s.RegisterTool("ping", &server.Tool{
		Description: "Requests that a ping be sent to all other nodes, to measure ping time",
		Parameters:  map[string]server.Parameter{},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			return client.Ping()
		},
	})

	// Register setban tool
	s.RegisterTool("setban", &server.Tool{
		Description: "Attempts to add or remove an IP/Subnet from the banned list",
		Parameters: map[string]server.Parameter{
			"subnet": {
				Type:        "string",
				Description: "The IP/Subnet (see getpeerinfo for nodes) with an optional netmask (default is /32 = single IP)",
				Required:    true,
			},
			"command": {
				Type:        "string",
				Description: "'add' to add an IP/Subnet to the list, 'remove' to remove an IP/Subnet from the list",
				Required:    true,
			},
			"bantime": {
				Type:        "number",
				Description: "Time in seconds how long (or until when if [absolute] is set) the IP is banned",
				Required:    false,
			},
			"absolute": {
				Type:        "boolean",
				Description: "If set, the bantime must be an absolute timestamp in seconds since epoch (Jan 1 1970 GMT)",
				Required:    false,
				Default:     false,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			subnet, ok := params["subnet"].(string)
			if !ok {
				return nil, fmt.Errorf("subnet must be a string")
			}

			command, ok := params["command"].(string)
			if !ok {
				return nil, fmt.Errorf("command must be a string")
			}

			var bantime int64
			if v, ok := params["bantime"].(float64); ok {
				bantime = int64(v)
			}

			absolute := false
			if v, ok := params["absolute"].(bool); ok {
				absolute = v
			}

			return client.SetBan(subnet, command, bantime, absolute)
		},
	})

	// Register setnetworkactive tool
	s.RegisterTool("setnetworkactive", &server.Tool{
		Description: "Disable/enable all p2p network activity",
		Parameters: map[string]server.Parameter{
			"state": {
				Type:        "boolean",
				Description: "True to enable networking, false to disable",
				Required:    true,
			},
		},
		Function: func(ctx context.Context, params map[string]interface{}) (interface{}, error) {
			state, ok := params["state"].(bool)
			if !ok {
				return nil, fmt.Errorf("state must be a boolean")
			}

			return client.SetNetworkActive(state)
		},
	})
}
