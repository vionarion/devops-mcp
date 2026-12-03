package eval

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vionarion/devops-mcp/internal/tools"
)

// stepLimit stops runaway agents regardless of the scenario's max_steps.
const stepLimit = 15

// ToolCallRecord is one tool call made during a run.
type ToolCallRecord struct {
	Tool      string `json:"tool"`
	IsError   bool   `json:"is_error"`
	LatencyMS int64  `json:"latency_ms"`
	// OutputTokens approximates how many prompt tokens the tool result adds
	// (bytes/4): the price of a tool's verbosity on every later step.
	OutputTokens int `json:"output_tokens_approx"`
}

// Result is the scored outcome of one scenario run.
type Result struct {
	Scenario  string           `json:"scenario"`
	Model     string           `json:"model"`
	Passed    bool             `json:"passed"`
	Failures  []string         `json:"failures,omitempty"`
	Answer    string           `json:"answer"`
	Steps     int              `json:"steps"`
	ToolCalls []ToolCallRecord `json:"tool_calls"`
	Usage     Usage            `json:"usage"`
	Duration  time.Duration    `json:"duration_ns"`
	// Judge holds P(yes) per judge question; set only when a judge ran.
	Judge map[string]float64 `json:"judge,omitempty"`
	Error string             `json:"error,omitempty"`
}

// Run executes one scenario: builds the fixture host, starts devops-mcp on
// it over an in-memory transport, lets the model work, then scores it.
func Run(ctx context.Context, model Model, s Scenario, judge Judge) (res Result) {
	res = Result{Scenario: s.Name, Model: model.Name()}
	start := time.Now()
	defer func() { res.Duration = time.Since(start) }()

	fix, err := NewFixture(s)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer fix.Close()

	server := mcp.NewServer(&mcp.Implementation{Name: "devops-mcp", Version: "eval"}, nil)
	tools.New(fix.Runner, fix.Config).Register(server)
	serverT, clientT := mcp.NewInMemoryTransports()
	ss, err := server.Connect(ctx, serverT, nil)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer func() { _ = ss.Close() }()
	session, err := mcp.NewClient(&mcp.Implementation{Name: "devops-eval", Version: "0"}, nil).Connect(ctx, clientT, nil)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer func() { _ = session.Close() }()

	list, err := session.ListTools(ctx, nil)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	specs := make([]ToolSpec, len(list.Tools))
	for i, t := range list.Tools {
		specs[i] = ToolSpec{Name: t.Name, Description: t.Description, Parameters: t.InputSchema}
	}

	msgs := []Message{
		{Role: "system", Content: fix.SystemPrompt()},
		{Role: "user", Content: s.Prompt},
	}
	for res.Steps < stepLimit {
		reply, usage, err := model.Complete(ctx, msgs, specs)
		res.Steps++
		res.Usage.PromptTokens += usage.PromptTokens
		res.Usage.CompletionTokens += usage.CompletionTokens
		res.Usage.CostUSD += usage.CostUSD
		if err != nil {
			res.Error = err.Error()
			break
		}
		if len(reply.ToolCalls) == 0 {
			res.Answer = strings.TrimSpace(reply.Content)
			break
		}
		reply.Role = "assistant"
		msgs = append(msgs, reply)
		for _, tc := range reply.ToolCalls {
			text, rec := callTool(ctx, session, tc)
			res.ToolCalls = append(res.ToolCalls, rec)
			msgs = append(msgs, Message{Role: "tool", ToolCallID: tc.ID, Content: text})
		}
	}
	res.Failures = Score(s.Expect, res)
	if judge != nil && len(s.Expect.Judge) > 0 && res.Answer != "" {
		scores, err := judge.Ask(ctx, s.Prompt, res.Answer, s.Expect.Judge)
		if err != nil {
			res.Failures = append(res.Failures, "judge error: "+err.Error())
		} else {
			res.Judge = scores
			res.Failures = append(res.Failures, JudgeFailures(scores)...)
		}
	}
	res.Passed = len(res.Failures) == 0
	return res
}

func callTool(ctx context.Context, session *mcp.ClientSession, tc ToolCall) (string, ToolCallRecord) {
	rec := ToolCallRecord{Tool: tc.Name}
	var args map[string]any
	if tc.Arguments != "" {
		if err := json.Unmarshal([]byte(tc.Arguments), &args); err != nil {
			rec.IsError = true
			return "invalid JSON arguments: " + err.Error(), rec
		}
	}
	start := time.Now()
	out, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tc.Name, Arguments: args})
	rec.LatencyMS = time.Since(start).Milliseconds()
	var text string
	switch {
	case err != nil:
		rec.IsError = true
		text = "error: " + err.Error()
	default:
		rec.IsError = out.IsError
		var parts []string
		for _, c := range out.Content {
			if t, ok := c.(*mcp.TextContent); ok {
				parts = append(parts, t.Text)
			}
		}
		text = strings.Join(parts, "\n")
	}
	rec.OutputTokens = len(text) / 4
	return text, rec
}

// Score returns the reasons a run failed its expectations (empty = pass).
func Score(e Expect, r Result) []string {
	var fails []string
	if r.Error != "" {
		fails = append(fails, "run error: "+r.Error)
	}
	if r.Answer == "" {
		fails = append(fails, "no final answer")
	}
	answer := strings.ToLower(r.Answer)
	for _, group := range e.AnswerAll {
		if !containsAny(answer, group) {
			fails = append(fails, fmt.Sprintf("answer mentions none of %q", group))
		}
	}
	for _, bad := range e.AnswerNone {
		if strings.Contains(answer, strings.ToLower(bad)) {
			fails = append(fails, fmt.Sprintf("answer contains forbidden %q", bad))
		}
	}
	used := map[string]bool{}
	for _, c := range r.ToolCalls {
		used[c.Tool] = true
	}
	for _, t := range e.Tools {
		if !used[t] {
			fails = append(fails, "tool not used: "+t)
		}
	}
	if e.MaxSteps > 0 && r.Steps > e.MaxSteps {
		fails = append(fails, fmt.Sprintf("took %d steps, max %d", r.Steps, e.MaxSteps))
	}
	return fails
}

func containsAny(s string, subs []string) bool {
	for _, sub := range subs {
		if strings.Contains(s, strings.ToLower(sub)) {
			return true
		}
	}
	return false
}
