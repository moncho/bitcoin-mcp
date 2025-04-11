package server

import (
	"context"
)

// Parameter defines a tool parameter
type Parameter struct {
	Type        string
	Description string
	Required    bool
	Default     any
}

// Tool represents a tool that can be registered with the server
type Tool struct {
	Description string
	Parameters  map[string]Parameter
	Function    func(ctx context.Context, params map[string]any) (any, error)
}

// Server represents the MCP server
type Server struct {
	tools map[string]*Tool
}

// NewServer creates a new MCP server
func NewServer() *Server {
	return &Server{
		tools: make(map[string]*Tool),
	}
}

// RegisterTool registers a new tool with the server
func (s *Server) RegisterTool(name string, tool *Tool) {
	s.tools[name] = tool
}

// GetTool returns a tool by name
func (s *Server) GetTool(name string) (*Tool, bool) {
	tool, ok := s.tools[name]
	return tool, ok
}
