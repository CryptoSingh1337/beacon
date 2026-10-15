# Evaluation engine benchmark report

|                    |                                      |
|--------------------|--------------------------------------|
| Date               | 2026-10-15T23:35:00+05:30            |
| Commit             | b954ebc                              |
| Go                 | go1.27.2                             |
| OS/Arch            | windows/amd64                        |
| CPU                | 13th Gen Intel(R) Core(TM) i5-13400F |
| GOMAXPROCS         | 16                                   |
| Runs per benchmark | 5 × 1s                               |

Times are the mean across runs. ± is the coefficient of variation; above 5% the numbers are noisy, so close other programs and run again with a higher `-count`. Throughput is 1s ÷ mean time, so parallel benchmarks show the throughput of all 16 threads together.

## `github.com/CryptoSingh1337/beacon/evaluation-engine`

| Benchmark                 |  Time/op |    ± |   Median |      Min |      Max |  Ops/s |    B/op | Allocs/op |
|---------------------------|---------:|-----:|---------:|---------:|---------:|-------:|--------:|----------:|
| EvaluationEngine_Evaluate | 14.54 µs | 4.7% | 14.42 µs | 13.64 µs | 15.28 µs | 68.8 k | 9.0 KiB |       138 |

## `github.com/CryptoSingh1337/beacon/evaluation-engine/rules`

| Benchmark                          |   Time/op |     ± |    Median |       Min |       Max |   Ops/s |     B/op | Allocs/op |
|------------------------------------|----------:|------:|----------:|----------:|----------:|--------:|---------:|----------:|
| Compile/number                     |   3.49 µs | 11.2% |   3.33 µs |   3.25 µs |   4.18 µs | 286.9 k |  3.8 KiB |        58 |
| Compile/string                     |   4.16 µs |  7.2% |   4.20 µs |   3.81 µs |   4.61 µs | 240.6 k |  3.8 KiB |        58 |
| Compile/and                        |   7.68 µs | 16.8% |   7.26 µs |   6.51 µs |   9.24 µs | 130.2 k |  5.5 KiB |        81 |
| Compile/short_circuit_or           |   8.25 µs |  5.9% |   8.43 µs |   7.47 µs |   8.70 µs | 121.2 k |  5.7 KiB |        84 |
| Compile/nested                     |  17.13 µs |  3.9% |  17.22 µs |  16.24 µs |  18.07 µs |  58.4 k | 12.1 KiB |       161 |
| Compile/deep_path                  |   5.24 µs |  6.5% |   5.28 µs |   4.86 µs |   5.59 µs | 190.9 k |  3.8 KiB |        58 |
| Compile/in_one_of_numbers          |   8.19 µs |  4.2% |   8.24 µs |   7.61 µs |   8.46 µs | 122.1 k |  6.3 KiB |        89 |
| Compile/in_one_of_strings          |   7.63 µs |  3.9% |   7.54 µs |   7.29 µs |   8.06 µs | 131.0 k |  5.9 KiB |        84 |
| Compile/in_one_of_100              |  71.23 µs |  3.9% |  69.70 µs |  68.69 µs |  74.50 µs |  14.0 k | 55.7 KiB |       486 |
| Compile/chain_50                   | 115.15 µs |  4.2% | 113.84 µs | 110.92 µs | 123.00 µs |   8.7 k | 89.9 KiB |      1051 |
| CompileSyntaxError                 |   6.09 µs |  6.5% |   6.08 µs |   5.62 µs |   6.66 µs | 164.2 k |  5.0 KiB |        86 |
| Evaluate/number                    |  369.0 ns |  0.7% |  367.5 ns |  366.5 ns |  372.1 ns |  2.71 M |    160 B |        11 |
| Evaluate/string                    |  396.7 ns |  1.3% |  395.0 ns |  392.6 ns |  405.4 ns |  2.52 M |    168 B |        10 |
| Evaluate/and                       |  683.9 ns |  1.4% |  680.4 ns |  674.8 ns |  694.2 ns |  1.46 M |    240 B |        16 |
| Evaluate/short_circuit_or          |  398.7 ns |  1.1% |  396.8 ns |  394.8 ns |  404.1 ns |  2.51 M |    160 B |        11 |
| Evaluate/nested                    |   1.15 µs |  0.3% |   1.15 µs |   1.14 µs |   1.15 µs | 872.3 k |    360 B |        22 |
| Evaluate/deep_path                 |  522.5 ns |  1.9% |  518.9 ns |  514.0 ns |  539.3 ns |  1.91 M |    184 B |        10 |
| Evaluate/in_one_of_numbers         |  489.7 ns |  2.4% |  485.7 ns |  479.6 ns |  509.4 ns |  2.04 M |    168 B |        13 |
| Evaluate/in_one_of_strings         |  541.7 ns |  1.1% |  540.0 ns |  534.8 ns |  550.3 ns |  1.85 M |    200 B |        12 |
| Evaluate/in_one_of_100             |   6.28 µs |  0.3% |   6.29 µs |   6.25 µs |   6.30 µs | 159.2 k |  1.7 KiB |       109 |
| Evaluate/chain_50                  |  12.26 µs |  1.5% |  12.21 µs |  12.02 µs |  12.47 µs |  81.6 k |  4.5 KiB |       306 |
| EvaluateParallel/number            |  112.8 ns |  0.8% |  113.2 ns |  111.5 ns |  113.7 ns |  8.87 M |    160 B |        11 |
| EvaluateParallel/string            |  116.3 ns |  0.9% |  115.7 ns |  115.4 ns |  117.8 ns |  8.60 M |    168 B |        10 |
| EvaluateParallel/and               |  182.1 ns |  0.7% |  181.6 ns |  180.9 ns |  183.9 ns |  5.49 M |    240 B |        16 |
| EvaluateParallel/short_circuit_or  |  109.7 ns |  0.8% |  109.4 ns |  109.0 ns |  111.1 ns |  9.11 M |    160 B |        11 |
| EvaluateParallel/nested            |  297.2 ns |  1.0% |  298.0 ns |  294.0 ns |  300.5 ns |  3.36 M |    360 B |        22 |
| EvaluateParallel/deep_path         |  137.0 ns |  1.7% |  137.3 ns |  134.1 ns |  140.1 ns |  7.30 M |    184 B |        10 |
| EvaluateParallel/in_one_of_numbers |  130.6 ns |  0.5% |  130.9 ns |  129.5 ns |  131.2 ns |  7.65 M |    168 B |        13 |
| EvaluateParallel/in_one_of_strings |  144.3 ns |  0.7% |  144.1 ns |  143.3 ns |  145.7 ns |  6.93 M |    200 B |        12 |
| EvaluateParallel/in_one_of_100     |   1.40 µs |  0.5% |   1.39 µs |   1.39 µs |   1.41 µs | 716.2 k |  1.7 KiB |       109 |
| EvaluateParallel/chain_50          |   3.53 µs |  0.7% |   3.52 µs |   3.50 µs |   3.57 µs | 283.6 k |  4.5 KiB |       306 |
| EvaluateError/unknown_identifier   |  437.4 ns |  0.8% |  436.7 ns |  434.4 ns |  442.5 ns |  2.29 M |    200 B |         9 |
| EvaluateError/type_mismatch        |  636.6 ns |  0.8% |  637.1 ns |  628.8 ns |  643.9 ns |  1.57 M |    344 B |        13 |

## Compile vs evaluate

A rule is compiled once and evaluated many times. *Compile ÷ evaluate* is how many evaluations one compile costs; below 1 means evaluating is slower than compiling, which points to a problem in the evaluator.

| Case              |   Compile | Evaluate | Evaluate (parallel) | Compile ÷ evaluate |
|-------------------|----------:|---------:|--------------------:|-------------------:|
| number            |   3.49 µs | 369.0 ns |            112.8 ns |               9.4× |
| string            |   4.16 µs | 396.7 ns |            116.3 ns |              10.5× |
| and               |   7.68 µs | 683.9 ns |            182.1 ns |              11.2× |
| short_circuit_or  |   8.25 µs | 398.7 ns |            109.7 ns |              20.7× |
| nested            |  17.13 µs |  1.15 µs |            297.2 ns |              14.9× |
| deep_path         |   5.24 µs | 522.5 ns |            137.0 ns |              10.0× |
| in_one_of_numbers |   8.19 µs | 489.7 ns |            130.6 ns |              16.7× |
| in_one_of_strings |   7.63 µs | 541.7 ns |            144.3 ns |              14.1× |
| in_one_of_100     |  71.23 µs |  6.28 µs |             1.40 µs |              11.3× |
| chain_50          | 115.15 µs | 12.26 µs |             3.53 µs |               9.4× |

## Slowest benchmarks

| Benchmark                 |   Time/op |     B/op | Allocs/op |
|---------------------------|----------:|---------:|----------:|
| Compile/chain_50          | 115.15 µs | 89.9 KiB |      1051 |
| Compile/in_one_of_100     |  71.23 µs | 55.7 KiB |       486 |
| Compile/nested            |  17.13 µs | 12.1 KiB |       161 |
| EvaluationEngine_Evaluate |  14.54 µs |  9.0 KiB |       138 |
| Evaluate/chain_50         |  12.26 µs |  4.5 KiB |       306 |

## Comparing runs

Every run keeps its unmodified output in `raw.txt`. To compare two runs, for example before and after a change:

```sh
go run golang.org/x/perf/cmd/benchstat@latest old/raw.txt new/raw.txt
```
