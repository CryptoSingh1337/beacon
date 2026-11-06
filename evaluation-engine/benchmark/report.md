# Evaluation engine benchmark report

|                    |                                      |
|--------------------|--------------------------------------|
| Date               | 2026-11-06T22:59:04+05:30            |
| Commit             | e369164                              |
| Go                 | go1.27.2                             |
| OS/Arch            | windows/amd64                        |
| CPU                | 13th Gen Intel(R) Core(TM) i5-13400F |
| GOMAXPROCS         | 16                                   |
| Runs per benchmark | 5 × 1s                               |

Times are the mean across runs. ± is the coefficient of variation; above 5% the numbers are noisy, so close other programs and run again with a higher `-count`. Throughput is 1s ÷ mean time, so parallel benchmarks show the throughput of all 16 threads together.

## `github.com/CryptoSingh1337/beacon/evaluation-engine`

| Benchmark                 |  Time/op |    ± |   Median |      Min |      Max |  Ops/s |  B/op | Allocs/op |
|---------------------------|---------:|-----:|---------:|---------:|---------:|-------:|------:|----------:|
| EvaluationEngine_Evaluate | 204.8 ns | 4.2% | 203.5 ns | 194.9 ns | 215.0 ns | 4.88 M | 144 B |         8 |

## `github.com/CryptoSingh1337/beacon/evaluation-engine/internal/rules`

| Benchmark                          |   Time/op |     ± |    Median |       Min |       Max |   Ops/s |     B/op | Allocs/op |
|------------------------------------|----------:|------:|----------:|----------:|----------:|--------:|---------:|----------:|
| Compile/number                     |   3.42 µs | 10.2% |   3.30 µs |   3.00 µs |   3.88 µs | 292.5 k |  3.6 KiB |        62 |
| Compile/string                     |   5.45 µs | 25.5% |   4.84 µs |   4.67 µs |   7.92 µs | 183.3 k |  3.6 KiB |        62 |
| Compile/and                        |  14.43 µs | 29.2% |  12.90 µs |  11.93 µs |  21.91 µs |  69.3 k |  5.2 KiB |        89 |
| Compile/short_circuit_or           |  12.27 µs |  5.9% |  12.04 µs |  11.45 µs |  13.30 µs |  81.5 k |  5.4 KiB |        93 |
| Compile/nested                     |  26.35 µs |  1.6% |  26.48 µs |  25.67 µs |  26.81 µs |  38.0 k | 11.7 KiB |       189 |
| Compile/deep_path                  |   6.28 µs | 17.7% |   5.65 µs |   5.39 µs |   8.04 µs | 159.3 k |  3.7 KiB |        62 |
| Compile/in_one_of_numbers          |   9.04 µs |  5.3% |   9.02 µs |   8.62 µs |   9.77 µs | 110.6 k |  6.6 KiB |       111 |
| Compile/in_one_of_strings          |   8.78 µs |  5.8% |   8.99 µs |   8.02 µs |   9.30 µs | 114.0 k |  6.3 KiB |       103 |
| Compile/in_one_of_100              |  88.45 µs |  7.6% |  86.59 µs |  82.22 µs |  95.58 µs |  11.3 k | 64.0 KiB |       798 |
| Compile/in_all_of_numbers          |   6.75 µs |  5.2% |   6.75 µs |   6.43 µs |   7.30 µs | 148.1 k |  5.5 KiB |        93 |
| Compile/in_all_of_strings          |   6.96 µs |  2.4% |   6.97 µs |   6.69 µs |   7.13 µs | 143.6 k |  5.6 KiB |        93 |
| Compile/in_all_of_100              |  78.09 µs |  3.0% |  77.02 µs |  75.94 µs |  81.83 µs |  12.8 k | 60.5 KiB |       794 |
| Compile/chain_50                   | 111.85 µs |  2.4% | 110.91 µs | 108.98 µs | 114.96 µs |   8.9 k | 83.6 KiB |      1205 |
| CompileSyntaxError                 |   5.70 µs |  5.4% |   5.76 µs |   5.32 µs |   6.01 µs | 175.5 k |  4.8 KiB |        86 |
| Evaluate/number                    |  115.6 ns |  2.2% |  115.3 ns |  113.1 ns |  119.7 ns |  8.65 M |     80 B |         6 |
| Evaluate/string                    |  183.8 ns |  3.3% |  186.8 ns |  173.1 ns |  187.6 ns |  5.44 M |     80 B |         5 |
| Evaluate/and                       |  325.6 ns |  1.2% |  325.8 ns |  322.2 ns |  331.3 ns |  3.07 M |    128 B |         9 |
| Evaluate/short_circuit_or          |  191.9 ns |  7.9% |  197.5 ns |  165.1 ns |  201.1 ns |  5.21 M |     80 B |         6 |
| Evaluate/nested                    |  262.9 ns |  6.4% |  261.9 ns |  241.8 ns |  285.5 ns |  3.80 M |    144 B |        10 |
| Evaluate/deep_path                 |  174.2 ns | 25.5% |  159.4 ns |  139.9 ns |  252.2 ns |  5.74 M |     80 B |         5 |
| Evaluate/in_one_of_numbers         |  218.7 ns |  5.8% |  224.5 ns |  196.0 ns |  226.3 ns |  4.57 M |     80 B |         5 |
| Evaluate/in_one_of_strings         |  127.3 ns |  7.1% |  128.8 ns |  112.8 ns |  136.0 ns |  7.86 M |     88 B |         5 |
| Evaluate/in_one_of_100             |  118.3 ns |  3.6% |  116.9 ns |  113.7 ns |  125.0 ns |  8.45 M |     88 B |         5 |
| Evaluate/in_all_of_numbers         |  325.2 ns | 21.1% |  290.1 ns |  275.1 ns |  442.6 ns |  3.07 M |    144 B |         9 |
| Evaluate/in_all_of_strings         |  310.8 ns | 27.4% |  267.8 ns |  255.9 ns |  459.6 ns |  3.22 M |    192 B |         9 |
| Evaluate/in_all_of_100             |   7.04 µs | 19.9% |   6.66 µs |   5.58 µs |   8.82 µs | 142.1 k |  6.8 KiB |       109 |
| Evaluate/chain_50                  |   7.25 µs |  0.5% |   7.26 µs |   7.19 µs |   7.28 µs | 138.0 k |  2.4 KiB |       202 |
| EvaluateParallel/number            |   94.6 ns |  1.5% |   94.9 ns |   92.8 ns |   96.2 ns | 10.57 M |     80 B |         6 |
| EvaluateParallel/string            |   97.8 ns |  2.1% |   96.5 ns |   96.4 ns |  101.2 ns | 10.23 M |     80 B |         5 |
| EvaluateParallel/and               |   74.1 ns |  4.8% |   73.2 ns |   70.4 ns |   79.8 ns | 13.50 M |    128 B |         9 |
| EvaluateParallel/short_circuit_or  |   43.1 ns |  1.7% |   43.1 ns |   42.3 ns |   44.1 ns | 23.19 M |     80 B |         6 |
| EvaluateParallel/nested            |  186.3 ns | 12.2% |  195.8 ns |  146.0 ns |  199.8 ns |  5.37 M |    144 B |        10 |
| EvaluateParallel/deep_path         |  122.7 ns |  2.1% |  121.7 ns |  120.0 ns |  126.7 ns |  8.15 M |     80 B |         5 |
| EvaluateParallel/in_one_of_numbers |  104.2 ns |  1.6% |  104.7 ns |  102.2 ns |  105.8 ns |  9.59 M |     80 B |         5 |
| EvaluateParallel/in_one_of_strings |  103.9 ns |  1.0% |  104.0 ns |  102.6 ns |  105.4 ns |  9.62 M |     88 B |         5 |
| EvaluateParallel/in_one_of_100     |  111.4 ns |  1.3% |  111.6 ns |  109.4 ns |  113.3 ns |  8.97 M |     88 B |         5 |
| EvaluateParallel/in_all_of_numbers |  190.8 ns |  3.1% |  190.1 ns |  185.0 ns |  200.8 ns |  5.24 M |    144 B |         9 |
| EvaluateParallel/in_all_of_strings |  217.6 ns |  0.8% |  217.8 ns |  215.5 ns |  219.6 ns |  4.60 M |    192 B |         9 |
| EvaluateParallel/in_all_of_100     |   4.42 µs | 23.7% |   4.87 µs |   2.55 µs |   4.97 µs | 226.3 k |  6.8 KiB |       109 |
| EvaluateParallel/chain_50          |   1.52 µs | 24.1% |   1.36 µs |   1.34 µs |   2.18 µs | 656.7 k |  2.4 KiB |       202 |
| EvaluateError/unknown_identifier   |  303.1 ns |  0.5% |  303.3 ns |  300.5 ns |  304.8 ns |  3.30 M |    128 B |         5 |
| EvaluateError/type_mismatch        |  590.3 ns |  1.7% |  589.7 ns |  578.1 ns |  604.8 ns |  1.69 M |    272 B |         9 |

## Compile vs evaluate

A rule is compiled once and evaluated many times. *Compile ÷ evaluate* is how many evaluations one compile costs; below 1 means evaluating is slower than compiling, which points to a problem in the evaluator.

| Case              |   Compile | Evaluate | Evaluate (parallel) | Compile ÷ evaluate |
|-------------------|----------:|---------:|--------------------:|-------------------:|
| number            |   3.42 µs | 115.6 ns |             94.6 ns |              29.6× |
| string            |   5.45 µs | 183.8 ns |             97.8 ns |              29.7× |
| and               |  14.43 µs | 325.6 ns |             74.1 ns |              44.3× |
| short_circuit_or  |  12.27 µs | 191.9 ns |             43.1 ns |              64.0× |
| nested            |  26.35 µs | 262.9 ns |            186.3 ns |             100.2× |
| deep_path         |   6.28 µs | 174.2 ns |            122.7 ns |              36.0× |
| in_one_of_numbers |   9.04 µs | 218.7 ns |            104.2 ns |              41.3× |
| in_one_of_strings |   8.78 µs | 127.3 ns |            103.9 ns |              68.9× |
| in_one_of_100     |  88.45 µs | 118.3 ns |            111.4 ns |             747.7× |
| in_all_of_numbers |   6.75 µs | 325.2 ns |            190.8 ns |              20.8× |
| in_all_of_strings |   6.96 µs | 310.8 ns |            217.6 ns |              22.4× |
| in_all_of_100     |  78.09 µs |  7.04 µs |             4.42 µs |              11.1× |
| chain_50          | 111.85 µs |  7.25 µs |             1.52 µs |              15.4× |

## Slowest benchmarks

| Benchmark             |   Time/op |     B/op | Allocs/op |
|-----------------------|----------:|---------:|----------:|
| Compile/chain_50      | 111.85 µs | 83.6 KiB |      1205 |
| Compile/in_one_of_100 |  88.45 µs | 64.0 KiB |       798 |
| Compile/in_all_of_100 |  78.09 µs | 60.5 KiB |       794 |
| Compile/nested        |  26.35 µs | 11.7 KiB |       189 |
| Compile/and           |  14.43 µs |  5.2 KiB |        89 |

## Comparing runs

Every run keeps its unmodified output in `raw.txt`. To compare two runs, for example before and after a change:

```sh
go run golang.org/x/perf/cmd/benchstat@latest old/raw.txt new/raw.txt
```
