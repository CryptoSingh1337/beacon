# Evaluation engine benchmark report

| | |
|---|---|
| Date | 2026-11-07T17:12:45+05:30 |
| Commit | 17d6ea9 |
| Go | go1.27.2 |
| OS/Arch | windows/amd64 |
| CPU | 13th Gen Intel(R) Core(TM) i5-13400F |
| GOMAXPROCS | 16 |
| Runs per benchmark | 5 × 1s |

Times are the mean across runs. ± is the coefficient of variation; above 5% the numbers are noisy, so close other programs and run again with a higher `-count`. Throughput is 1s ÷ mean time, so parallel benchmarks show the throughput of all 16 threads together.

## `github.com/CryptoSingh1337/beacon/evaluation-engine`

| Benchmark | Time/op | ± | Median | Min | Max | Ops/s | B/op | Allocs/op |
|---|--:|--:|--:|--:|--:|--:|--:|--:|
| Compile/number | 3.06 µs | 3.5% | 3.06 µs | 2.93 µs | 3.17 µs | 327.3 k | 3.6 KiB | 61 |
| Compile/string | 3.98 µs | 4.4% | 4.00 µs | 3.79 µs | 4.18 µs | 251.1 k | 3.6 KiB | 61 |
| Compile/and | 7.68 µs | 8.2% | 7.75 µs | 6.77 µs | 8.26 µs | 130.2 k | 5.2 KiB | 88 |
| Compile/short_circuit_or | 8.01 µs | 4.7% | 7.95 µs | 7.63 µs | 8.62 µs | 124.9 k | 5.4 KiB | 92 |
| Compile/nested | 18.26 µs | 5.9% | 17.96 µs | 17.26 µs | 19.64 µs | 54.8 k | 11.7 KiB | 188 |
| Compile/deep_path | 5.27 µs | 7.1% | 5.27 µs | 4.83 µs | 5.76 µs | 189.9 k | 3.7 KiB | 61 |
| Compile/in_one_of_numbers | 9.69 µs | 3.0% | 9.84 µs | 9.33 µs | 9.97 µs | 103.2 k | 6.6 KiB | 110 |
| Compile/in_one_of_strings | 9.03 µs | 9.4% | 9.06 µs | 7.93 µs | 10.23 µs | 110.7 k | 6.3 KiB | 102 |
| Compile/in_one_of_100 | 97.52 µs | 6.5% | 97.66 µs | 90.73 µs | 106.44 µs | 10.3 k | 64.0 KiB | 797 |
| Compile/in_all_of_numbers | 8.17 µs | 9.6% | 8.04 µs | 7.44 µs | 9.48 µs | 122.4 k | 5.5 KiB | 92 |
| Compile/in_all_of_strings | 8.30 µs | 6.8% | 8.38 µs | 7.60 µs | 9.09 µs | 120.5 k | 5.6 KiB | 92 |
| Compile/in_all_of_100 | 88.66 µs | 4.4% | 88.80 µs | 84.05 µs | 94.54 µs | 11.3 k | 60.5 KiB | 793 |
| Compile/chain_50 | 124.49 µs | 4.7% | 123.13 µs | 118.09 µs | 133.77 µs | 8.0 k | 83.6 KiB | 1204 |
| CompileSyntaxError | 6.54 µs | 5.8% | 6.68 µs | 6.05 µs | 6.88 µs | 152.9 k | 4.8 KiB | 86 |
| Evaluate/number | 32.8 ns | 1.4% | 32.7 ns | 32.5 ns | 33.6 ns | 30.48 M | 0 B | 0 |
| Evaluate/string | 35.1 ns | 0.8% | 35.1 ns | 34.8 ns | 35.5 ns | 28.50 M | 0 B | 0 |
| Evaluate/and | 68.8 ns | 3.3% | 67.9 ns | 66.8 ns | 72.6 ns | 14.53 M | 0 B | 0 |
| Evaluate/short_circuit_or | 35.5 ns | 3.2% | 34.8 ns | 34.6 ns | 37.1 ns | 28.17 M | 0 B | 0 |
| Evaluate/nested | 102.2 ns | 1.7% | 102.5 ns | 99.2 ns | 103.9 ns | 9.79 M | 0 B | 0 |
| Evaluate/deep_path | 70.1 ns | 2.1% | 70.1 ns | 68.6 ns | 71.9 ns | 14.27 M | 0 B | 0 |
| Evaluate/in_one_of_numbers | 41.8 ns | 0.9% | 41.9 ns | 41.1 ns | 42.1 ns | 23.93 M | 0 B | 0 |
| Evaluate/in_one_of_strings | 40.4 ns | 1.2% | 40.2 ns | 40.1 ns | 41.2 ns | 24.78 M | 0 B | 0 |
| Evaluate/in_one_of_100 | 38.6 ns | 0.4% | 38.6 ns | 38.4 ns | 38.8 ns | 25.89 M | 0 B | 0 |
| Evaluate/in_all_of_numbers | 162.7 ns | 2.7% | 161.2 ns | 159.0 ns | 170.1 ns | 6.15 M | 48 B | 4 |
| Evaluate/in_all_of_strings | 190.0 ns | 8.6% | 193.3 ns | 162.0 ns | 203.7 ns | 5.26 M | 96 B | 4 |
| Evaluate/in_all_of_100 | 5.46 µs | 14.4% | 5.19 µs | 4.75 µs | 6.80 µs | 183.3 k | 6.7 KiB | 104 |
| Evaluate/chain_50 | 1.57 µs | 0.9% | 1.56 µs | 1.55 µs | 1.58 µs | 638.2 k | 0 B | 0 |
| EvaluateParallel/number | 3.9 ns | 0.4% | 3.9 ns | 3.9 ns | 3.9 ns | 256.20 M | 0 B | 0 |
| EvaluateParallel/string | 6.8 ns | 21.0% | 7.2 ns | 4.3 ns | 7.7 ns | 147.70 M | 0 B | 0 |
| EvaluateParallel/and | 11.9 ns | 17.3% | 12.5 ns | 8.3 ns | 13.3 ns | 84.08 M | 0 B | 0 |
| EvaluateParallel/short_circuit_or | 7.2 ns | 22.9% | 7.9 ns | 4.2 ns | 8.0 ns | 139.70 M | 0 B | 0 |
| EvaluateParallel/nested | 16.1 ns | 13.5% | 16.8 ns | 12.2 ns | 17.5 ns | 62.08 M | 0 B | 0 |
| EvaluateParallel/deep_path | 11.4 ns | 7.6% | 11.7 ns | 10.0 ns | 12.1 ns | 87.77 M | 0 B | 0 |
| EvaluateParallel/in_one_of_numbers | 8.7 ns | 1.5% | 8.8 ns | 8.6 ns | 8.8 ns | 114.62 M | 0 B | 0 |
| EvaluateParallel/in_one_of_strings | 7.4 ns | 23.7% | 8.3 ns | 5.5 ns | 9.1 ns | 134.43 M | 0 B | 0 |
| EvaluateParallel/in_one_of_100 | 8.7 ns | 5.0% | 8.6 ns | 8.3 ns | 9.3 ns | 115.51 M | 0 B | 0 |
| EvaluateParallel/in_all_of_numbers | 43.6 ns | 1.2% | 43.4 ns | 43.1 ns | 44.5 ns | 22.92 M | 48 B | 4 |
| EvaluateParallel/in_all_of_strings | 58.5 ns | 0.7% | 58.3 ns | 58.1 ns | 59.1 ns | 17.10 M | 96 B | 4 |
| EvaluateParallel/in_all_of_100 | 2.47 µs | 0.7% | 2.48 µs | 2.45 µs | 2.49 µs | 404.2 k | 6.7 KiB | 104 |
| EvaluateParallel/chain_50 | 233.6 ns | 2.4% | 235.8 ns | 223.7 ns | 237.7 ns | 4.28 M | 0 B | 0 |
| EvaluateError/unknown_identifier | 149.2 ns | 3.1% | 148.1 ns | 143.5 ns | 155.2 ns | 6.70 M | 96 B | 3 |
| EvaluateError/type_mismatch | 247.5 ns | 2.7% | 246.2 ns | 241.0 ns | 258.6 ns | 4.04 M | 144 B | 4 |
| Engine_Evaluate | 127.3 ns | 2.3% | 126.9 ns | 124.2 ns | 131.0 ns | 7.86 M | 64 B | 2 |

## Compile vs evaluate

A rule is compiled once and evaluated many times. *Compile ÷ evaluate* is how many evaluations one compile costs; below 1 means evaluating is slower than compiling, which points to a problem in the evaluator.

| Case | Compile | Evaluate | Evaluate (parallel) | Compile ÷ evaluate |
|---|--:|--:|--:|--:|
| number | 3.06 µs | 32.8 ns | 3.9 ns | 93.1× |
| string | 3.98 µs | 35.1 ns | 6.8 ns | 113.5× |
| and | 7.68 µs | 68.8 ns | 11.9 ns | 111.5× |
| short_circuit_or | 8.01 µs | 35.5 ns | 7.2 ns | 225.5× |
| nested | 18.26 µs | 102.2 ns | 16.1 ns | 178.7× |
| deep_path | 5.27 µs | 70.1 ns | 11.4 ns | 75.1× |
| in_one_of_numbers | 9.69 µs | 41.8 ns | 8.7 ns | 231.8× |
| in_one_of_strings | 9.03 µs | 40.4 ns | 7.4 ns | 223.8× |
| in_one_of_100 | 97.52 µs | 38.6 ns | 8.7 ns | 2524.8× |
| in_all_of_numbers | 8.17 µs | 162.7 ns | 43.6 ns | 50.2× |
| in_all_of_strings | 8.30 µs | 190.0 ns | 58.5 ns | 43.7× |
| in_all_of_100 | 88.66 µs | 5.46 µs | 2.47 µs | 16.2× |
| chain_50 | 124.49 µs | 1.57 µs | 233.6 ns | 79.4× |

## Slowest benchmarks

| Benchmark | Time/op | B/op | Allocs/op |
|---|--:|--:|--:|
| Compile/chain_50 | 124.49 µs | 83.6 KiB | 1204 |
| Compile/in_one_of_100 | 97.52 µs | 64.0 KiB | 797 |
| Compile/in_all_of_100 | 88.66 µs | 60.5 KiB | 793 |
| Compile/nested | 18.26 µs | 11.7 KiB | 188 |
| Compile/in_one_of_numbers | 9.69 µs | 6.6 KiB | 110 |

## Comparing runs

Every run keeps its unmodified output in `raw.txt`. To compare two runs, for example before and after a change:

```sh
go run golang.org/x/perf/cmd/benchstat@latest old/raw.txt new/raw.txt
```
