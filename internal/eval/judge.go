package eval

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

// judgePass is the minimum probability of "yes" for a judge question to pass.
const judgePass = 0.5

// Judge asks yes/no questions about an agent's answer. It complements the
// keyword checks in Score, which miss correct answers phrased differently.
type Judge interface {
	// Ask returns, for each question, the probability that the answer is "yes".
	Ask(ctx context.Context, task, answer string, questions []string) (map[string]float64, error)
}

// SubQ is a Judge backed by the SubQ Snap decision API (POST /v1/systemone).
type SubQ struct {
	BaseURL string
	APIKey  string
	Model   string
	Client  *http.Client
}

type snapRequest struct {
	Model     string                  `json:"model"`
	State     string                  `json:"state"`
	Questions map[string]snapQuestion `json:"questions"`
}

type snapQuestion struct {
	Type         string `json:"type"`
	Instructions string `json:"instructions"`
}

type snapResponse struct {
	Answers map[string]struct {
		Noul float64 `json:"noul"`
	} `json:"answers"`
}

// Ask implements Judge. Question ids are q0, q1, ... in the order given.
func (j *SubQ) Ask(ctx context.Context, task, answer string, questions []string) (map[string]float64, error) {
	req := snapRequest{
		Model:     j.Model,
		State:     "Task given to the agent: " + task + "\n\nAgent's final answer:\n" + answer,
		Questions: map[string]snapQuestion{},
	}
	for i, q := range questions {
		req.Questions[fmt.Sprintf("q%d", i)] = snapQuestion{Type: "noul", Instructions: q}
	}
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	hr, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(j.BaseURL, "/")+"/v1/systemone", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	hr.Header.Set("Authorization", "Bearer "+j.APIKey)
	hr.Header.Set("Content-Type", "application/json")
	c := j.Client
	if c == nil {
		c = &http.Client{Timeout: 60 * time.Second}
	}
	resp, err := c.Do(hr)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("judge: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var sr snapResponse
	if err := json.Unmarshal(raw, &sr); err != nil {
		return nil, fmt.Errorf("judge: bad response: %w", err)
	}
	out := map[string]float64{}
	for i, q := range questions {
		a, ok := sr.Answers[fmt.Sprintf("q%d", i)]
		if !ok {
			return nil, fmt.Errorf("judge: no answer for %q", q)
		}
		out[q] = a.Noul
	}
	return out, nil
}

// JudgeFailures turns judge probabilities into failure reasons, sorted.
func JudgeFailures(scores map[string]float64) []string {
	var fails []string
	for q, p := range scores {
		if p < judgePass {
			fails = append(fails, fmt.Sprintf("judge says no (p=%.2f): %s", p, q))
		}
	}
	sort.Strings(fails)
	return fails
}
