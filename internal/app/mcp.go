// mcp.go serves the control interface as a Model Context Protocol server:
// JSON-RPC 2.0 over HTTP, or over the app's standard input and output. An
// AI client, or a script, drives the window through it the way a person
// does, one tool at a time.
package app

import (
	"bufio"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

// protocolVersion is the MCP revision the server speaks.
const protocolVersion = "2025-06-18"

// rpcRequest is one JSON-RPC message of a client.
type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// rpcError is what a failed request answers with.
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// rpcResponse is the answer to one request, or nil for a notification.
type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// rpc answers one message of the protocol, or nil for a notification.
func (a *App) rpc(req rpcRequest) *rpcResponse {
	resp := &rpcResponse{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		resp.Result = map[string]any{
			"protocolVersion": protocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "sshterm", "version": "0.1.0"},
		}
	case "notifications/initialized", "notifications/cancelled":
		return nil
	case "ping":
		resp.Result = map[string]any{}
	case "tools/list":
		resp.Result = map[string]any{"tools": toolList()}
	case "tools/call":
		var p struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			resp.Error = &rpcError{Code: -32602, Message: "params: " + err.Error()}
			return resp
		}
		value, err := a.call(p.Name, p.Arguments)
		if err != nil {
			resp.Result = map[string]any{
				"content": []any{map[string]any{"type": "text", "text": err.Error()}},
				"isError": true,
			}
			return resp
		}
		out, err := json.MarshalIndent(value, "", "  ")
		if err != nil {
			resp.Error = &rpcError{Code: -32603, Message: err.Error()}
			return resp
		}
		resp.Result = map[string]any{
			"content": []any{map[string]any{"type": "text", "text": string(out)}},
		}
	default:
		resp.Error = &rpcError{Code: -32601, Message: "no method " + req.Method}
	}
	return resp
}

// toolList is the tools as the protocol lists them.
func toolList() []any {
	out := make([]any, 0, len(tools))
	for _, t := range tools {
		out = append(out, map[string]any{
			"name": t.name, "description": t.desc, "inputSchema": t.schema,
		})
	}
	return out
}

// serveMCP answers the control interface over HTTP until the process
// ends. The paths are /mcp for the protocol, /call for one tool by name,
// /tools for what there is, and /health for whether the app is up.
func (a *App) serveMCP(addr string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", a.mcpHealth)
	mux.HandleFunc("/tools", a.mcpTools)
	mux.HandleFunc("/call", a.mcpCall)
	mux.HandleFunc("/mcp", a.mcpMessage)
	go func() {
		log.Printf("mcp: http://%s (protocol: POST /mcp, tools: GET /tools, calls: POST /call)", addr)
		if err := http.ListenAndServe(addr, mux); err != nil {
			log.Printf("mcp: %v", err)
		}
	}()
}

// mcpHealth answers whether the window is there and how many tools it has.
func (a *App) mcpHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": "sshterm", "tools": len(tools)})
}

// mcpTools answers the tool table, schemas included.
func (a *App) mcpTools(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"tools": toolList()})
}

// mcpCall answers one tool by name, off the window thread when the tool asks
// for it.
func (a *App) mcpCall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST a call"})
		return
	}
	var p struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err == nil {
		err = json.Unmarshal(body, &p)
	}
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	value, err := a.call(p.Name, p.Arguments)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "result": value})
}

// mcpMessage answers a JSON-RPC message, a batch or a single one.
func (a *App) mcpMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST a JSON-RPC message"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: err.Error()}})
		return
	}
	if strings.HasPrefix(strings.TrimSpace(string(body)), "[") {
		a.mcpBatch(w, body)
		return
	}
	var req rpcRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: err.Error()}})
		return
	}
	if resp := a.rpc(req); resp != nil {
		writeJSON(w, http.StatusOK, resp)
	} else {
		w.WriteHeader(http.StatusAccepted)
	}
}

// mcpBatch answers a JSON-RPC batch: the answers to its requests, notices
// left out.
func (a *App) mcpBatch(w http.ResponseWriter, body []byte) {
	var reqs []rpcRequest
	if err := json.Unmarshal(body, &reqs); err != nil {
		writeJSON(w, http.StatusBadRequest, rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: err.Error()}})
		return
	}
	out := make([]*rpcResponse, 0, len(reqs))
	for _, req := range reqs {
		if resp := a.rpc(req); resp != nil {
			out = append(out, resp)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// serveStdio answers the control interface on the standard input and
// output, one JSON-RPC message a line, as the protocol's stdio transport
// has it. The log keeps to the standard error, which the client reads as
// the server's own words.
func (a *App) serveStdio() {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 0, 1<<16), 1<<20)
	out := json.NewEncoder(os.Stdout)
	log.Printf("mcp: on the standard input and output")
	for in.Scan() {
		line := strings.TrimSpace(in.Text())
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			out.Encode(rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: "parse: " + err.Error()}})
			continue
		}
		if resp := a.rpc(req); resp != nil {
			out.Encode(resp)
		}
	}
	if err := in.Err(); err != nil {
		log.Printf("mcp: %v", err)
	}
}

// writeJSON writes one JSON answer.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		log.Printf("mcp: %v", err)
	}
}
