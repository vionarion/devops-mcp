// Command devops-eval runs an LLM agent through the ops scenarios in
// evals/scenarios against devops-mcp on a fixture host, and writes a
// scored report with tokens and cost per scenario.
//
// It talks to any OpenAI-compatible endpoint; the default is OpenRouter,
// whose responses include the exact cost of each call.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/vionarion/devops-mcp/internal/eval"
)

func main() {
	scenarios := flag.String("scenarios", "evals/scenarios", "directory with scenario *.yaml files")
	model := flag.String("model", "anthropic/claude-haiku-5.5", "model id")
	baseURL := flag.String("base-url", "https://openrouter.ai/api/v1", "OpenAI-compatible API base URL")
	keyEnv := flag.String("key-env", "OPENROUTER_API_KEY", "environment variable holding the API key")
	only := flag.String("only", "", "run only scenarios whose name contains this string")
	outDir := flag.String("out", "evals/results", "directory for the markdown and JSON reports")
	judgeModel := flag.String("judge", "", "SubQ Snap model (e.g. subq-snap-1.2) to judge answers against each scenario's judge questions; off if empty")
	judgeURL := flag.String("judge-url", "https://api.subq.ai", "SubQ API base URL")
	judgeKeyEnv := flag.String("judge-key-env", "SUBQ_API_KEY", "environment variable holding the SubQ API key")
	flag.Parse()

	key := os.Getenv(*keyEnv)
	if key == "" {
		log.Fatalf("%s is not set", *keyEnv)
	}
	all, err := eval.LoadScenarios(*scenarios)
	if err != nil {
		log.Fatal(err)
	}

	m := &eval.OpenAICompatible{BaseURL: *baseURL, APIKey: key, Model: *model}
	var judge eval.Judge
	if *judgeModel != "" {
		jk := os.Getenv(*judgeKeyEnv)
		if jk == "" {
			log.Fatalf("%s is not set", *judgeKeyEnv)
		}
		judge = &eval.SubQ{BaseURL: *judgeURL, APIKey: jk, Model: *judgeModel}
	}
	var results []eval.Result
	for _, s := range all {
		if *only != "" && !strings.Contains(s.Name, *only) {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		r := eval.Run(ctx, m, s, judge)
		cancel()
		status := "PASS"
		if !r.Passed {
			status = "FAIL " + strings.Join(r.Failures, "; ")
		}
		log.Printf("%-24s %s (steps %d, $%.4f)", s.Name, status, r.Steps, r.Usage.CostUSD)
		results = append(results, r)
	}

	if err := os.MkdirAll(*outDir, 0o750); err != nil {
		log.Fatal(err)
	}
	base := filepath.Join(*outDir, time.Now().Format("2006-01-02")+"-"+slug(*model))
	if err := writeReports(base, results); err != nil {
		log.Fatal(err)
	}
	fmt.Println(base + ".md")
}

func writeReports(base string, results []eval.Result) error {
	md, err := os.Create(base + ".md") //nolint:gosec // G304: report path built from the operator's -out flag
	if err != nil {
		return err
	}
	defer func() { _ = md.Close() }()
	if err := eval.WriteMarkdown(md, results); err != nil {
		return err
	}
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(base+".json", data, 0o600)
}

var nonSlug = regexp.MustCompile(`[^a-z0-9.]+`)

func slug(s string) string {
	return strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(s), "-"), "-")
}
