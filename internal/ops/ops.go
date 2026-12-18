// Package ops holds what the CLI and the MCP server share.
package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/SolariumLabs/solarium-cli/internal/api"
)

// ParseParam turns "key=value" into a typed parameter: a value that is valid
// JSON (8080, true, {"A":"1"}) keeps its type, anything else is a string.
// Quote it (key='"8080"') to force a string.
func ParseParam(kv string) (string, any, error) {
	k, v, ok := strings.Cut(kv, "=")
	if !ok || k == "" {
		return "", nil, fmt.Errorf("parameter %q must be key=value", kv)
	}
	var typed any
	if json.Unmarshal([]byte(v), &typed) == nil {
		return k, typed, nil
	}
	return k, v, nil
}

// ResolveSecrets fills parameters from environment variables: secretEnv maps a
// parameter to the NAME of an environment variable, so a secret is never in an
// argument list or a transcript.
func ResolveSecrets(params map[string]any, secretEnv map[string]string) error {
	for param, envName := range secretEnv {
		v, ok := os.LookupEnv(envName)
		if !ok || v == "" {
			return fmt.Errorf("environment variable %s (for parameter %s) is not set", envName, param)
		}
		params[param] = v
	}
	return nil
}

// FindSolution matches an id, or a unique case-insensitive part of the name.
func FindSolution(ctx context.Context, c *api.Client, ref string) (*api.Solution, error) {
	sols, err := c.Solutions(ctx)
	if err != nil {
		return nil, err
	}
	id, idErr := strconv.Atoi(ref)
	var matches []api.Solution
	for _, s := range sols {
		if idErr == nil && s.ID == id {
			return &s, nil
		}
		if strings.Contains(strings.ToLower(s.Name), strings.ToLower(ref)) {
			matches = append(matches, s)
		}
	}
	if len(matches) == 1 {
		return &matches[0], nil
	}
	names := make([]string, len(sols))
	for i, s := range sols {
		names[i] = fmt.Sprintf("%d %s", s.ID, s.Name)
	}
	if len(matches) > 1 {
		return nil, fmt.Errorf("%q matches several solutions, use the id (%s)", ref, strings.Join(names, ", "))
	}
	return nil, fmt.Errorf("no solution %q (available: %s)", ref, strings.Join(names, ", "))
}

// PriceAtMost reports whether the quoted price is within a ceiling (both decimal strings).
func PriceAtMost(price, ceiling string) (bool, error) {
	p, err1 := strconv.ParseFloat(price, 64)
	m, err2 := strconv.ParseFloat(ceiling, 64)
	if err1 != nil || err2 != nil {
		return false, fmt.Errorf("cannot compare price %q with %q", price, ceiling)
	}
	return p <= m+1e-9, nil
}

func FormatQuote(q *api.Quote) string {
	s := fmt.Sprintf("%s: %s %s per %s", q.SolutionName, q.Price, q.Currency, strings.ToLower(q.BillingPeriod))
	if q.TrialLength > 0 {
		s += fmt.Sprintf(" (%d-day trial)", q.TrialLength)
	}
	return s
}

// FormatSolution renders a solution as markdown: what it is, the guide the
// platform ships with it, and its parameters. It is what an agent reads before
// choosing parameters.
func FormatSolution(s api.Solution) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## %s (id %d)\n", s.Name, s.ID)
	if s.Description != "" {
		b.WriteString(s.Description + "\n")
	}
	if s.BasePrice != nil {
		fmt.Fprintf(&b, "\nBase price: %s per %s (before the add-ons your parameters cause: use quote for the real price).\n", *s.BasePrice, strings.ToLower(s.BillingPeriod))
	}
	if s.AgentGuide != "" {
		b.WriteString("\n" + strings.TrimSpace(s.AgentGuide) + "\n")
	}
	b.WriteString("\n### Parameters\n")
	for _, p := range s.Parameters {
		fmt.Fprintf(&b, "- `%s` (%s%s)", p.Name, p.Type, map[bool]string{true: ", required", false: ""}[p.Required])
		if p.Description != "" {
			b.WriteString(": " + p.Description)
		}
		if d, ok := p.Default.(string); (ok && d != "") || (!ok && p.Default != nil) {
			fmt.Fprintf(&b, " Default: %v.", p.Default)
		}
		if len(p.Enum) > 0 {
			fmt.Fprintf(&b, " One of: %v.", p.Enum)
		}
		if p.Minimum != nil {
			fmt.Fprintf(&b, " Minimum: %v.", *p.Minimum)
		}
		if p.Secret {
			b.WriteString(" SECRET: pass it with --secret-env / secretEnv, never inline.")
		}
		b.WriteString("\n")
	}
	return b.String()
}
