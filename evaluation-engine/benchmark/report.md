# Evaluation engine benchmark report

| | |
|---|---|
| Date | 2026-11-07T18:52:03+05:30 |
| Commit | 3d694b5 |
| Go | go1.27.2 |
| OS/Arch | windows/amd64 |
| CPU | 13th Gen Intel(R) Core(TM) i5-13400F |
| GOMAXPROCS | 16 |
| Runs per benchmark | 5 × 1s |

Times are the mean across runs. ± is the coefficient of variation; above 5% the numbers are noisy, so close other programs and run again with a higher `-count`. Throughput is 1s ÷ mean time, so parallel benchmarks show the throughput of all 16 threads together.

## `github.com/CryptoSingh1337/beacon/evaluation-engine`

| Benchmark | Time/op | ± | Median | Min | Max | Ops/s | B/op | Allocs/op |
|---|--:|--:|--:|--:|--:|--:|--:|--:|
| Compile/number | 2.55 µs | 4.9% | 2.49 µs | 2.45 µs | 2.75 µs | 392.2 k | 3.1 KiB | 55 |
| Compile/string | 2.79 µs | 4.6% | 2.79 µs | 2.62 µs | 2.96 µs | 358.8 k | 3.2 KiB | 55 |
| Compile/boolean | 3.17 µs | 10.7% | 3.23 µs | 2.75 µs | 3.64 µs | 315.2 k | 3.1 KiB | 55 |
| Compile/and | 6.06 µs | 8.8% | 5.87 µs | 5.49 µs | 6.76 µs | 165.1 k | 4.5 KiB | 75 |
| Compile/short_circuit_or | 6.29 µs | 14.0% | 6.29 µs | 4.86 µs | 7.02 µs | 159.0 k | 4.6 KiB | 79 |
| Compile/nested | 15.12 µs | 6.1% | 15.27 µs | 13.87 µs | 16.16 µs | 66.1 k | 9.9 KiB | 154 |
| Compile/deep_path | 4.37 µs | 4.5% | 4.32 µs | 4.10 µs | 4.59 µs | 228.9 k | 3.2 KiB | 55 |
| Compile/in_one_of_numbers | 7.64 µs | 13.7% | 7.75 µs | 5.98 µs | 8.78 µs | 130.9 k | 6.0 KiB | 93 |
| Compile/in_one_of_strings | 7.38 µs | 3.2% | 7.28 µs | 7.25 µs | 7.80 µs | 135.4 k | 5.7 KiB | 87 |
| Compile/in_one_of_100 | 89.51 µs | 8.5% | 86.25 µs | 82.51 µs | 100.16 µs | 11.2 k | 61.9 KiB | 588 |
| Compile/in_all_of_numbers | 6.88 µs | 4.1% | 6.90 µs | 6.48 µs | 7.26 µs | 145.3 k | 5.0 KiB | 79 |
| Compile/in_all_of_strings | 6.41 µs | 9.6% | 6.38 µs | 5.69 µs | 7.16 µs | 155.9 k | 5.0 KiB | 79 |
| Compile/in_all_of_100 | 79.79 µs | 5.1% | 80.93 µs | 74.24 µs | 84.45 µs | 12.5 k | 58.4 KiB | 584 |
| Compile/chain_50 | 110.42 µs | 12.6% | 103.67 µs | 96.54 µs | 131.53 µs | 9.1 k | 70.0 KiB | 853 |
| Compile/chain_700 | 1.39 ms | 6.2% | 1.42 ms | 1.24 ms | 1.45 ms | 719 | 986.3 KiB | 11262 |
| Compile/not_nested_64 | 78.98 µs | 6.1% | 77.02 µs | 74.19 µs | 86.02 µs | 12.7 k | 83.5 KiB | 1341 |
| CompileSyntaxError | 4.21 µs | 2.9% | 4.21 µs | 4.07 µs | 4.35 µs | 237.8 k | 4.3 KiB | 77 |
| Evaluate/number | 34.1 ns | 2.1% | 34.0 ns | 33.3 ns | 34.9 ns | 29.30 M | 0 B | 0 |
| Evaluate/string | 33.8 ns | 0.6% | 33.8 ns | 33.6 ns | 34.1 ns | 29.56 M | 0 B | 0 |
| Evaluate/boolean | 33.2 ns | 1.5% | 33.4 ns | 32.5 ns | 33.8 ns | 30.12 M | 0 B | 0 |
| Evaluate/and | 68.4 ns | 0.9% | 68.4 ns | 67.6 ns | 69.3 ns | 14.62 M | 0 B | 0 |
| Evaluate/short_circuit_or | 35.6 ns | 0.6% | 35.6 ns | 35.3 ns | 35.8 ns | 28.09 M | 0 B | 0 |
| Evaluate/nested | 100.2 ns | 0.9% | 100.6 ns | 99.1 ns | 101.1 ns | 9.98 M | 0 B | 0 |
| Evaluate/deep_path | 70.3 ns | 1.7% | 70.0 ns | 68.9 ns | 71.9 ns | 14.23 M | 0 B | 0 |
| Evaluate/in_one_of_numbers | 41.6 ns | 1.4% | 41.4 ns | 41.0 ns | 42.4 ns | 24.06 M | 0 B | 0 |
| Evaluate/in_one_of_strings | 41.4 ns | 1.5% | 41.1 ns | 41.0 ns | 42.5 ns | 24.14 M | 0 B | 0 |
| Evaluate/in_one_of_100 | 41.7 ns | 5.7% | 41.0 ns | 40.0 ns | 45.8 ns | 23.97 M | 0 B | 0 |
| Evaluate/in_all_of_numbers | 158.1 ns | 0.7% | 158.0 ns | 156.7 ns | 159.6 ns | 6.33 M | 48 B | 4 |
| Evaluate/in_all_of_strings | 158.5 ns | 1.6% | 157.6 ns | 155.6 ns | 162.3 ns | 6.31 M | 96 B | 4 |
| Evaluate/in_all_of_100 | 4.43 µs | 6.1% | 4.37 µs | 4.14 µs | 4.85 µs | 225.6 k | 6.7 KiB | 104 |
| Evaluate/chain_50 | 1.52 µs | 0.4% | 1.52 µs | 1.51 µs | 1.53 µs | 657.0 k | 0 B | 0 |
| Evaluate/chain_700 | 20.90 µs | 0.1% | 20.90 µs | 20.86 µs | 20.93 µs | 47.9 k | 0 B | 0 |
| Evaluate/not_nested_64 | 408.9 ns | 5.3% | 406.6 ns | 385.9 ns | 434.4 ns | 2.45 M | 0 B | 0 |
| EvaluateParallel/number | 4.1 ns | 0.8% | 4.1 ns | 4.0 ns | 4.1 ns | 245.68 M | 0 B | 0 |
| EvaluateParallel/string | 7.1 ns | 23.3% | 7.9 ns | 4.1 ns | 8.0 ns | 140.55 M | 0 B | 0 |
| EvaluateParallel/boolean | 3.9 ns | 0.3% | 3.9 ns | 3.9 ns | 3.9 ns | 256.55 M | 0 B | 0 |
| EvaluateParallel/and | 8.7 ns | 4.5% | 8.6 ns | 8.4 ns | 9.4 ns | 114.48 M | 0 B | 0 |
| EvaluateParallel/short_circuit_or | 4.9 ns | 1.1% | 4.9 ns | 4.8 ns | 5.0 ns | 204.27 M | 0 B | 0 |
| EvaluateParallel/nested | 17.6 ns | 12.1% | 18.4 ns | 13.9 ns | 19.1 ns | 56.77 M | 0 B | 0 |
| EvaluateParallel/deep_path | 12.0 ns | 10.0% | 12.4 ns | 9.9 ns | 12.8 ns | 83.57 M | 0 B | 0 |
| EvaluateParallel/in_one_of_numbers | 7.8 ns | 23.1% | 8.9 ns | 5.8 ns | 9.2 ns | 128.90 M | 0 B | 0 |
| EvaluateParallel/in_one_of_strings | 8.1 ns | 17.1% | 8.6 ns | 5.7 ns | 9.1 ns | 123.16 M | 0 B | 0 |
| EvaluateParallel/in_one_of_100 | 9.2 ns | 5.6% | 9.2 ns | 8.7 ns | 10.0 ns | 108.26 M | 0 B | 0 |
| EvaluateParallel/in_all_of_numbers | 43.9 ns | 7.9% | 42.6 ns | 41.4 ns | 50.0 ns | 22.76 M | 48 B | 4 |
| EvaluateParallel/in_all_of_strings | 57.2 ns | 1.1% | 57.0 ns | 56.4 ns | 58.0 ns | 17.49 M | 96 B | 4 |
| EvaluateParallel/in_all_of_100 | 2.34 µs | 4.2% | 2.30 µs | 2.28 µs | 2.52 µs | 427.1 k | 6.7 KiB | 104 |
| EvaluateParallel/chain_50 | 222.3 ns | 4.9% | 225.0 ns | 203.4 ns | 230.1 ns | 4.50 M | 0 B | 0 |
| EvaluateParallel/chain_700 | 3.13 µs | 2.4% | 3.10 µs | 3.09 µs | 3.26 µs | 319.6 k | 0 B | 0 |
| EvaluateParallel/not_nested_64 | 27.9 ns | 0.7% | 27.8 ns | 27.7 ns | 28.1 ns | 35.84 M | 0 B | 0 |
| EvaluateError/unknown_identifier | 150.9 ns | 4.0% | 149.3 ns | 145.1 ns | 159.5 ns | 6.63 M | 96 B | 3 |
| EvaluateError/type_mismatch | 229.0 ns | 1.0% | 229.1 ns | 226.6 ns | 232.4 ns | 4.37 M | 144 B | 4 |
| EvaluateError/not_an_object | 291.8 ns | 0.7% | 291.0 ns | 289.6 ns | 294.1 ns | 3.43 M | 144 B | 4 |
| EvaluateError/list_element_mismatch | 361.0 ns | 0.7% | 360.7 ns | 357.9 ns | 364.6 ns | 2.77 M | 216 B | 8 |
| Engine_Evaluate/one_rule | 125.3 ns | 1.5% | 124.5 ns | 124.2 ns | 128.6 ns | 7.98 M | 64 B | 2 |
| Engine_Evaluate/rules_10 | 808.9 ns | 0.6% | 810.7 ns | 800.5 ns | 812.2 ns | 1.24 M | 576 B | 11 |
| Engine_Evaluate/segment | 291.4 ns | 1.2% | 291.5 ns | 287.4 ns | 296.2 ns | 3.43 M | 368 B | 5 |
| Engine_Evaluate/shared_segment | 719.4 ns | 1.1% | 720.0 ns | 709.4 ns | 729.3 ns | 1.39 M | 592 B | 9 |
| Engine_Evaluate/unused_segments_20 | 1.29 µs | 1.3% | 1.29 µs | 1.28 µs | 1.32 µs | 772.3 k | 2.0 KiB | 26 |
| Engine_Evaluate/rollout | 248.4 ns | 0.7% | 248.3 ns | 246.5 ns | 250.5 ns | 4.03 M | 96 B | 3 |
| Engine_Evaluate/uncached | 7.41 µs | 0.3% | 7.40 µs | 7.39 µs | 7.45 µs | 135.0 k | 7.1 KiB | 118 |
| Engine_Evaluate/invalid_rule | 5.43 µs | 0.8% | 5.45 µs | 5.38 µs | 5.48 µs | 184.1 k | 6.1 KiB | 105 |
| Engine_EvaluateParallel/one_rule | 40.3 ns | 0.8% | 40.4 ns | 39.8 ns | 40.7 ns | 24.80 M | 64 B | 2 |
| Engine_EvaluateParallel/rules_10 | 273.4 ns | 0.6% | 272.9 ns | 271.2 ns | 275.5 ns | 3.66 M | 576 B | 11 |
| Engine_EvaluateParallel/segment | 124.5 ns | 0.9% | 124.5 ns | 122.8 ns | 125.8 ns | 8.03 M | 368 B | 5 |
| Engine_EvaluateParallel/shared_segment | 246.8 ns | 0.6% | 246.4 ns | 244.9 ns | 248.2 ns | 4.05 M | 592 B | 9 |
| Engine_EvaluateParallel/unused_segments_20 | 672.5 ns | 1.3% | 674.7 ns | 662.3 ns | 682.5 ns | 1.49 M | 2.0 KiB | 26 |
| Engine_EvaluateParallel/rollout | 67.7 ns | 0.5% | 67.9 ns | 67.2 ns | 67.9 ns | 14.78 M | 96 B | 3 |
| Engine_EvaluateParallel/uncached | 5.55 µs | 1.1% | 5.55 µs | 5.47 µs | 5.64 µs | 180.0 k | 7.1 KiB | 118 |
| Engine_EvaluateParallel/invalid_rule | 2.73 µs | 2.7% | 2.70 µs | 2.67 µs | 2.84 µs | 366.4 k | 6.1 KiB | 105 |

## Compile vs evaluate

A rule is compiled once and evaluated many times. *Compile ÷ evaluate* is how many evaluations one compile costs; below 1 means evaluating is slower than compiling, which points to a problem in the evaluator.

| Case | Compile | Evaluate | Evaluate (parallel) | Compile ÷ evaluate |
|---|--:|--:|--:|--:|
| number | 2.55 µs | 34.1 ns | 4.1 ns | 74.7× |
| string | 2.79 µs | 33.8 ns | 7.1 ns | 82.4× |
| boolean | 3.17 µs | 33.2 ns | 3.9 ns | 95.6× |
| and | 6.06 µs | 68.4 ns | 8.7 ns | 88.5× |
| short_circuit_or | 6.29 µs | 35.6 ns | 4.9 ns | 176.7× |
| nested | 15.12 µs | 100.2 ns | 17.6 ns | 150.9× |
| deep_path | 4.37 µs | 70.3 ns | 12.0 ns | 62.2× |
| in_one_of_numbers | 7.64 µs | 41.6 ns | 7.8 ns | 183.8× |
| in_one_of_strings | 7.38 µs | 41.4 ns | 8.1 ns | 178.3× |
| in_one_of_100 | 89.51 µs | 41.7 ns | 9.2 ns | 2145.2× |
| in_all_of_numbers | 6.88 µs | 158.1 ns | 43.9 ns | 43.5× |
| in_all_of_strings | 6.41 µs | 158.5 ns | 57.2 ns | 40.5× |
| in_all_of_100 | 79.79 µs | 4.43 µs | 2.34 µs | 18.0× |
| chain_50 | 110.42 µs | 1.52 µs | 222.3 ns | 72.6× |
| chain_700 | 1.39 ms | 20.90 µs | 3.13 µs | 66.6× |
| not_nested_64 | 78.98 µs | 408.9 ns | 27.9 ns | 193.1× |

## Slowest benchmarks

| Benchmark | Time/op | B/op | Allocs/op |
|---|--:|--:|--:|
| Compile/chain_700 | 1.39 ms | 986.3 KiB | 11262 |
| Compile/chain_50 | 110.42 µs | 70.0 KiB | 853 |
| Compile/in_one_of_100 | 89.51 µs | 61.9 KiB | 588 |
| Compile/in_all_of_100 | 79.79 µs | 58.4 KiB | 584 |
| Compile/not_nested_64 | 78.98 µs | 83.5 KiB | 1341 |

## Comparing runs

Every run keeps its unmodified output in `raw.txt`. To compare two runs, for example before and after a change:

```sh
go run golang.org/x/perf/cmd/benchstat@latest old/raw.txt new/raw.txt
```
