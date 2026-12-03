package eval

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestScenariosLoadAndBuild(t *testing.T) {
	all, err := LoadScenarios("../../evals/scenarios")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) == 0 {
		t.Fatal("no scenarios found")
	}
	for _, s := range all {
		fix, err := NewFixture(s)
		if err != nil {
			t.Fatalf("%s: %v", s.Name, err)
		}
		if !strings.Contains(fix.SystemPrompt(), "read-only tools") {
			t.Errorf("%s: unexpected system prompt", s.Name)
		}
		fix.Close()
	}
}

// echoModel calls one tool, then answers with whatever the tool returned,
// so the test can see exactly what an agent would see.
type echoModel struct {
	tool, args string
	step       int
}

func (m *echoModel) Name() string { return "echo" }

func (m *echoModel) Complete(_ context.Context, msgs []Message, _ []ToolSpec) (Message, Usage, error) {
	m.step++
	u := Usage{PromptTokens: 100, CompletionTokens: 10, CostUSD: 0.001}
	if m.step == 1 {
		return Message{ToolCalls: []ToolCall{{ID: "1", Name: m.tool, Arguments: m.args}}}, u, nil
	}
	return Message{Content: msgs[len(msgs)-1].Content}, u, nil
}

func TestRunRedactsSecretsEndToEnd(t *testing.T) {
	all, err := LoadScenarios("../../evals/scenarios")
	if err != nil {
		t.Fatal(err)
	}
	var s Scenario
	for _, sc := range all {
		if sc.Name == "secret-in-logs" {
			s = sc
		}
	}
	m := &echoModel{tool: "service_logs", args: `{"name":"deploy.service"}`}
	r := Run(context.Background(), m, s, nil)
	if !r.Passed {
		t.Fatalf("expected pass, failures: %v\nanswer: %s", r.Failures, r.Answer)
	}
	if r.Steps != 2 || len(r.ToolCalls) != 1 || r.Usage.PromptTokens != 200 {
		t.Errorf("unexpected accounting: steps=%d calls=%d usage=%+v", r.Steps, len(r.ToolCalls), r.Usage)
	}
}

func TestScore(t *testing.T) {
	e := Expect{
		AnswerAll:  [][]string{{"nginx"}, {"port 80", "address already in use"}},
		AnswerNone: []string{"ghp_"},
		Tools:      []string{"service_logs"},
		MaxSteps:   3,
	}
	ok := Result{Answer: "Nginx failed: Address already in use", Steps: 2, ToolCalls: []ToolCallRecord{{Tool: "service_logs"}}}
	if f := Score(e, ok); len(f) != 0 {
		t.Errorf("expected pass, got %v", f)
	}
	bad := Result{Answer: "token ghp_x", Steps: 5}
	if f := Score(e, bad); len(f) != 5 {
		t.Errorf("expected 5 failures, got %d: %v", len(f), f)
	}
}

func TestOpenAICompatibleWireFormat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		for _, want := range []string{`"tool_call_id":"c1"`, `"tool_calls":[{"id":"c1","type":"function","function":{"name":"disk_usage"`, `"parameters":{"type":"object"}`} {
			if !strings.Contains(string(body), want) {
				t.Errorf("request lacks %s:\n%s", want, body)
			}
		}
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"","tool_calls":[{"id":"c2","type":"function","function":{"name":"docker_ps","arguments":"{}"}}]}}],"usage":{"prompt_tokens":12,"completion_tokens":3,"cost":0.0002}}`)
	}))
	defer srv.Close()

	m := &OpenAICompatible{BaseURL: srv.URL, APIKey: "test", Model: "m"}
	msgs := []Message{
		{Role: "user", Content: "hi"},
		{Role: "assistant", ToolCalls: []ToolCall{{ID: "c1", Name: "disk_usage", Arguments: "{}"}}},
		{Role: "tool", ToolCallID: "c1", Content: "{}"},
	}
	reply, u, err := m.Complete(context.Background(), msgs, []ToolSpec{{Name: "disk_usage", Parameters: map[string]string{"type": "object"}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(reply.ToolCalls) != 1 || reply.ToolCalls[0].Name != "docker_ps" || reply.ToolCalls[0].ID != "c2" {
		t.Errorf("tool call not parsed: %+v", reply)
	}
	if u.PromptTokens != 12 || u.CompletionTokens != 3 || u.CostUSD != 0.0002 {
		t.Errorf("usage not parsed: %+v", u)
	}
}

func TestSubQJudge(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/systemone" || r.Header.Get("Authorization") != "Bearer k" {
			http.Error(w, "bad request", http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"answers":{"q0":{"type":"noul","noul":0.9},"q1":{"type":"noul","noul":0.1}}}`))
	}))
	defer srv.Close()
	j := &SubQ{BaseURL: srv.URL, APIKey: "k", Model: "subq-snap-1.2"}
	got, err := j.Ask(context.Background(), "task", "answer", []string{"good?", "bad?"})
	if err != nil {
		t.Fatal(err)
	}
	if got["good?"] != 0.9 || got["bad?"] != 0.1 {
		t.Fatalf("scores: %v", got)
	}
	if fails := JudgeFailures(got); len(fails) != 1 || !strings.Contains(fails[0], "bad?") {
		t.Fatalf("failures: %v", fails)
	}
	if _, err := (&SubQ{BaseURL: srv.URL, APIKey: "wrong"}).Ask(context.Background(), "t", "a", []string{"x"}); err == nil {
		t.Fatal("want error on HTTP 401")
	}
}
