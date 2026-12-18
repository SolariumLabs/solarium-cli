package ops

import (
	"os"
	"strings"
	"testing"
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

func TestGitHubWorkflowCapsPriceAndKeepsSecretsOut(t *testing.T) {
	wf := GitHubWorkflow(CIOptions{Solution: "single container", Name: "web", Port: 8080, PrivateRegistry: true, MaxPrice: "12.50"})
	for _, want := range []string{"--max-price 12.50", "secrets.SOLARIUM_API_KEY", "--secret-env registry_password=GHCR_PULL_TOKEN",
		"--param name=web", "--param port=8080", "branches: [main]"} {
		if !strings.Contains(wf, want) {
			t.Errorf("workflow lacks %q:\n%s", want, wf)
		}
	}
	if strings.Contains(GitHubWorkflow(CIOptions{Solution: "s", Name: "w", MaxPrice: "1"}), "GHCR_PULL_TOKEN") {
		t.Error("public image workflow asks for a pull token")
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
