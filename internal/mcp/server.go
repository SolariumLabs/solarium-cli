// Package mcp is a minimal Model Context Protocol server over stdio
// (newline-delimited JSON-RPC 2.0) exposing the Solarium operations as tools.
package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/SolariumLabs/solarium-cli/internal/api"
	"github.com/SolariumLabs/solarium-cli/internal/ops"
)

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type Server struct {
	Client  *api.Client
	Version string
}

func obj(props map[string]any, required ...string) map[string]any {
	return map[string]any{"type": "object", "properties": props, "required": required}
}

var (
	solutionProp = map[string]any{"type": "string", "description": "Solution id or (part of) its name, from list_solutions."}
	paramsProp   = map[string]any{"type": "object", "description": "Solution parameters from list_solutions. `name` names the instance; deploying an existing name redeploys it."}
	secretProp   = map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"},
		"description": "Secret parameters as {parameter: ENV_VAR_NAME}. The value is read from that environment variable of the MCP server process. Never put a secret value in `parameters`."}
)

var tools = []map[string]any{
	{"name": "whoami", "description": "Show the organization the API key belongs to.", "inputSchema": obj(map[string]any{}),
		"annotations": map[string]any{"readOnlyHint": true}},
	{"name": "list_solutions", "description": "List the solutions that can be deployed: what each is for, how to use it (read this before choosing parameters), its parameters (which are required or secret) and base price.",
		"inputSchema": obj(map[string]any{}), "annotations": map[string]any{"readOnlyHint": true}},
	{"name": "quote", "description": "Price a deployment. Always call this first, show the price (and currency and billing period) to the user, and get their explicit confirmation before calling deploy. Returns a quoteToken for deploy.",
		"inputSchema": obj(map[string]any{"solution": solutionProp, "parameters": paramsProp, "secretEnv": secretProp}, "solution", "parameters"),
		"annotations": map[string]any{"readOnlyHint": true}},
	{"name": "deploy", "description": "Deploy (or redeploy) an application and start billing at the quoted price. Only call after the user confirmed the price from quote. Pass the same solution, parameters and secretEnv as the quote, plus its quoteToken. Fails if the price changed or the quote expired (15 minutes).",
		"inputSchema": obj(map[string]any{"solution": solutionProp, "parameters": paramsProp, "secretEnv": secretProp,
			"quoteToken": map[string]any{"type": "string"}}, "solution", "parameters", "quoteToken"),
		"annotations": map[string]any{"destructiveHint": true, "readOnlyHint": false}},
	{"name": "list_instances", "description": "List the organization's deployed instances with their status and URLs. Use it to find the exact name before redeploying or deleting.",
		"inputSchema": obj(map[string]any{}), "annotations": map[string]any{"readOnlyHint": true}},
	{"name": "delete_instance", "description": "PERMANENTLY delete an instance and its data (for a LAMP stack: files and database). Only call when the user explicitly asked to delete this instance and has confirmed its name. Never delete to retry a failed deploy or to clean up on your own initiative. Set confirm to the instance name.",
		"inputSchema": obj(map[string]any{"name": map[string]any{"type": "string", "description": "Instance name from list_instances."},
			"confirm": map[string]any{"type": "string", "description": "Must equal name; use the name the user typed or confirmed."}}, "name", "confirm"),
		"annotations": map[string]any{"destructiveHint": true, "readOnlyHint": false}},
	{"name": "ci_workflow", "description": "Generate a GitHub Actions workflow that builds the repo's Dockerfile, pushes it to ghcr.io and redeploys an EXISTING Solarium instance on each push (it can never create or bill a new one). Deploy the instance first with quote and deploy. Write the returned text to .github/workflows/solarium-deploy.yml. Container apps only.",
		"inputSchema": obj(map[string]any{"name": map[string]any{"type": "string", "description": "Instance name."},
			"port": map[string]any{"type": "integer"}, "privateRegistry": map[string]any{"type": "boolean", "description": "The image is private."}}, "name"),
		"annotations": map[string]any{"readOnlyHint": true}},
}

// Serve reads requests from in and answers on out until in closes.
func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1<<20), 8<<20)
	enc := json.NewEncoder(out)
	for sc.Scan() {
		var req request
		if json.Unmarshal(sc.Bytes(), &req) != nil || req.Method == "" {
			continue
		}
		if len(req.ID) == 0 { // notification
			continue
		}
		res := response{JSONRPC: "2.0", ID: req.ID}
		result, err := s.handle(ctx, req)
		if err != nil {
			res.Error = &rpcError{Code: -32601, Message: err.Error()}
		} else {
			res.Result = result
		}
		if err := enc.Encode(res); err != nil {
			return err
		}
	}
	return sc.Err()
}

func (s *Server) handle(ctx context.Context, req request) (any, error) {
	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &p)
		if p.ProtocolVersion == "" {
			p.ProtocolVersion = "2025-06-18"
		}
		return map[string]any{"protocolVersion": p.ProtocolVersion, "capabilities": map[string]any{"tools": map[string]any{}},
			"serverInfo": map[string]any{"name": "solarium", "version": s.Version}}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": tools}, nil
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		text, err := s.call(ctx, p.Name, p.Arguments)
		if err != nil {
			return map[string]any{"isError": true, "content": []map[string]any{{"type": "text", "text": err.Error()}}}, nil
		}
		return map[string]any{"content": []map[string]any{{"type": "text", "text": text}}}, nil
	}
	return nil, fmt.Errorf("method not found: %s", req.Method)
}

type deployArgs struct {
	Solution   string            `json:"solution"`
	Parameters map[string]any    `json:"parameters"`
	SecretEnv  map[string]string `json:"secretEnv"`
	QuoteToken string            `json:"quoteToken"`
}

func (s *Server) request(ctx context.Context, a deployArgs) (*api.DeployRequest, *api.Solution, error) {
	sol, err := ops.FindSolution(ctx, s.Client, a.Solution)
	if err != nil {
		return nil, nil, err
	}
	if a.Parameters == nil {
		a.Parameters = map[string]any{}
	}
	if err := ops.ResolveSecrets(a.Parameters, a.SecretEnv); err != nil {
		return nil, nil, err
	}
	return &api.DeployRequest{SolutionID: sol.ID, Parameters: a.Parameters, QuoteToken: a.QuoteToken}, sol, nil
}

func pretty(v any) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}

func (s *Server) call(ctx context.Context, name string, raw json.RawMessage) (string, error) {
	switch name {
	case "whoami":
		o, err := s.Client.Whoami(ctx)
		if err != nil {
			return "", err
		}
		return pretty(o), nil
	case "list_solutions":
		sols, err := s.Client.Solutions(ctx)
		if err != nil {
			return "", err
		}
		var b strings.Builder
		for _, sol := range sols {
			b.WriteString(ops.FormatSolution(sol) + "\n")
		}
		return b.String(), nil
	case "quote", "deploy":
		var a deployArgs
		if err := json.Unmarshal(raw, &a); err != nil {
			return "", err
		}
		req, _, err := s.request(ctx, a)
		if err != nil {
			return "", err
		}
		if name == "quote" {
			q, err := s.Client.Quote(ctx, *req)
			if err != nil {
				return "", err
			}
			return ops.FormatQuote(q) + "\n\n" + pretty(q), nil
		}
		d, err := s.Client.Deploy(ctx, *req)
		if err != nil {
			return "", err
		}
		return "Deployed at " + d.Price + "\n\n" + pretty(d.Instance), nil
	case "list_instances":
		items, err := s.Client.Instances(ctx)
		if err != nil {
			return "", err
		}
		return pretty(items), nil
	case "delete_instance":
		var a struct {
			Name    string `json:"name"`
			Confirm string `json:"confirm"`
		}
		if err := json.Unmarshal(raw, &a); err != nil {
			return "", err
		}
		if a.Name == "" || a.Confirm != a.Name {
			return "", fmt.Errorf("confirm must equal name: ask the user to confirm the instance name before deleting")
		}
		i, err := s.Client.DeleteInstance(ctx, a.Name, a.Confirm)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Deleting %s (%s)", i.Name, i.Status), nil
	case "ci_workflow":
		var a struct {
			Name            string `json:"name"`
			Port            int    `json:"port"`
			PrivateRegistry bool   `json:"privateRegistry"`
		}
		if err := json.Unmarshal(raw, &a); err != nil {
			return "", err
		}
		if a.Name == "" {
			return "", fmt.Errorf("name is required")
		}
		return ops.GitHubWorkflow(ops.CIOptions{Name: a.Name, Port: a.Port, PrivateRegistry: a.PrivateRegistry}), nil
	}
	return "", fmt.Errorf("unknown tool %q", name)
}

// Run serves on stdin/stdout.
func (s *Server) Run(ctx context.Context) error { return s.Serve(ctx, os.Stdin, os.Stdout) }
