# Evaluation engine benchmark report

| | |
|---|---|
| Date | 2026-11-07T17:55:34+05:30 |
| Commit | 62213e4 |
| Go | go1.27.2 |
| OS/Arch | windows/amd64 |
| CPU | 13th Gen Intel(R) Core(TM) i5-13400F |
| GOMAXPROCS | 16 |
| Runs per benchmark | 5 × 1s |

Times are the mean across runs. ± is the coefficient of variation; above 5% the numbers are noisy, so close other programs and run again with a higher `-count`. Throughput is 1s ÷ mean time, so parallel benchmarks show the throughput of all 16 threads together.

## `github.com/CryptoSingh1337/beacon/evaluation-engine`

| Benchmark | Time/op | ± | Median | Min | Max | Ops/s | B/op | Allocs/op |
|---|--:|--:|--:|--:|--:|--:|--:|--:|
| Compile/number | 3.85 µs | 11.1% | 4.04 µs | 3.23 µs | 4.26 µs | 259.7 k | 3.1 KiB | 55 |
| Compile/string | 4.23 µs | 8.7% | 4.21 µs | 3.77 µs | 4.74 µs | 236.6 k | 3.2 KiB | 55 |
| Compile/and | 6.74 µs | 5.6% | 6.62 µs | 6.30 µs | 7.15 µs | 148.3 k | 4.5 KiB | 75 |
| Compile/short_circuit_or | 7.03 µs | 10.9% | 6.98 µs | 6.23 µs | 8.19 µs | 142.3 k | 4.6 KiB | 79 |
| Compile/nested | 14.54 µs | 6.0% | 14.70 µs | 13.61 µs | 15.58 µs | 68.8 k | 9.9 KiB | 154 |
| Compile/deep_path | 4.52 µs | 3.5% | 4.49 µs | 4.35 µs | 4.77 µs | 221.0 k | 3.2 KiB | 55 |
| Compile/in_one_of_numbers | 7.82 µs | 5.4% | 8.06 µs | 7.26 µs | 8.21 µs | 127.9 k | 6.0 KiB | 93 |
| Compile/in_one_of_strings | 7.64 µs | 1.9% | 7.64 µs | 7.44 µs | 7.85 µs | 130.8 k | 5.7 KiB | 87 |
| Compile/in_one_of_100 | 80.88 µs | 5.0% | 80.27 µs | 75.85 µs | 86.91 µs | 12.4 k | 61.9 KiB | 588 |
| Compile/in_all_of_numbers | 5.94 µs | 5.6% | 5.77 µs | 5.60 µs | 6.36 µs | 168.2 k | 5.0 KiB | 79 |
| Compile/in_all_of_strings | 6.73 µs | 7.1% | 6.57 µs | 6.16 µs | 7.41 µs | 148.5 k | 5.0 KiB | 79 |
| Compile/in_all_of_100 | 81.07 µs | 9.7% | 77.20 µs | 74.19 µs | 92.36 µs | 12.3 k | 58.4 KiB | 584 |
| Compile/chain_50 | 99.60 µs | 5.5% | 99.21 µs | 93.83 µs | 107.24 µs | 10.0 k | 70.0 KiB | 853 |
| CompileSyntaxError | 5.27 µs | 4.4% | 5.38 µs | 4.90 µs | 5.44 µs | 189.8 k | 4.3 KiB | 77 |
| Evaluate/number | 33.9 ns | 2.3% | 33.6 ns | 33.1 ns | 35.1 ns | 29.47 M | 0 B | 0 |
| Evaluate/string | 36.6 ns | 1.6% | 36.6 ns | 36.0 ns | 37.4 ns | 27.34 M | 0 B | 0 |
| Evaluate/and | 70.1 ns | 2.4% | 69.4 ns | 68.7 ns | 72.6 ns | 14.27 M | 0 B | 0 |
| Evaluate/short_circuit_or | 37.5 ns | 5.2% | 37.8 ns | 35.0 ns | 40.1 ns | 26.66 M | 0 B | 0 |
| Evaluate/nested | 101.0 ns | 1.7% | 100.2 ns | 99.7 ns | 103.7 ns | 9.90 M | 0 B | 0 |
| Evaluate/deep_path | 76.8 ns | 6.2% | 74.9 ns | 72.8 ns | 83.5 ns | 13.03 M | 0 B | 0 |
| Evaluate/in_one_of_numbers | 41.9 ns | 2.6% | 41.7 ns | 40.7 ns | 43.6 ns | 23.87 M | 0 B | 0 |
| Evaluate/in_one_of_strings | 41.4 ns | 0.8% | 41.3 ns | 41.1 ns | 41.8 ns | 24.16 M | 0 B | 0 |
| Evaluate/in_one_of_100 | 39.9 ns | 0.4% | 39.9 ns | 39.6 ns | 40.0 ns | 25.08 M | 0 B | 0 |
| Evaluate/in_all_of_numbers | 165.3 ns | 2.0% | 166.9 ns | 160.1 ns | 168.4 ns | 6.05 M | 48 B | 4 |
| Evaluate/in_all_of_strings | 211.9 ns | 13.7% | 199.0 ns | 185.5 ns | 250.7 ns | 4.72 M | 96 B | 4 |
| Evaluate/in_all_of_100 | 6.53 µs | 12.8% | 6.46 µs | 5.51 µs | 7.82 µs | 153.2 k | 6.7 KiB | 104 |
| Evaluate/chain_50 | 1.57 µs | 3.2% | 1.55 µs | 1.54 µs | 1.66 µs | 636.5 k | 0 B | 0 |
| EvaluateParallel/number | 4.0 ns | 0.7% | 4.0 ns | 4.0 ns | 4.1 ns | 248.47 M | 0 B | 0 |
| EvaluateParallel/string | 7.5 ns | 1.7% | 7.5 ns | 7.3 ns | 7.6 ns | 133.48 M | 0 B | 0 |
| EvaluateParallel/and | 12.0 ns | 17.3% | 12.7 ns | 8.3 ns | 13.4 ns | 83.25 M | 0 B | 0 |
| EvaluateParallel/short_circuit_or | 7.4 ns | 23.3% | 8.0 ns | 4.3 ns | 8.4 ns | 135.99 M | 0 B | 0 |
| EvaluateParallel/nested | 16.1 ns | 12.0% | 16.9 ns | 12.6 ns | 17.1 ns | 62.30 M | 0 B | 0 |
| EvaluateParallel/deep_path | 11.2 ns | 2.1% | 11.3 ns | 10.9 ns | 11.6 ns | 88.95 M | 0 B | 0 |
| EvaluateParallel/in_one_of_numbers | 8.4 ns | 16.8% | 9.0 ns | 6.0 ns | 9.4 ns | 119.19 M | 0 B | 0 |
| EvaluateParallel/in_one_of_strings | 8.8 ns | 4.3% | 8.7 ns | 8.4 ns | 9.3 ns | 114.22 M | 0 B | 0 |
| EvaluateParallel/in_one_of_100 | 8.3 ns | 15.8% | 8.8 ns | 6.0 ns | 9.2 ns | 119.83 M | 0 B | 0 |
| EvaluateParallel/in_all_of_numbers | 42.5 ns | 5.3% | 42.0 ns | 40.0 ns | 45.1 ns | 23.53 M | 48 B | 4 |
| EvaluateParallel/in_all_of_strings | 57.1 ns | 2.7% | 56.4 ns | 55.8 ns | 59.8 ns | 17.51 M | 96 B | 4 |
| EvaluateParallel/in_all_of_100 | 2.38 µs | 2.6% | 2.42 µs | 2.31 µs | 2.43 µs | 419.7 k | 6.7 KiB | 104 |
| EvaluateParallel/chain_50 | 233.6 ns | 6.9% | 226.3 ns | 216.1 ns | 257.5 ns | 4.28 M | 0 B | 0 |
| EvaluateError/unknown_identifier | 157.0 ns | 1.8% | 156.1 ns | 153.3 ns | 160.7 ns | 6.37 M | 96 B | 3 |
| EvaluateError/type_mismatch | 249.9 ns | 1.7% | 251.3 ns | 245.3 ns | 255.6 ns | 4.00 M | 144 B | 4 |
| Engine_Evaluate | 136.3 ns | 3.3% | 137.6 ns | 129.3 ns | 141.3 ns | 7.33 M | 64 B | 2 |

## Compile vs evaluate

A rule is compiled once and evaluated many times. *Compile ÷ evaluate* is how many evaluations one compile costs; below 1 means evaluating is slower than compiling, which points to a problem in the evaluator.

| Case | Compile | Evaluate | Evaluate (parallel) | Compile ÷ evaluate |
|---|--:|--:|--:|--:|
| number | 3.85 µs | 33.9 ns | 4.0 ns | 113.4× |
| string | 4.23 µs | 36.6 ns | 7.5 ns | 115.6× |
| and | 6.74 µs | 70.1 ns | 12.0 ns | 96.2× |
| short_circuit_or | 7.03 µs | 37.5 ns | 7.4 ns | 187.3× |
| nested | 14.54 µs | 101.0 ns | 16.1 ns | 143.9× |
| deep_path | 4.52 µs | 76.8 ns | 11.2 ns | 58.9× |
| in_one_of_numbers | 7.82 µs | 41.9 ns | 8.4 ns | 186.7× |
| in_one_of_strings | 7.64 µs | 41.4 ns | 8.8 ns | 184.7× |
| in_one_of_100 | 80.88 µs | 39.9 ns | 8.3 ns | 2028.3× |
| in_all_of_numbers | 5.94 µs | 165.3 ns | 42.5 ns | 36.0× |
| in_all_of_strings | 6.73 µs | 211.9 ns | 57.1 ns | 31.8× |
| in_all_of_100 | 81.07 µs | 6.53 µs | 2.38 µs | 12.4× |
| chain_50 | 99.60 µs | 1.57 µs | 233.6 ns | 63.4× |

## Slowest benchmarks

| Benchmark | Time/op | B/op | Allocs/op |
|---|--:|--:|--:|
| Compile/chain_50 | 99.60 µs | 70.0 KiB | 853 |
| Compile/in_all_of_100 | 81.07 µs | 58.4 KiB | 584 |
| Compile/in_one_of_100 | 80.88 µs | 61.9 KiB | 588 |
| Compile/nested | 14.54 µs | 9.9 KiB | 154 |
| Compile/in_one_of_numbers | 7.82 µs | 6.0 KiB | 93 |

## Comparing runs

Every run keeps its unmodified output in `raw.txt`. To compare two runs, for example before and after a change:

```sh
go run golang.org/x/perf/cmd/benchstat@latest old/raw.txt new/raw.txt
```
