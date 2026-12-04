package mcp

import (
	"encoding/json"
	"fmt"
)

// MergeConfig adds the asv stdio server and keeps every other server.
func MergeConfig(existing []byte, exe string) ([]byte, error) {
	root := map[string]any{}
	if len(existing) > 0 {
		if err := json.Unmarshal(existing, &root); err != nil {
			return nil, err
		}
	}
	servers, _ := root["mcpServers"].(map[string]any)
	if servers == nil {
		servers = map[string]any{}
	}
	servers["asv"] = map[string]any{"command": exe, "args": []string{"mcp"}}
	root["mcpServers"] = servers
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, err
	}
	if exe == "" {
		return nil, fmt.Errorf("mcp command is empty")
	}
	return out, nil
}
