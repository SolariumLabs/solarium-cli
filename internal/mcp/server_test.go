package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SolariumLabs/solarium-cli/internal/api"
)

func fakeAPI(t *testing.T, deployBody *map[string]any) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/solutions", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"id":4,"name":"Single Container Application","basePrice":"5.00","billingPeriod":"MONTHLY","trialLength":0,"parameters":[]}]`))
	})
	mux.HandleFunc("/v1/quotes", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"solutionId":4,"solutionName":"Single Container Application","price":"7.50","currency":"CAD","billingPeriod":"MONTHLY","trialLength":0,"quoteToken":"tok","expiresAt":"x"}`))
	})
	mux.HandleFunc("/v1/deployments", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(deployBody)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"instance":{"name":"web"},"price":"7.50"}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func call(t *testing.T, s *Server, lines ...string) []map[string]any {
	t.Helper()
	var out strings.Builder
	if err := s.Serve(context.Background(), strings.NewReader(strings.Join(lines, "\n")+"\n"), &out); err != nil {
		t.Fatal(err)
	}
	var res []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("%q: %v", l, err)
		}
		res = append(res, m)
	}
	return res
}

func resultText(t *testing.T, m map[string]any) (string, bool) {
	t.Helper()
	r := m["result"].(map[string]any)
	isErr, _ := r["isError"].(bool)
	return r["content"].([]any)[0].(map[string]any)["text"].(string), isErr
}

func TestQuoteThenDeployWithSecretFromEnv(t *testing.T) {
	var deployed map[string]any
	srv := fakeAPI(t, &deployed)
	t.Setenv("REG_PW", "s3cret")
	s := &Server{Client: api.New(srv.URL, "1$k"), Version: "test"}

	res := call(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"quote","arguments":{"solution":"single container","parameters":{"name":"web"},"secretEnv":{"registry_password":"REG_PW"}}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"deploy","arguments":{"solution":"4","parameters":{"name":"web"},"secretEnv":{"registry_password":"REG_PW"},"quoteToken":"tok"}}}`,
	)
	if len(res) != 4 { // the notification gets no answer
		t.Fatalf("got %d answers", len(res))
	}
	if tools := res[1]["result"].(map[string]any)["tools"].([]any); len(tools) != 7 {
		t.Errorf("tools = %d", len(tools))
	}
	if text, isErr := resultText(t, res[2]); isErr || !strings.Contains(text, "7.50 CAD per monthly") {
		t.Errorf("quote: %v %s", isErr, text)
	}
	if text, isErr := resultText(t, res[3]); isErr || !strings.Contains(text, "Deployed at 7.50") {
		t.Errorf("deploy: %v %s", isErr, text)
	}
	if deployed["quoteToken"] != "tok" || deployed["parameters"].(map[string]any)["registry_password"] != "s3cret" {
		t.Errorf("deploy body = %v", deployed)
	}
}

func TestMissingSecretEnvIsAToolError(t *testing.T) {
	srv := fakeAPI(t, &map[string]any{})
	s := &Server{Client: api.New(srv.URL, "1$k")}
	res := call(t, s, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"quote","arguments":{"solution":"4","parameters":{},"secretEnv":{"pw":"NOT_SET_ANYWHERE"}}}}`)
	if text, isErr := resultText(t, res[0]); !isErr || !strings.Contains(text, "NOT_SET_ANYWHERE") {
		t.Errorf("got %v %s", isErr, text)
	}
}

func TestDeleteInstanceNeedsMatchingConfirmAndSendsIt(t *testing.T) {
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path+" confirm="+r.URL.Query().Get("confirm"))
		_, _ = w.Write([]byte(`{"instance":{"id":1,"name":"web","status":"Destroying"}}`))
	}))
	t.Cleanup(srv.Close)
	s := &Server{Client: api.New(srv.URL, "1$k")}

	res := call(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"delete_instance","arguments":{"name":"web","confirm":"other"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"delete_instance","arguments":{"name":"web","confirm":"web"}}}`)
	if text, isErr := resultText(t, res[0]); !isErr || !strings.Contains(text, "confirm must equal name") {
		t.Errorf("mismatch: %v %s", isErr, text)
	}
	if text, isErr := resultText(t, res[1]); isErr || !strings.Contains(text, "Deleting web (Destroying)") {
		t.Errorf("delete: %v %s", isErr, text)
	}
	if len(calls) != 1 || calls[0] != "DELETE /v1/instances/web confirm=web" {
		t.Errorf("only the confirmed delete may reach the API: %v", calls)
	}
}

func TestUnknownMethod(t *testing.T) {
	s := &Server{Client: api.New("http://unused", "k")}
	res := call(t, s, `{"jsonrpc":"2.0","id":1,"method":"nope"}`)
	if res[0]["error"] == nil {
		t.Error("expected a JSON-RPC error")
	}
}
