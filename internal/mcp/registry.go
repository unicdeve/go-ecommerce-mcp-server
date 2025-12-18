package mcp

import (
	"context"
	"fmt"

	"github.com/sirupsen/logrus"
)

// ToolFunc is a function that executes a tool
type ToolFunc func(ctx context.Context, args map[string]any) (CallToolResult, error)

// Registry is a registry of tools
type Registry struct {
	tools    map[string]Tool
	Handlers map[string]ToolFunc
	logger   *logrus.Logger
}

// NewRegistry creates a new registry
func NewRegistry(logger *logrus.Logger) *Registry {
	return &Registry{
		tools:    make(map[string]Tool),
		Handlers: make(map[string]ToolFunc),
		logger:   logger,
	}
}

// Register registers a tool
func (r *Registry) Register(tool Tool, handler ToolFunc) {
	r.tools[tool.Name] = tool
	r.Handlers[tool.Name] = handler
	r.logger.WithField("tool", tool.Name).Debug("Registered tool")
}

// ListTools lists all tools
func (r *Registry) ListTools() []Tool {
	tools := make([]Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}

// ExecuteTool executes a tool
func (r *Registry) ExecuteTool(ctx context.Context, name string, args map[string]interface{}) (CallToolResult, error) {
	handler, ok := r.Handlers[name]
	if !ok {
		return CallToolResult{}, fmt.Errorf("tool not found: %s", name)
	}

	return handler(ctx, args)
}
