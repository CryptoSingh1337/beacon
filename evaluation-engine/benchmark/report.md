# Evaluation engine benchmark report

|                    |                                      |
|--------------------|--------------------------------------|
| Date               | 2026-10-17T18:19:54+05:30            |
| Commit             | 5719b6c                              |
| Go                 | go1.27.2                             |
| OS/Arch            | windows/amd64                        |
| CPU                | 13th Gen Intel(R) Core(TM) i5-13400F |
| GOMAXPROCS         | 16                                   |
| Runs per benchmark | 5 × 1s                               |

Times are the mean across runs. ± is the coefficient of variation; above 5% the numbers are noisy, so close other programs and run again with a higher `-count`. Throughput is 1s ÷ mean time, so parallel benchmarks show the throughput of all 16 threads together.

## `github.com/CryptoSingh1337/beacon/evaluation-engine`

| Benchmark                 |  Time/op |     ± |   Median |      Min |      Max |  Ops/s |    B/op | Allocs/op |
|---------------------------|---------:|------:|---------:|---------:|---------:|-------:|--------:|----------:|
| EvaluationEngine_Evaluate | 11.67 µs | 11.8% | 11.35 µs | 10.25 µs | 13.80 µs | 85.7 k | 8.1 KiB |       126 |

## `github.com/CryptoSingh1337/beacon/evaluation-engine/internal/rules`

| Benchmark                          |   Time/op |     ± |    Median |      Min |       Max |   Ops/s |     B/op | Allocs/op |
|------------------------------------|----------:|------:|----------:|---------:|----------:|--------:|---------:|----------:|
| Compile/number                     |   2.76 µs | 10.3% |   2.72 µs |  2.45 µs |   3.22 µs | 362.0 k |  3.5 KiB |        54 |
| Compile/string                     |   3.89 µs |  5.8% |   3.88 µs |  3.63 µs |   4.18 µs | 256.9 k |  3.5 KiB |        54 |
| Compile/and                        |   6.96 µs | 10.4% |   6.89 µs |  6.16 µs |   7.78 µs | 143.7 k |  4.9 KiB |        73 |
| Compile/short_circuit_or           |   7.88 µs |  6.9% |   8.13 µs |  7.18 µs |   8.36 µs | 126.9 k |  5.2 KiB |        76 |
| Compile/nested                     |  15.28 µs |  6.1% |  15.02 µs | 14.29 µs |  16.36 µs |  65.4 k | 11.0 KiB |       145 |
| Compile/deep_path                  |   4.51 µs | 10.9% |   4.38 µs |  3.85 µs |   5.15 µs | 221.9 k |  3.6 KiB |        54 |
| Compile/in_one_of_numbers          |   8.23 µs |  4.5% |   8.33 µs |  7.58 µs |   8.52 µs | 121.6 k |  6.2 KiB |        87 |
| Compile/in_one_of_strings          |   7.97 µs |  7.7% |   7.75 µs |  7.36 µs |   8.65 µs | 125.4 k |  5.8 KiB |        82 |
| Compile/in_one_of_100              |  77.98 µs |  7.9% |  76.86 µs | 68.83 µs |  83.98 µs |  12.8 k | 55.5 KiB |       484 |
| Compile/in_all_of_numbers          |   7.90 µs | 19.8% |   7.48 µs |  6.36 µs |  10.27 µs | 126.6 k |  5.3 KiB |        77 |
| Compile/in_all_of_strings          |   7.63 µs | 19.6% |   7.56 µs |  6.12 µs |   9.90 µs | 131.1 k |  5.4 KiB |        77 |
| Compile/in_all_of_100              |  79.31 µs | 20.2% |  71.28 µs | 63.14 µs | 101.28 µs |  12.6 k | 55.5 KiB |       484 |
| Compile/chain_50                   | 128.96 µs | 27.9% | 126.35 µs | 99.62 µs | 188.80 µs |   7.8 k | 75.9 KiB |       851 |
| CompileSyntaxError                 |   6.74 µs | 20.2% |   6.31 µs |  5.69 µs |   9.12 µs | 148.3 k |  4.7 KiB |        82 |
| Evaluate/number                    |  386.3 ns |  1.3% |  386.4 ns | 379.6 ns |  393.6 ns |  2.59 M |    160 B |        11 |
| Evaluate/string                    |  415.8 ns |  5.4% |  415.9 ns | 393.0 ns |  439.1 ns |  2.40 M |    168 B |        10 |
| Evaluate/and                       |  670.1 ns |  1.6% |  669.2 ns | 658.3 ns |  686.2 ns |  1.49 M |    240 B |        16 |
| Evaluate/short_circuit_or          |  410.8 ns |  2.2% |  414.5 ns | 396.7 ns |  420.1 ns |  2.43 M |    160 B |        11 |
| Evaluate/nested                    |   1.10 µs |  1.6% |   1.09 µs |  1.08 µs |   1.12 µs | 909.8 k |    360 B |        22 |
| Evaluate/deep_path                 |  498.7 ns |  3.2% |  496.5 ns | 477.3 ns |  518.2 ns |  2.01 M |    184 B |        10 |
| Evaluate/in_one_of_numbers         |  479.6 ns |  3.5% |  486.1 ns | 459.0 ns |  498.2 ns |  2.09 M |    168 B |        13 |
| Evaluate/in_one_of_strings         |  552.9 ns |  1.8% |  549.2 ns | 539.9 ns |  563.5 ns |  1.81 M |    200 B |        12 |
| Evaluate/in_one_of_100             |   6.11 µs |  1.5% |   6.08 µs |  6.01 µs |   6.23 µs | 163.7 k |  1.7 KiB |       109 |
| Evaluate/in_all_of_numbers         |  604.2 ns |  1.2% |  606.2 ns | 596.4 ns |  612.3 ns |  1.65 M |    240 B |        16 |
| Evaluate/in_all_of_strings         |  672.5 ns |  2.8% |  674.4 ns | 645.8 ns |  692.0 ns |  1.49 M |    304 B |        16 |
| Evaluate/in_all_of_100             |  13.52 µs | 13.7% |  12.59 µs | 11.73 µs |  15.57 µs |  74.0 k | 10.2 KiB |       214 |
| Evaluate/chain_50                  |  12.50 µs |  2.4% |  12.43 µs | 12.08 µs |  12.80 µs |  80.0 k |  4.5 KiB |       306 |
| EvaluateParallel/number            |  110.2 ns |  0.8% |  110.6 ns | 108.8 ns |  111.0 ns |  9.08 M |    160 B |        11 |
| EvaluateParallel/string            |  111.5 ns |  1.1% |  111.6 ns | 109.8 ns |  112.8 ns |  8.97 M |    168 B |        10 |
| EvaluateParallel/and               |  175.1 ns |  1.6% |  175.2 ns | 171.7 ns |  179.2 ns |  5.71 M |    240 B |        16 |
| EvaluateParallel/short_circuit_or  |  106.4 ns |  1.2% |  105.9 ns | 104.9 ns |  108.1 ns |  9.40 M |    160 B |        11 |
| EvaluateParallel/nested            |  285.4 ns |  1.2% |  285.8 ns | 281.2 ns |  289.5 ns |  3.50 M |    360 B |        22 |
| EvaluateParallel/deep_path         |  132.5 ns |  0.5% |  132.3 ns | 131.6 ns |  133.1 ns |  7.55 M |    184 B |        10 |
| EvaluateParallel/in_one_of_numbers |  126.3 ns |  2.0% |  125.4 ns | 124.7 ns |  130.6 ns |  7.92 M |    168 B |        13 |
| EvaluateParallel/in_one_of_strings |  137.9 ns |  0.6% |  137.9 ns | 136.5 ns |  138.6 ns |  7.25 M |    200 B |        12 |
| EvaluateParallel/in_one_of_100     |   1.36 µs |  0.7% |   1.36 µs |  1.35 µs |   1.38 µs | 735.8 k |  1.7 KiB |       109 |
| EvaluateParallel/in_all_of_numbers |  166.7 ns |  1.0% |  166.4 ns | 165.1 ns |  168.7 ns |  6.00 M |    240 B |        16 |
| EvaluateParallel/in_all_of_strings |  187.8 ns |  0.7% |  187.6 ns | 186.2 ns |  189.4 ns |  5.33 M |    304 B |        16 |
| EvaluateParallel/in_all_of_100     |   3.78 µs |  1.2% |   3.79 µs |  3.73 µs |   3.83 µs | 264.3 k | 10.2 KiB |       214 |
| EvaluateParallel/chain_50          |   3.41 µs |  1.9% |   3.38 µs |  3.36 µs |   3.52 µs | 293.6 k |  4.5 KiB |       306 |
| EvaluateError/unknown_identifier   |  438.2 ns |  3.5% |  434.2 ns | 417.1 ns |  453.7 ns |  2.28 M |    200 B |         9 |
| EvaluateError/type_mismatch        |  675.0 ns |  4.0% |  678.2 ns | 637.2 ns |  706.6 ns |  1.48 M |    344 B |        13 |

## Compile vs evaluate

A rule is compiled once and evaluated many times. *Compile ÷ evaluate* is how many evaluations one compile costs; below 1 means evaluating is slower than compiling, which points to a problem in the evaluator.

| Case              |   Compile | Evaluate | Evaluate (parallel) | Compile ÷ evaluate |
|-------------------|----------:|---------:|--------------------:|-------------------:|
| number            |   2.76 µs | 386.3 ns |            110.2 ns |               7.2× |
| string            |   3.89 µs | 415.8 ns |            111.5 ns |               9.4× |
| and               |   6.96 µs | 670.1 ns |            175.1 ns |              10.4× |
| short_circuit_or  |   7.88 µs | 410.8 ns |            106.4 ns |              19.2× |
| nested            |  15.28 µs |  1.10 µs |            285.4 ns |              13.9× |
| deep_path         |   4.51 µs | 498.7 ns |            132.5 ns |               9.0× |
| in_one_of_numbers |   8.23 µs | 479.6 ns |            126.3 ns |              17.2× |
| in_one_of_strings |   7.97 µs | 552.9 ns |            137.9 ns |              14.4× |
| in_one_of_100     |  77.98 µs |  6.11 µs |             1.36 µs |              12.8× |
| in_all_of_numbers |   7.90 µs | 604.2 ns |            166.7 ns |              13.1× |
| in_all_of_strings |   7.63 µs | 672.5 ns |            187.8 ns |              11.3× |
| in_all_of_100     |  79.31 µs | 13.52 µs |             3.78 µs |               5.9× |
| chain_50          | 128.96 µs | 12.50 µs |             3.41 µs |              10.3× |

## Slowest benchmarks

| Benchmark              |   Time/op |     B/op | Allocs/op |
|------------------------|----------:|---------:|----------:|
| Compile/chain_50       | 128.96 µs | 75.9 KiB |       851 |
| Compile/in_all_of_100  |  79.31 µs | 55.5 KiB |       484 |
| Compile/in_one_of_100  |  77.98 µs | 55.5 KiB |       484 |
| Compile/nested         |  15.28 µs | 11.0 KiB |       145 |
| Evaluate/in_all_of_100 |  13.52 µs | 10.2 KiB |       214 |

## Comparing runs

Every run keeps its unmodified output in `raw.txt`. To compare two runs, for example before and after a change:

```sh
go run golang.org/x/perf/cmd/benchstat@latest old/raw.txt new/raw.txt
```
