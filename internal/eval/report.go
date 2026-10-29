package eval

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// WriteMarkdown renders a summary table, per-tool cost of verbosity and
// the failure reasons.
func WriteMarkdown(w io.Writer, results []Result) error {
	var b strings.Builder
	passed, steps := 0, 0
	var total Usage
	for _, r := range results {
		if r.Passed {
			passed++
		}
		steps += r.Steps
		total.PromptTokens += r.Usage.PromptTokens
		total.CompletionTokens += r.Usage.CompletionTokens
		total.CostUSD += r.Usage.CostUSD
	}
	model := ""
	if len(results) > 0 {
		model = results[0].Model
	}
	fmt.Fprintf(&b, "# devops-mcp eval: %s\n\n", model)
	fmt.Fprintf(&b, "**%d/%d passed**, %d model calls, %d prompt + %d completion tokens, $%.4f total\n\n",
		passed, len(results), steps, total.PromptTokens, total.CompletionTokens, total.CostUSD)

	b.WriteString("| scenario | result | steps | tools | tokens in/out | cost, $ | time, s |\n")
	b.WriteString("|---|---|---|---|---|---|---|\n")
	for _, r := range results {
		status := "PASS"
		if !r.Passed {
			status = "FAIL"
		}
		var names []string
		for _, c := range r.ToolCalls {
			names = append(names, c.Tool)
		}
		fmt.Fprintf(&b, "| %s | %s | %d | %s | %d/%d | %.4f | %.1f |\n",
			r.Scenario, status, r.Steps, strings.Join(names, ", "),
			r.Usage.PromptTokens, r.Usage.CompletionTokens, r.Usage.CostUSD, r.Duration.Seconds())
	}

	b.WriteString("\n## Tools\n\n")
	b.WriteString("| tool | calls | errors | avg output, tokens ≈ |\n|---|---|---|---|\n")
	type agg struct{ calls, errors, out int }
	byTool := map[string]*agg{}
	for _, r := range results {
		for _, c := range r.ToolCalls {
			a := byTool[c.Tool]
			if a == nil {
				a = &agg{}
				byTool[c.Tool] = a
			}
			a.calls++
			a.out += c.OutputTokens
			if c.IsError {
				a.errors++
			}
		}
	}
	names := make([]string, 0, len(byTool))
	for n := range byTool {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		a := byTool[n]
		fmt.Fprintf(&b, "| %s | %d | %d | %d |\n", n, a.calls, a.errors, a.out/a.calls)
	}

	var fails []string
	for _, r := range results {
		for _, f := range r.Failures {
			fails = append(fails, fmt.Sprintf("- **%s**: %s", r.Scenario, f))
		}
	}
	if len(fails) > 0 {
		b.WriteString("\n## Failures\n\n" + strings.Join(fails, "\n") + "\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}
