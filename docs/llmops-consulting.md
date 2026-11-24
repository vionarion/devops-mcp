# LLMOps consulting: evals and release gates for production agents

This repo is the working example for the consulting offer below: the same approach
(fixture-based scenarios, scored answers, exact cost) is set up for a client's agent.

## What I set up

1. **Golden dataset.** 20-50 real tasks of the client's agent with expected outcomes, taken from
   logs and incidents, not invented. Stored in git next to the code.
2. **Eval harness in CI.** Every prompt, model or tool change runs the suite. Scoring: keyword/
   structure checks, tool-use checks, step budget, and an LLM judge for free-form answers
   (DeepEval or Braintrust if the client already uses them; plain Go/Python harness otherwise).
3. **Cost and latency per scenario.** Exact tokens and money per run, so a model swap
   (e.g. to a cheaper one) is a measured decision.
4. **Adversarial testing as a release gate.** PyRIT / Garak scans for prompt injection (direct and
   indirect through tool output, logs, web pages), secret leakage and over-permissive tools.
   A release is blocked if the injection or leak rate goes above the agreed threshold.
5. **Production monitoring.** Langfuse or Prometheus metrics: tool-call errors, tokens, cost per
   user, drift of eval scores on sampled live traffic.
6. **Tool permissions review.** Read-only by default, allowlists, secret redaction (see
   [Security model](../README.md#security-model)).

## Typical engagement

| step | result | time |
|---|---|---|
| Audit (free first 30 min, then paid) | list of risks, what to measure | 1-2 days |
| Golden dataset + harness | suite running locally and in CI | 1 week |
| Red-team gate + monitoring | blocking CI step, dashboard | 1 week |
| Support | new scenarios from real failures, model migrations | monthly |

## Not included

Model training, fine-tuning, building the agent itself.
