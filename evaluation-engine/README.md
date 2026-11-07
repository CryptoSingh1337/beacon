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

The package name is `evaluation_engine`, so import it with a shorter alias:

```go
import evalengine "github.com/CryptoSingh1337/beacon/evaluation-engine"
```

`Evaluate` takes a list of `Rule`s, the [segments](#segments) they may refer to (or `nil`) and the data, and returns
an `Evaluation`:

```go
engine := evalengine.NewEngine(1000)

evaluation := engine.Evaluate([]evalengine.Rule{
	{Id: "seniors", Expression: `Rider.age > 60`, Version: 3},
	{Id: "bangalore", Expression: `Rider.city == "Bangalore"`, Version: 3},
	{Id: "everyone", Expression: "", Version: 3},
}, nil, map[string]any{
	"Rider": map[string]any{"city": "Bangalore", "age": 40},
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
- The result names the matching rule, not a value. The caller holds the values, checks whether the flag is on and
  inside its schedule, and decides what to serve.

### Compiled rules

The engine compiles each rule the first time it sees its `Id` and `Version`, and keeps the compiled rule for later
calls:

- A rule is compiled again when its `Version` changes, so the caller must change `Version` whenever the `Expression`
  does, such as by passing the flag's version.
- A rule without an `Id` is compiled on every call and never kept, for one-off expressions such as `POST /evaluate`'s.
- A rule that fails to compile isn't kept, so it is compiled again on the next call.
- The engine keeps one compiled rule per `Id`, the latest version it saw, so an `Id` must be unique across every rule
  one engine sees, not only within one call.
- Segments are compiled and kept the same way, by their own `Id` and `Version`, in a cache of their own. A segment's
  `Id` must be unique across segments, and can be the same as a rule's.
- `NewEngine(maxCompiledRules)` sets how many compiled rules the engine keeps, and as many compiled segments. Past it,
  the one used least recently is dropped and compiled again the next time it's needed; `0` keeps none.
- Compiling parses the rule with ANTLR, then keeps only a small tree of the engine's own (`internal/rules/tree.go`).
  Every literal in it is already parsed and each `in one of` list is a set, so the parse tree is dropped. A compiled
  rule takes roughly 350 bytes (`Rider.age > 20`) to 1.2 KB (a nested rule with two short lists), and each value of
  an `in one of` list adds about 70 bytes, so 1,000 rules take about 0.4 to 1.2 MB, more with long lists.
- One engine is safe to use from many goroutines at once.

`Validate` only compiles one expression, to check a rule's syntax without data, such as when a rule is saved:

```go
err := engine.Validate(`Rider.age >`)
// errors.Is(err, evalengine.ErrSyntax) == true
```

`Attributes` compiles one expression, like `Validate`, and lists what it compares, so a caller can check a rule against
the attributes it expects without data:

```go
attributes, err := engine.Attributes(`Rider.age > 20 and Rider.tags in all of ["vip", "new"]`)
// attributes == []evalengine.Attribute{
//     {Path: "Rider.age", Type: evalengine.AttributeNumber, Values: []any{20.0}},
//     {Path: "Rider.tags", Type: evalengine.AttributeStringList, Values: []any{"vip", "new"}},
// }
```

- There is one `Attribute` per comparison, in the order they appear, so a path compared twice is listed twice.
- `Type` is what the comparison expects the value to be:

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
  to. A literal that can't be parsed, such as `"\q"` or a number out of range, is left out.
- A [segment](#segments) reference isn't a comparison, so it adds nothing.
- Nothing is cached: each call compiles the expression again.

The data is a `map[string]any`, which is the shape `encoding/json` produces when it decodes a JSON object. Nested
objects must be `map[string]any` as well. Arrays can be any Go slice or array, including the `[]any` that
`encoding/json` produces.

### Segments

A segment is a named expression that rules refer to with `in segment "<key>"`, so one audience can be shared by many
rules and changed in one place. `Evaluate` takes the segments of the call beside the rules:

```go
evaluation := engine.Evaluate([]evalengine.Rule{
	{Id: "beta", Expression: `in segment "beta-riders" and Rider.age > 20`, Version: 3},
}, []evalengine.Segment{
	{Id: "segment/4", Key: "beta-riders", Expression: `Rider.beta == true`, Version: 2},
}, map[string]any{
	"Rider": map[string]any{"beta": true, "age": 40},
})
// evaluation.Matched == true, evaluation.RuleId == "beta"
```

- A reference is true when the segment's expression matches the same data. A segment with an empty `Expression`
  matches everyone, like a rule.
- `Evaluate` compiles the call's segments first, and each reference runs its segment's compiled expression. A compiled
  rule holds only the key, so changing a segment's `Expression` and `Version` changes every rule that uses it without
  recompiling those rules.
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

`Segments` compiles one expression, like `Validate`, and lists the keys it refers to, in order, one per reference:

```go
keys, err := engine.Segments(`in segment "beta-riders" or not(in segment "staff")`)
// keys == []string{"beta-riders", "staff"}
```

Nothing is cached: each call compiles the expression again.

### Rollouts

`Rollout` puts a subject in one of 10,000 buckets by the identifier at `Attribute` in the data, and says whether the
bucket falls inside `Percentage`:

```go
result := engine.Rollout(evalengine.Rollout{Seed: "new-checkout", Attribute: "Rider.id", Percentage: 25},
	map[string]any{"Rider": map[string]any{"id": "r_81ac"}})
// result == evalengine.RolloutResult{Bucket: 575, Included: true}
```

- `Bucket` runs from 0 to 9999: the first 8 bytes of the SHA-256 of `Seed + ":" + identifier`, as a big-endian
  `uint64`, modulo 10,000 (`rolloutBuckets` in `internal/rules/rollout.go`). A subject is `Included` when
  `Bucket < round(Percentage × 100)`, so `Percentage` has two decimals of precision.
- The same seed and identifier always give the same bucket, and another seed, such as another flag's key, gives an
  unrelated one. Raising `Percentage` only adds subjects.
- The identifier is a string or a number. A number is written in decimal, so `42` and `42.0` share a bucket.
- A missing identifier gives `ErrUnknownIdentifier`, and any other type `ErrTypeMismatch`, on `RolloutResult.Err`, with
  `Included` false even at 100%.
- Nothing is cached. The caller works out the percentage that applies now, such as a gradual rollout's current step.

### Errors

Errors come back on a rule's `RuleResult.Err` or a rollout's `RolloutResult.Err`, and `Validate`, `Attributes` and
`Segments` return only `ErrSyntax`. Each wraps one of these sentinel errors, so check for them with `errors.Is`.

| Error                             | When                                                                                                                                                                                                                |
|-----------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `evalengine.ErrSyntax`            | The expression doesn't match the grammar, has a number out of range or a string with an invalid escape, or is past a [size limit](#rule-language). The message says why, e.g. `line 1:11 missing NUMBER at '<EOF>'` |
| `evalengine.ErrUnknownIdentifier` | An identifier is missing from the data                                                                                                                                                                              |
| `evalengine.ErrTypeMismatch`      | A value has the wrong type for the comparison, or a path goes through a value that isn't an object                                                                                                                  |
| `evalengine.ErrUnknownSegment`    | A rule refers to a segment the call didn't pass, or a segment refers to another segment                                                                                                                             |

A rule stops at its first error.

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
(`maxNestingDepth`), both in `internal/rules/compiler.go`. A longer or deeper rule fails with `ErrSyntax` before it is
parsed, so no rule can exhaust the parser's stack. Depth counts the lexer's tokens, so parentheses inside a string don't
count.

The full grammar is in [`internal/parser/Rule.g4`](internal/parser/Rule.g4). Test cases for every operator, including
error cases, are in [`internal/rules/rule_test.go`](internal/rules/rule_test.go).

## Logging

The engine logs compilation and evaluation details, including each comparison, at debug level through the default
`slog` logger. It never configures logging itself; the application that imports it does.

## Development

### Layout

| Path                     | Description                                                                                                                        |
|--------------------------|------------------------------------------------------------------------------------------------------------------------------------|
| `engine.go`, `errors.go` | The public package: `NewEngine`, `Evaluate`, `Validate`, `Attributes`, `Segments`, `Rollout` and errors                            |
| `cache.go`               | The least-recently-used cache of compiled rules, used once for rules and once for segments                                         |
| `input.go`, `output.go`  | `Rule`, `Segment` and `Rollout` in, `Evaluation`, `RuleResult`, `Attribute` and `RolloutResult` out, aliased from `internal/rules` |
| `internal/rules/`        | The rule compiler, evaluator, attribute and segment listers and rollout bucketing, and the compiled rules the engine keeps         |
| `internal/parser/`       | The ANTLR grammar and the Go parser generated from it                                                                              |
| `cmd/benchreport/`       | Runs the benchmarks and writes a report                                                                                            |
| `third_party/antlr/`     | The vendored ANTLR tool used to generate the parser                                                                                |

Only the root package is public. The compiler, evaluator and parser are internal, so they can change or be replaced
without affecting callers.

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

Benchmarks for `Compile`, `Evaluate` (serial, parallel and error paths) and `EvaluationEngine.Evaluate` live in
`internal/rules/bench_test.go` and `engine_test.go`. To run them and write a metrics report:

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
