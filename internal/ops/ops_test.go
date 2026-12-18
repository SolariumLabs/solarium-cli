package ops

import (
	"os"
	"strings"
	"testing"

	"github.com/SolariumLabs/solarium-cli/internal/api"
)

func TestParseParam(t *testing.T) {
	cases := map[string]any{"port=8080": float64(8080), "debug=true": true, "name=web": "web", `n="123"`: "123", "image=ghcr.io/a/b:1": "ghcr.io/a/b:1"}
	for in, want := range cases {
		_, got, err := ParseParam(in)
		if err != nil || got != want {
			t.Errorf("ParseParam(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	if _, _, err := ParseParam("novalue"); err == nil {
		t.Error("accepted a parameter without =")
	}
}

func TestPriceAtMost(t *testing.T) {
	for _, c := range []struct {
		price, max string
		want       bool
	}{{"12.50", "12.50", true}, {"12.51", "12.50", false}, {"3.00", "10", true}} {
		got, err := PriceAtMost(c.price, c.max)
		if err != nil || got != c.want {
			t.Errorf("PriceAtMost(%s, %s) = %v, %v", c.price, c.max, got, err)
		}
	}
	if _, err := PriceAtMost("x", "1"); err == nil {
		t.Error("accepted a non-numeric price")
	}
}

func TestResolveSecrets(t *testing.T) {
	t.Setenv("MY_PW", "pw")
	p := map[string]any{}
	if err := ResolveSecrets(p, map[string]string{"registry_password": "MY_PW"}); err != nil || p["registry_password"] != "pw" {
		t.Fatalf("%v %v", p, err)
	}
	if err := ResolveSecrets(p, map[string]string{"x": "UNSET_VAR_FOR_TEST"}); err == nil {
		t.Error("accepted an unset variable")
	}
}

func TestGitHubWorkflowIsUpdateOnlyAndKeepsSecretsOut(t *testing.T) {
	wf := GitHubWorkflow(CIOptions{Name: "web", Port: 8080, PrivateRegistry: true})
	for _, want := range []string{"SolariumLabs/zru-deploy-action@v1.1.0", "solution_id: 0", "secrets.SOLARIUM_API_KEY",
		`"registry_password": "${{ secrets.GHCR_PULL_TOKEN }}"`, `"name": "web"`, `"port": 8080`, "branches: [main]"} {
		if !strings.Contains(wf, want) {
			t.Errorf("workflow lacks %q:\n%s", want, wf)
		}
	}
	if strings.Contains(GitHubWorkflow(CIOptions{Name: "w"}), "GHCR_PULL_TOKEN") {
		t.Error("public image workflow asks for a pull token")
	}
}

func TestFormatSolutionShowsGuideAndFlagsSecrets(t *testing.T) {
	price, min := "5.00", 1.0
	out := FormatSolution(api.Solution{ID: 4, Name: "Single Container Application", Description: "Runs one image.",
		AgentGuide: "# Guide\nUse a fixed tag.\n", BasePrice: &price, BillingPeriod: "MONTHLY",
		Parameters: []api.Parameter{
			{Name: "name", Type: "string", Required: true, Description: "Instance name."},
			{Name: "port", Type: "integer", Default: float64(80), Minimum: &min},
			{Name: "registry_password", Type: "string", Secret: true},
		}})
	for _, want := range []string{"## Single Container Application (id 4)", "Base price: 5.00 per monthly", "Use a fixed tag.",
		"`name` (string, required): Instance name.", "Default: 80.", "Minimum: 1.", "`registry_password` (string) SECRET: pass it with --secret-env"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

// The client must only call paths that the contract (api/customer-api.yaml) defines.
func TestClientPathsAreInTheSpec(t *testing.T) {
	spec, err := os.ReadFile("../../api/customer-api.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/v1/whoami", "/v1/solutions", "/v1/quotes", "/v1/deployments"} {
		if !strings.Contains(string(spec), "  "+p+":") {
			t.Errorf("%s is not in the spec", p)
		}
	}
}
