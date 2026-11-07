# Evaluation engine

The evaluation engine compiles and evaluates the rules that decide when a Beacon feature flag is on. A rule is a
boolean expression over the data a service passes in:

```
Rider.city == "BANGALORE" and Rider.age > 20
```

The engine only compiles and evaluates rules, a flag's rules in order where the first rule that matches wins, and puts
subjects in rollout buckets. It knows nothing else about flags (their values, whether one is on or inside its schedule,
or which step of a rollout applies now), storage or HTTP, so the server and the SDK can both use it and evaluate flags
the same way.

## Usage

The package name is `evalengine`, which the import path doesn't end in, so import it under that name:

```go
import evalengine "github.com/CryptoSingh1337/beacon/evaluation-engine"
```

`New` creates an `Engine`, which has two methods: `Evaluate` runs a flag's rules, and its rollout, against data, and
[`Inspect`](#inspecting-rules) checks one expression without data. `Evaluate` takes an `Input` of `Rule`s, the
[segments](#segments) they may refer to, an optional [rollout](#rollouts) and the data, and returns an `Evaluation`:

```go
engine := evalengine.New(1000)

evaluation := engine.Evaluate(evalengine.Input{
	Rules: []evalengine.Rule{
		{Id: "seniors", Expression: `Rider.age > 60`},
		{Id: "bangalore", Expression: `Rider.city == "Bangalore"`},
		{Id: "everyone", Expression: ""},
	},
	Data: map[string]any{
		"Rider": map[string]any{"city": "Bangalore", "age": 40},
	},
})
// evaluation.Matched == true, evaluation.RuleId == "bangalore"
// evaluation.Rules == []evalengine.RuleResult{{Id: "seniors"}, {Id: "bangalore", Matched: true}}
```

- The first rule that matches wins. `Rules` holds one `RuleResult` per rule evaluated, in order, so the rules after the
  match aren't in it.
- A rule with an empty `Expression` matches everyone.
- A rule that fails, such as a malformed one or one naming an identifier the data doesn't have, doesn't match: its
  `RuleResult.Err` holds the error, and evaluation moves on to the next rule.
- When no rule matches, `Matched` is `false` and `RuleId` is empty.
- A rule's `Id` only names it in the result, so it can be empty and needn't be unique.
- The result names the matching rule, not a value. The caller holds the values, checks whether the flag is on and
  inside its schedule, and decides what to serve.

The data is a `map[string]any`, which is the shape `encoding/json` produces when it decodes a JSON object. Nested
objects must be `map[string]any` as well. Arrays can be any Go slice or array, including the `[]any` that
`encoding/json` produces.

### Compiled rules

The engine compiles an expression the first time it sees its text, and keeps the compiled expression for later calls:

- The cache is keyed by the expression's text, so a changed expression is compiled again on its next use, and rules
  with the same text, in any flag, share one compiled expression.
- Rules, segments and `Inspect` share the one cache.
- An empty expression matches everyone and is never compiled. An expression that fails to compile isn't kept, so it is
  compiled again on the next call.
- `New(maxCompiled)` sets how many compiled expressions the engine keeps; `0` or less keeps none. Past it, one that
  hasn't been used recently is dropped and compiled again the next time it's needed. Each kept expression is marked
  when it's used, and keeping a new one sweeps round the kept ones, clearing marks until it finds an unmarked one to
  drop.
- Compiling parses the expression with ANTLR, then keeps only a small tree of the engine's own (`expression.go`).
  Every literal in it is already parsed and each `in one of` list is a set, so the parse tree is dropped. A compiled
  expression takes roughly 350 bytes (`Rider.age > 20`) to 1.2 KB (a nested rule with two short lists), and each value
  of an `in one of` list adds about 70 bytes, so 1,000 expressions take about 0.4 to 1.2 MB, more with long lists.
- One engine is safe to use from many goroutines at once. Finding a kept expression takes no lock, so concurrent
  calls don't wait on each other; only keeping a new one does.

### Inspecting rules

`Inspect` compiles one expression, to check a rule without data, such as when it is saved. It lists what the
expression compares and the segments it refers to:

```go
inspection, err := engine.Inspect(`Rider.age > 20 and Rider.tags in all of ["vip", "new"] or in segment "staff"`)
// inspection.Attributes == []evalengine.Attribute{
//     {Path: "Rider.age", Type: evalengine.AttributeNumber, Values: []any{20.0}},
//     {Path: "Rider.tags", Type: evalengine.AttributeStringList, Values: []any{"vip", "new"}},
// }
// inspection.Segments == []string{"staff"}

_, err = engine.Inspect(`Rider.age >`)
// errors.Is(err, evalengine.ErrSyntax) == true
```

- An expression that doesn't compile, the empty one included, returns an error that wraps `ErrSyntax`.
- `Attributes` holds one `Attribute` per comparison, in the order they appear, so a path compared twice is listed
  twice. `Type` is what the comparison expects the value to be:

  | Comparison                                     | `Type`                |
  |------------------------------------------------|-----------------------|
  | `>`, `<`, `>=`, `<=`, `==` against a number    | `AttributeNumber`     |
  | `==` against a string                          | `AttributeString`     |
  | `==` against `true` or `false`                 | `AttributeBoolean`    |
  | `in one of` a list of numbers                  | `AttributeNumber`     |
  | `in one of` a list of strings                  | `AttributeString`     |
  | `in all of` a list of numbers                  | `AttributeNumberList` |
  | `in all of` a list of strings                  | `AttributeStringList` |

- `Values` holds the literals compared against, as `float64`, `string` or `bool`, the types `encoding/json` decodes
  to.
- `Segments` holds the key of each [segment](#segments) reference, in order, one per reference. A reference isn't a
  comparison, so it adds nothing to `Attributes`.
- `Inspect` goes through the [cache](#compiled-rules), and each result is a copy, so changing it doesn't change the
  compiled expression.

### Segments

A segment is a named expression that rules refer to with `in segment "<key>"`, so one audience can be shared by many
rules and changed in one place. `Input.Segments` holds the segments of the call:

```go
evaluation := engine.Evaluate(evalengine.Input{
	Rules: []evalengine.Rule{
		{Id: "beta", Expression: `in segment "beta-riders" and Rider.age > 20`},
	},
	Segments: []evalengine.Segment{
		{Key: "beta-riders", Expression: `Rider.beta == true`},
	},
	Data: map[string]any{
		"Rider": map[string]any{"beta": true, "age": 40},
	},
})
// evaluation.Matched == true, evaluation.RuleId == "beta"
```

- A reference is true when the segment's expression matches the same data. A segment with an empty `Expression`
  matches everyone, like a rule.
- `Evaluate` compiles the call's segments first, through the [cache](#compiled-rules), and each reference runs its
  segment's compiled expression. A compiled rule holds only the key, so changing a segment's `Expression` changes every
  rule that uses it without recompiling those rules.
- If two segments in a call share a `Key`, the first one wins.
- Before a rule runs, each key it refers to is checked against the call's segments, so these fail the rule whatever
  the data, even where `or` would skip the reference:
  - a key that isn't in the call's segments, with `ErrUnknownSegment`;
  - a segment that doesn't compile, with an error that starts `segment "beta-riders": ` and wraps `ErrSyntax`;
  - a segment that refers to another segment, with `ErrUnknownSegment`: segments can't nest.
- A segment that fails on the data, such as one naming an identifier the data doesn't have, fails like a comparison:
  only rules that reach it fail, with an error that starts `segment "beta-riders": ` and wraps the segment's sentinel.
- Each segment runs at most once per call, however many rules and references use it.
- A segment no rule refers to fails nothing, even if it doesn't compile.

### Rollouts

`Input.Rollout` puts a subject in one of 10,000 buckets by the identifier at `Attribute` in the data, and
`Evaluation.Rollout` says whether the bucket falls inside `Percentage`:

```go
evaluation := engine.Evaluate(evalengine.Input{
	Rollout: &evalengine.Rollout{Seed: "new-checkout", Attribute: "Rider.id", Percentage: 25},
	Data:    map[string]any{"Rider": map[string]any{"id": "r_81ac"}},
})
// *evaluation.Rollout == evalengine.RolloutResult{Bucket: 575, Included: true}
```

- `Evaluation.Rollout` is `nil` when `Input.Rollout` is. The rollout is worked out whether or not a rule matches, and
  the caller decides how the two combine.
- `Bucket` runs from 0 to 9999: the first 8 bytes of the SHA-256 of `Seed + ":" + identifier`, as a big-endian
  `uint64`, modulo 10,000 (`rolloutBuckets` in `rollout.go`). A subject is `Included` when
  `Bucket < round(Percentage × 100)`, so `Percentage` has two decimals of precision.
- The same seed and identifier always give the same bucket, and another seed, such as another flag's key, gives an
  unrelated one. Raising `Percentage` only adds subjects.
- The identifier is a string or a number. A number is written in decimal, so `42` and `42.0` share a bucket.
- A missing identifier gives `ErrUnknownIdentifier`, and any other type `ErrTypeMismatch`, on `RolloutResult.Err`, with
  `Included` false even at 100%.
- Nothing is cached. The caller works out the percentage that applies now, such as a gradual rollout's current step.

### Errors

Errors come back on a rule's `RuleResult.Err` or on `Evaluation.Rollout.Err`, and `Inspect` returns only `ErrSyntax`.
Each wraps one of these sentinel errors, so check for them with `errors.Is`.

| Error                             | When                                                                                                                                                                                                                |
|-----------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `evalengine.ErrSyntax`            | The expression doesn't match the grammar, has a number out of range or a string with an invalid escape, or is past a [size limit](#rule-language). The message says why, e.g. `line 1:11 missing NUMBER at '<EOF>'` |
| `evalengine.ErrUnknownIdentifier` | An identifier is missing from the data                                                                                                                                                                              |
| `evalengine.ErrTypeMismatch`      | A value has the wrong type for the comparison, or a path goes through a value that isn't an object                                                                                                                  |
| `evalengine.ErrUnknownSegment`    | A rule refers to a segment the call didn't pass, or a segment refers to another segment                                                                                                                             |

A rule stops at its first error. A wrong type reads `variable Rider.city: type mismatch: expected a string, got int`,
and an element of a list is named by its index, as in `Rider.tags[1]`.

## Rule language

```
Rider.age > 20 and Rider.age < 60
(Rider.age > 20 or Rider.age < 18) and Rider.active == true
Rider.address.city == "BANGALORE" and not(Rider.gender == "MALE")
Rider.city in one of ["BANGALORE", "DELHI"] and Rider.age in one of [18, 21]
Rider.tags in all of ["vip", "new"]
in segment "beta-riders" and not(Rider.plan == "free")
```

| Element            | Syntax                                                           | Notes                                                                                                                                                                                                 |
|--------------------|------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Identifier         | `Rider.address.city`                                             | Dotted path into the data. Each part starts with a letter and contains letters and digits only. Lookup is case-sensitive                                                                              |
| Number comparison  | `>`, `<`, `>=`, `<=`, `==` against a number (`20`, `-5`, `20.5`) | The value must be a Go `int`, `int32`, `int64`, `float32` or `float64`                                                                                                                                |
| String comparison  | `==` against a double-quoted string                              | Escapes such as `\"` are supported. The value must be a `string`                                                                                                                                      |
| Boolean comparison | `==` against `true` or `false`                                   | Lowercase only. The value must be a `bool`, so a string such as `"true"` does not match                                                                                                               |
| One of             | `in one of [...]` against a list of numbers or strings           | True when the value equals any element, using the same rules as `==`. The list must be non-empty and hold one type only                                                                               |
| All of             | `in all of [...]` against a list of numbers or strings           | The value must be an array or slice. True when it contains every element, in any order; extra values are allowed. Elements are compared like `==`, and the list follows the same rules as `in one of` |
| Logical operators  | `and`, `or`, `not(...)`                                          | Lowercase only. `not` always needs parentheses                                                                                                                                                        |
| Grouping           | `( ... )`                                                        |                                                                                                                                                                                                       |
| Segment            | `in segment "beta-riders"`                                       | True when the [segment](#segments)'s expression matches. The key is a double-quoted string without escapes. Works with `and`, `or` and `not(...)` like a comparison                                   |

`and`, `or`, `not`, `in`, `one`, `all`, `of`, `segment`, `true` and `false` are reserved, so no part of an identifier
can be one: `in.city`, `Rider.segment` and `Rider.true` fail with `ErrSyntax` and a message such as
`Rider.true uses a reserved word`. The grammar's `RESERVED_VARIABLE` token catches them. Longer words that start with
one, such as `Rider.android`, `segments` or `trueish`, are fine, and so is another case, such as `Rider.True`.

Precedence from highest to lowest is `not` and parentheses, then `and`, then `or`. `and` and `or` short-circuit, so
in `Rider.age > 50 or Rider.missing > 1`, the right-hand side is never evaluated when the left-hand side is true.

The language does not support `!=`, ordering comparisons on strings or booleans, lists of booleans, or comparing two
identifiers.

A rule is at most 16 KiB (`maxExpressionLength`) and nests parentheses, `not(...)` included, at most 64 deep
(`maxNestingDepth`), both in `compile.go`. A longer or deeper rule fails with `ErrSyntax` before it is parsed, so no
rule can exhaust the parser's stack. Depth counts the lexer's tokens, so parentheses inside a string don't count.

The full grammar is in [`internal/parser/Rule.g4`](internal/parser/Rule.g4). Test cases for every operator, including
error cases, are in [`expression_test.go`](expression_test.go). Every choice in the grammar is made from the next token
alone (LL(1)), so the parser never runs ANTLR's slower adaptive prediction. Keep it that way when extending it: factor
out a shared prefix the way the comparison alternative of `unary_expr` does, and leave single-alternative rules
unlabeled, since a label makes the parser allocate a second context per rule.

## Logging

The engine logs at debug level through the default `slog` logger: one line per rule evaluated (`id`, `matched` and
`error`) and one per expression that fails to compile. It never configures logging itself; the application that
imports it does.

## Development

### Layout

| Path                 | Description                                                                                                     |
|----------------------|-----------------------------------------------------------------------------------------------------------------|
| `engine.go`          | The whole public API: `New`, `Engine.Evaluate`, `Engine.Inspect`, their input and output types, and the errors  |
| `cache.go`           | The cache of compiled expressions, keyed by text, which drops ones that haven't been used recently              |
| `compile.go`         | Parses an expression with ANTLR and builds the engine's own tree, with every literal parsed                     |
| `expression.go`      | The compiled tree: each node type with how it evaluates and, for a comparison, the `Attribute` it lists         |
| `data.go`            | Looking up a path in the data and converting the value to the type a comparison expects                         |
| `segments.go`        | The segments of one `Evaluate` call, checked before a rule runs and each run at most once                       |
| `rollout.go`         | Rollout bucketing                                                                                               |
| `internal/parser/`   | The ANTLR grammar and the Go parser generated from it                                                           |
| `cmd/benchreport/`   | Runs the benchmarks and writes a report                                                                         |
| `third_party/antlr/` | The vendored ANTLR tool used to generate the parser                                                             |

Only `engine.go` declares exported names. The compiler, evaluator and cache are unexported and the parser is internal,
so they can change or be replaced without affecting callers.

### Prerequisites

- Go 1.27+
- Java 11+. This is only needed to regenerate the parser.

### Running the tests

```sh
go test ./...
```

CI doesn't check the engine, to save GitHub Actions minutes. Run `gofmt -l .`, `go vet -unreachable=false ./...` and
the tests before pushing. The unreachable check is off because the generated parser fails it.

### Benchmarks

All benchmarks live in `bench_test.go`:

- `benchCases()` holds one expression per operator, plus rules at the nesting and length limits. Each is compiled,
  and its compiled expression evaluated serially and in parallel. `BenchmarkEvaluateError` covers the error paths.
- `engineCases()` runs `Engine.Evaluate` serially and in parallel on one shared engine. The cases cover several rules,
  a segment on its own, one shared by several rules and ones no rule refers to, a rollout, an engine that keeps no
  compiled expressions (`New(0)`) and a rule that fails to compile. Segments are only measured here, because a
  segment's result is remembered for the length of one `Evaluate` call.

To run them and write a metrics report:

```sh
go run ./cmd/benchreport
```

Each run writes `report.md` (time, throughput, memory and allocations per benchmark, plus a compile vs evaluate
comparison) and `raw.txt` (the raw `go test` output) to `bench-results/<timestamp>/`, which is ignored by git. It
also copies `report.md` to [`benchmark/report.md`](benchmark/report.md), which is committed and holds the latest
results. Flags: `-count` (default 5), `-benchtime` (default `1s`), `-bench` (name regexp, default `.`), `-pkg`
(default `./...`), `-out` (default `bench-results`) and `-latest` (where the report is copied, default
`benchmark/report.md`; empty to skip). To compare two runs, pass their `raw.txt` files to
[benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat).

### Regenerating the parser

After changing `Rule.g4`, run:

```sh
cd internal/parser
go generate
```

This runs the vendored ANTLR jar in `third_party/antlr/` and rewrites the generated files in `internal/parser/`.
Don't edit the generated files by hand.
