---
name: gentle-ai-bench
description: "Trigger: bench, journey, journeys, driven mode, journey corpus, bench axis. Author and verify repository bench journeys; a declaration test never proves execution."
license: Apache-2.0
metadata:
  author: "Gentleman-Programming"
  version: "1.1"
---

## Activation Contract

Load when touching a `bench/` corpus, adding or changing a journey, changing a product semantic a journey might pin, or diagnosing a bench failure in CI.

## Hard Rules

- Declaration tests validate corpus declarations only. They do NOT execute journeys. The only driven proof is building the harness and the product binary and running the harness against it; a green declaration test claims nothing about execution.
- Reproduce CI, do not guess invocations: read the CI workflow step and copy its exact build and bench-run commands. Use the harness's single-journey filter while iterating.
- Journey IDs are unique across the corpus. The collision guard fails loudly naming both files; pick an unused ID by reading the corpus, never reuse a retired one.
- Every journey declares any metadata required by the corpus schema (mode, review axis, expected outcome). The declaration is mandatory; validation fails the run without it. Do not rely on product defaults a journey must not assume.
- Every executable transition must carry a runnable command; the dead-execute guard fails the run otherwise.
- When a product semantic changes, grep the corpus for journeys pinning the OLD behavior before shipping. The corpus is a second test surface beyond unit tests; a journey asserting the defect keeps the defect green.
- Never fabricate a metric to fill a column. Report `n/a` unless the run actually measured a value.
- An exemption costs a shape from the closed vocabulary plus a verified quote of the product's own next-action text. If the quote no longer tells the operator what to do, it is a defect wearing an exemption.
- Prefer a NEW `journeys_*.go` file when shared ones are owned by open PRs; bump the core journey-count pin in the same change.

## Execution Steps

1. Read the corpus area you touch and the CI invocation before writing.
2. Author or adapt the journey; update its title, step names, and comment to say WHY the expectation holds (cite the issue or ratified decision).
3. Run declaration validation, THEN the driven harness for execution; both results go in the PR body.
4. On semantic changes, list the journeys you checked for stale pins.

## Output Contract

PR evidence includes the driven-mode summary line (completed / unsupported / failed counts) from a locally built binary, not only declaration-test output.
