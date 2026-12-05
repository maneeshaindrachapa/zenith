# Codec and Test Gaps Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Strengthen tests for existing codecs and fix the dotenv long-value round-trip failure without expanding supported syntax.

**Architecture:** Keep the existing codec registry and format-specific implementations. Test codec round trips and public loading separately, preserving each format's decoded Go types; remove the dotenv scanner's line-size limitation without changing its parsing rules.

**Tech Stack:** Go 1.26.1, Go testing package, existing JSON, YAML and TOML libraries.

**Spec:** Approved design in the conversation dated 2026-12-05.

## Global Constraints

- Preserve the existing dotenv syntax; do not add single-quote or inline-comment interpretation.
- Do not add formats, dependencies, or unrelated mapper changes.
- Preserve `ConfigError` kinds and underlying causes.
- Document any changed behavior in the README.

## Review Focus

- Long dotenv values: encoded values longer than 64 KiB must decode without truncation or a scanner limit error (Task 1).
- Escaped dotenv values: quotes, backslashes, newlines and `#` must survive a round trip (Task 1).
- Nested JSON values: a round trip must preserve nested maps and arrays, including JSON's `float64` numeric representation (Task 2).
- Invalid data: malformed documents must produce `ErrDecode`; malformed quoted dotenv data retains its underlying cause (Tasks 1 and 2).
- Extension aliases: `.yml`, `.env` and `.dotenv` must select the expected decoder through `Load` (Task 3).

---

### Task 1: Fix dotenv long-value round trips

**Files:**
- Modify: `internal/adapters/codec/dotenv/codec.go`
- Test: `internal/adapters/codec/dotenv/codec_test.go`
- Modify: `README.md`

**Interfaces:**
- Consumes: `Endec.Encode(map[string]any) ([]byte, error)`.
- Produces: `Endec.Decode([]byte, *map[string]any) error`, with the existing signature and parsing semantics.

- [ ] **Step 1: Add a regression test.** Encode and decode `map[string]any{"LONG": strings.Repeat("x", 70*1024), "SPECIAL": "quote \" slash \\\n# text"}` and assert that the entire decoded map equals the input with `reflect.DeepEqual`.
- [ ] **Step 2: Run the regression.** Run `go test ./internal/adapters/codec/dotenv -run TestEndecRoundTripLongValues -count=1`. Expect failure from the scanner's token-size limit.
- [ ] **Step 3: Remove that limit.** In `Endec.Decode`, iterate over newline-separated lines from the already in-memory input instead of using `bufio.Scanner`; keep the current trimming, key validation, unquoting, duplicate-key behavior and one-based line numbers. Remove the now-unused scanner import and error check.
- [ ] **Step 4: Add parsing/error checks.** Assert `KEY='value'` decodes to the literal string `'value'`, `KEY=value # comment` to `value # comment`, and `KEY="unterminated` returns `ErrDecode` with a non-nil `ConfigError.Cause()`.
- [ ] **Step 5: Document the contract.** In the README's dotenv section, state that values can be unquoted or double-quoted and that single quotes and inline comments are treated literally.
- [ ] **Step 6: Verify.** Run `go test ./internal/adapters/codec/dotenv -count=1`; expect PASS.

### Task 2: Strengthen structured-codec tests

**Files:**
- Test: `internal/adapters/codec/json/codec_test.go`
- Test: `internal/adapters/codec/yaml/codec_test.go`
- Test: `internal/adapters/codec/toml/codec_test.go`

**Interfaces:**
- Consumes: each package's `Endec.Encode(map[string]any) ([]byte, error)` and `Endec.Decode([]byte, *map[string]any) error`.
- Produces: no API changes.

- [ ] **Step 1: Strengthen JSON round-trip assertions.** In `TestEndecRoundTrip`, use input `{"name": "Zenith", "nested": {"version": 1}, "hosts": ["a", "b"]}` and compare the entire decoded map against the same structure with `version` as `float64(1)` and `hosts` as `[]any`.
- [ ] **Step 2: Strengthen YAML and TOML round trips.** In each existing `TestEndecRoundTrip`, add `nested: map[string]any{"enabled": true}` and compare the complete decoded map against the input; the existing values (`name`, `ratio`, and `flags`) have matching decoded types.
- [ ] **Step 3: Test malformed nested documents.** For JSON `{"nested":[1,}`, YAML `nested: [1,`, and TOML `nested = [1,`, assert `Decode` returns `ErrDecode` and `errors.As` yields `*ConfigError` with a non-nil cause.
- [ ] **Step 4: Verify.** Run `go test ./internal/adapters/codec/json ./internal/adapters/codec/yaml ./internal/adapters/codec/toml -count=1`; expect PASS. If a valid case fails, establish its expected behavior before changing code rather than silently relaxing the assertion.

### Task 3: Verify extension aliases end to end

**Files:**
- Test: `zenith_test.go`

**Interfaces:**
- Consumes: `Load(path string, target any, opts ...Option) error` and the existing default registry.
- Produces: no API changes.

- [ ] **Step 1: Add a table-driven test.** Write temporary files named `config.yml`, `config.env` and `config.dotenv`, with respective contents `name: Zenith\n`, `NAME=Zenith\n` and `NAME=Zenith\n`. Load each into `struct { Name string }` and assert `Name == "Zenith"` and no error.
- [ ] **Step 2: Verify aliases.** Run `go test . -run TestLoadFormatAliases -count=1`; expect PASS.
- [ ] **Step 3: Verify the full repository.** Run `go test ./...`; expect all packages to pass. Review `git diff --check` and the diff for unrelated changes.

If any characterization test reveals a separate defect, report the exact input and expected versus actual behavior and agree on its scope before changing the contract.
