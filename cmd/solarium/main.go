// Command solarium deploys applications on Solarium from the terminal, CI or an AI agent.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"

	"github.com/SolariumLabs/solarium-cli/internal/api"
	"github.com/SolariumLabs/solarium-cli/internal/config"
	"github.com/SolariumLabs/solarium-cli/internal/mcp"
	"github.com/SolariumLabs/solarium-cli/internal/ops"
)

var version = "dev"

func init() {
	if version != "dev" {
		return
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		version = bi.Main.Version // go install ...@vX.Y.Z
	}
}

const usage = `solarium: deploy applications on Solarium

Usage:
  solarium login --key KEY        save an API key (portal: Settings > API keys)
  solarium logout
  solarium whoami
  solarium solutions [SOLUTION] [--json]   list, or show one with its usage guide and parameters
  solarium quote  --solution S --param k=v ... [--secret-env k=ENVVAR] [--json]
  solarium deploy --solution S --param k=v ... [--secret-env k=ENVVAR] (--yes | --max-price P)
  solarium instances [--json]     your deployed instances, their status and URLs
  solarium delete NAME [--confirm NAME]   delete an instance permanently, with its data
  solarium ci init --name N [--port 8080] [--private-registry]
  solarium mcp                   run the MCP server (stdio) for Claude Code, Codex and other agents
  solarium version

SOLARIUM_API_KEY and SOLARIUM_API_URL override the saved login.
`

type list []string

func (l *list) String() string     { return strings.Join(*l, ",") }
func (l *list) Set(v string) error { *l = append(*l, v); return nil }

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "solarium:", err)
		os.Exit(1)
	}
}

func client() (*api.Client, error) {
	c := config.Load()
	if c.APIKey == "" {
		return nil, errors.New("not logged in: run `solarium login --key KEY` or set SOLARIUM_API_KEY")
	}
	return api.New(c.APIURL, c.APIKey), nil
}

func printJSON(v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		fmt.Print(usage)
		return nil
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "version", "--version":
		fmt.Println(version)
	case "help", "-h", "--help":
		fmt.Print(usage)
	case "login":
		fs := flag.NewFlagSet("login", flag.ExitOnError)
		key := fs.String("key", "", "API key")
		url := fs.String("api-url", "", "API URL (default "+api.DefaultURL+")")
		_ = fs.Parse(rest)
		if *key == "" {
			return errors.New("--key is required (create one in the portal under Settings > API keys)")
		}
		org, err := api.New(*url, *key).Whoami(ctx)
		if err != nil {
			return err
		}
		if err := config.Save(config.Config{APIKey: *key, APIURL: *url}); err != nil {
			return err
		}
		fmt.Printf("Logged in to organization %q (prices in %s)\n", org.Name, org.Currency)
	case "logout":
		return config.Remove()
	case "whoami":
		c, err := client()
		if err != nil {
			return err
		}
		org, err := c.Whoami(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("%s (id %d, prices in %s)\n", org.Name, org.ID, org.Currency)
	case "solutions":
		fs := flag.NewFlagSet("solutions", flag.ExitOnError)
		asJSON := fs.Bool("json", false, "JSON output")
		ref := ""
		if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
			ref, rest = rest[0], rest[1:]
		}
		_ = fs.Parse(rest)
		c, err := client()
		if err != nil {
			return err
		}
		sols, err := c.Solutions(ctx)
		if err != nil {
			return err
		}
		if ref != "" {
			sol, err := ops.FindSolution(ctx, c, ref)
			if err != nil {
				return err
			}
			if *asJSON {
				printJSON(sol)
			} else {
				fmt.Print(ops.FormatSolution(*sol))
			}
			return nil
		}
		if *asJSON {
			printJSON(sols)
			return nil
		}
		for _, s := range sols {
			price := "unpriced"
			if s.BasePrice != nil {
				price = "from " + *s.BasePrice
			}
			fmt.Printf("%d  %s  (%s per %s)\n", s.ID, s.Name, price, strings.ToLower(s.BillingPeriod))
		}
	case "quote", "deploy":
		return quoteOrDeploy(ctx, cmd, rest)
	case "instances":
		fs := flag.NewFlagSet("instances", flag.ExitOnError)
		asJSON := fs.Bool("json", false, "JSON output")
		_ = fs.Parse(rest)
		c, err := client()
		if err != nil {
			return err
		}
		items, err := c.Instances(ctx)
		if err != nil {
			return err
		}
		if *asJSON {
			printJSON(items)
			return nil
		}
		for _, i := range items {
			fmt.Printf("%s  %s  %s", i.Name, i.SolutionName, i.Status)
			for _, k := range []string{"APP_URL", "APPLICATION_URL", "ZRU_APP_URL", "FRONTEND_URL"} {
				if u, _ := i.Output[k].(string); u != "" {
					fmt.Printf("  %s", u)
					break
				}
			}
			fmt.Println()
		}
	case "delete":
		return deleteInstance(ctx, rest)
	case "ci":
		return ciInit(ctx, rest)
	case "mcp":
		c, err := client()
		if err != nil {
			return err
		}
		return (&mcp.Server{Client: c, Version: version}).Run(ctx)
	default:
		return fmt.Errorf("unknown command %q\n\n%s", cmd, usage)
	}
	return nil
}

func quoteOrDeploy(ctx context.Context, cmd string, args []string) error {
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	solution := fs.String("solution", "", "solution id or name")
	paramsFile := fs.String("params-file", "", "JSON file with parameters")
	asJSON := fs.Bool("json", false, "JSON output")
	yes := fs.Bool("yes", false, "deploy without asking (the price is still printed)")
	maxPrice := fs.String("max-price", "", "deploy without asking if the quoted price is at most this")
	var params, secrets list
	fs.Var(&params, "param", "parameter key=value (repeatable; JSON values keep their type)")
	fs.Var(&secrets, "secret-env", "secret parameter key=ENVVAR (repeatable; read from the environment)")
	_ = fs.Parse(args)
	if *solution == "" {
		return errors.New("--solution is required")
	}
	c, err := client()
	if err != nil {
		return err
	}
	sol, err := ops.FindSolution(ctx, c, *solution)
	if err != nil {
		return err
	}
	p := map[string]any{}
	if *paramsFile != "" {
		b, err := os.ReadFile(*paramsFile)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(b, &p); err != nil {
			return fmt.Errorf("%s: %w", *paramsFile, err)
		}
	}
	for _, kv := range params {
		k, v, err := ops.ParseParam(kv)
		if err != nil {
			return err
		}
		p[k] = v
	}
	secretEnv := map[string]string{}
	for _, kv := range secrets {
		k, env, ok := strings.Cut(kv, "=")
		if !ok {
			return fmt.Errorf("--secret-env %q must be key=ENVVAR", kv)
		}
		secretEnv[k] = env
	}
	if err := ops.ResolveSecrets(p, secretEnv); err != nil {
		return err
	}

	req := api.DeployRequest{SolutionID: sol.ID, Parameters: p}
	q, err := c.Quote(ctx, req)
	if err != nil {
		return err
	}
	if cmd == "quote" {
		if *asJSON {
			printJSON(q)
		} else {
			fmt.Println(ops.FormatQuote(q))
		}
		return nil
	}
	fmt.Fprintln(os.Stderr, "Price:", ops.FormatQuote(q))
	switch {
	case *maxPrice != "":
		ok, err := ops.PriceAtMost(q.Price, *maxPrice)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("the price %s is above --max-price %s: not deploying", q.Price, *maxPrice)
		}
	case *yes:
	case isTerminal():
		fmt.Fprint(os.Stderr, "Deploy and start billing at this price? [y/N] ")
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		if a := strings.ToLower(strings.TrimSpace(line)); a != "y" && a != "yes" {
			return errors.New("cancelled")
		}
	default:
		return errors.New("not a terminal: pass --yes or --max-price to deploy")
	}
	req.QuoteToken = q.QuoteToken
	d, err := c.Deploy(ctx, req)
	if err != nil {
		return err
	}
	if *asJSON {
		printJSON(d)
	} else {
		fmt.Printf("Deployed at %s\n", d.Price)
		printJSON(d.Instance)
	}
	return nil
}

// deleteInstance deletes permanently. In a terminal you type the name to
// confirm; without one, --confirm NAME must repeat it (the server checks too).
func deleteInstance(ctx context.Context, args []string) error {
	name := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		name, args = args[0], args[1:]
	}
	fs := flag.NewFlagSet("delete", flag.ExitOnError)
	confirm := fs.String("confirm", "", "repeat the instance name to confirm")
	_ = fs.Parse(args)
	if name == "" {
		return errors.New("usage: solarium delete NAME [--confirm NAME]")
	}
	c, err := client()
	if err != nil {
		return err
	}
	if *confirm == "" {
		if !isTerminal() {
			return errors.New("not a terminal: pass --confirm " + name)
		}
		fmt.Fprintf(os.Stderr, "This permanently deletes %q and its data. Type the name to confirm: ", name)
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		*confirm = strings.TrimSpace(line)
	}
	i, err := c.DeleteInstance(ctx, name, *confirm)
	if err != nil {
		return err
	}
	fmt.Printf("Deleting %s (%s)\n", i.Name, i.Status)
	return nil
}

func ciInit(ctx context.Context, args []string) error {
	if len(args) == 0 || args[0] != "init" {
		return errors.New("usage: solarium ci init --name N")
	}
	fs := flag.NewFlagSet("ci init", flag.ExitOnError)
	name := fs.String("name", "", "instance name")
	port := fs.Int("port", 0, "container port")
	private := fs.Bool("private-registry", false, "the ghcr.io image is private")
	branch := fs.String("branch", "main", "branch that deploys")
	out := fs.String("out", ".github/workflows/solarium-deploy.yml", "output file")
	_ = fs.Parse(args[1:])
	if *name == "" {
		return errors.New("--name is required (the instance you already deployed)")
	}
	wf := ops.GitHubWorkflow(ops.CIOptions{Name: *name, Port: *port, PrivateRegistry: *private, Branch: *branch})
	if err := os.MkdirAll(dirOf(*out), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(*out, []byte(wf), 0o644); err != nil {
		return err
	}
	fmt.Println("Wrote", *out)
	fmt.Println("Next: add the repository secret SOLARIUM_API_KEY" + map[bool]string{true: " and GHCR_PULL_TOKEN (read:packages)", false: ""}[*private])
	return nil
}

func dirOf(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[:i]
	}
	return "."
}

func isTerminal() bool {
	fi, err := os.Stdin.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
