package main

import (
	"bufio"
	"bytes"
	"cmp"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	unitNs     = "ns/op"
	unitBytes  = "B/op"
	unitAllocs = "allocs/op"
)

type benchmark struct {
	pkg     string
	name    string
	procs   int
	samples map[string][]float64
}

type environment struct {
	goos, goarch, cpu, goVersion, commit string
}

func main() {
	count := flag.Int("count", 5, "number of times to run each benchmark")
	benchtime := flag.String("benchtime", "1s", "run time per benchmark, passed to go test")
	bench := flag.String("bench", ".", "benchmark name regexp, passed to go test")
	pkgs := flag.String("pkg", "./...", "packages to benchmark")
	out := flag.String("out", "bench-results", "directory the report is written to")
	latest := flag.String("latest", filepath.Join("benchmark", "report.md"), "path the report is also copied to, empty to skip")
	flag.Parse()

	dir := filepath.Join(*out, time.Now().Format("20060102-150405"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}

	args := []string{
		"test", "-run", "^$", "-bench", *bench, "-benchmem",
		"-count", strconv.Itoa(*count), "-benchtime", *benchtime, *pkgs,
	}
	log.Printf("go %s", strings.Join(args, " "))

	var raw bytes.Buffer
	cmd := exec.Command("go", args...)
	cmd.Stdout = io.MultiWriter(os.Stdout, &raw)
	cmd.Stderr = io.MultiWriter(os.Stderr, &raw)
	runErr := cmd.Run()

	rawPath := filepath.Join(dir, "raw.txt")
	if err := os.WriteFile(rawPath, raw.Bytes(), 0o644); err != nil {
		log.Fatal(err)
	}
	if runErr != nil {
		log.Fatalf("benchmarks failed: %v (output in %s)", runErr, rawPath)
	}

	benchmarks, env := parse(&raw)
	if len(benchmarks) == 0 {
		log.Fatalf("no benchmark results found (output in %s)", rawPath)
	}
	env.goVersion = command("go", "env", "GOVERSION")
	env.commit = command("git", "rev-parse", "--short", "HEAD")

	report := render(benchmarks, env, *count, *benchtime)
	reportPath := filepath.Join(dir, "report.md")
	if err := os.WriteFile(reportPath, []byte(report), 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %s and %s", reportPath, rawPath)

	if *latest == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(*latest), 0o755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*latest, []byte(report), 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("copied %s to %s", reportPath, *latest)
}

var procsSuffix = regexp.MustCompile(`-(\d+)$`)

func parse(r io.Reader) ([]*benchmark, environment) {
	var env environment
	var pkg string
	byKey := map[string]*benchmark{}
	var order []*benchmark

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if key, value, ok := strings.Cut(line, ": "); ok {
			switch key {
			case "goos":
				env.goos = value
			case "goarch":
				env.goarch = value
			case "cpu":
				env.cpu = value
			case "pkg":
				pkg = value
			}
			continue
		}
		if !strings.HasPrefix(line, "Benchmark") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 4 || len(fields)%2 != 0 {
			continue
		}
		name, procs := fields[0], 1
		if m := procsSuffix.FindStringSubmatch(name); m != nil {
			procs, _ = strconv.Atoi(m[1])
			name = strings.TrimSuffix(name, "-"+m[1])
		}
		name = strings.TrimPrefix(name, "Benchmark")

		key := pkg + "\x00" + name
		b, ok := byKey[key]
		if !ok {
			b = &benchmark{pkg: pkg, name: name, procs: procs, samples: map[string][]float64{}}
			byKey[key] = b
			order = append(order, b)
		}
		for i := 2; i+1 < len(fields); i += 2 {
			value, err := strconv.ParseFloat(fields[i], 64)
			if err != nil {
				continue
			}
			b.samples[fields[i+1]] = append(b.samples[fields[i+1]], value)
		}
	}
	return order, env
}

type stats struct {
	n                          int
	mean, median, min, max, cv float64
}

func summarize(values []float64) stats {
	if len(values) == 0 {
		return stats{}
	}
	sorted := slices.Sorted(slices.Values(values))
	var sum float64
	for _, v := range sorted {
		sum += v
	}
	mean := sum / float64(len(sorted))

	var variance float64
	for _, v := range sorted {
		variance += (v - mean) * (v - mean)
	}
	var cv float64
	if len(sorted) > 1 && mean != 0 {
		cv = math.Sqrt(variance/float64(len(sorted)-1)) / mean * 100
	}

	median := sorted[len(sorted)/2]
	if len(sorted)%2 == 0 {
		median = (sorted[len(sorted)/2-1] + sorted[len(sorted)/2]) / 2
	}
	return stats{n: len(sorted), mean: mean, median: median, min: sorted[0], max: sorted[len(sorted)-1], cv: cv}
}

func render(benchmarks []*benchmark, env environment, count int, benchtime string) string {
	var sb strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&sb, format, args...) }

	w("# Evaluation engine benchmark report\n\n")
	w("| | |\n|---|---|\n")
	w("| Date | %s |\n", time.Now().Format(time.RFC3339))
	w("| Commit | %s |\n", orUnknown(env.commit))
	w("| Go | %s |\n", orUnknown(env.goVersion))
	w("| OS/Arch | %s/%s |\n", orUnknown(env.goos), orUnknown(env.goarch))
	w("| CPU | %s |\n", orUnknown(env.cpu))
	w("| GOMAXPROCS | %d |\n", benchmarks[0].procs)
	w("| Runs per benchmark | %d × %s |\n\n", count, benchtime)

	w("Times are the mean across runs. ± is the coefficient of variation; above 5%% the numbers are noisy, ")
	w("so close other programs and run again with a higher `-count`. ")
	w("Throughput is 1s ÷ mean time, so parallel benchmarks show the throughput of all %d threads together.\n\n",
		benchmarks[0].procs)

	byPkg := map[string][]*benchmark{}
	var pkgs []string
	for _, b := range benchmarks {
		if _, ok := byPkg[b.pkg]; !ok {
			pkgs = append(pkgs, b.pkg)
		}
		byPkg[b.pkg] = append(byPkg[b.pkg], b)
	}

	for _, pkg := range pkgs {
		w("## `%s`\n\n", pkg)
		w("| Benchmark | Time/op | ± | Median | Min | Max | Ops/s | B/op | Allocs/op |\n")
		w("|---|--:|--:|--:|--:|--:|--:|--:|--:|\n")
		for _, b := range byPkg[pkg] {
			t := summarize(b.samples[unitNs])
			w("| %s | %s | %.1f%% | %s | %s | %s | %s | %s | %s |\n",
				b.name, duration(t.mean), t.cv, duration(t.median), duration(t.min), duration(t.max),
				throughput(t.mean), bytesOrDash(b.samples[unitBytes]), countOrDash(b.samples[unitAllocs]))
		}
		w("\n")
	}

	renderComparison(w, benchmarks)
	renderSlowest(w, benchmarks)

	w("## Comparing runs\n\n")
	w("Every run keeps its unmodified output in `raw.txt`. To compare two runs, for example before and after a change:\n\n")
	w("```sh\ngo run golang.org/x/perf/cmd/benchstat@latest old/raw.txt new/raw.txt\n```\n")
	return sb.String()
}

func renderComparison(w func(string, ...any), benchmarks []*benchmark) {
	find := func(name string) *benchmark {
		for _, b := range benchmarks {
			if b.name == name {
				return b
			}
		}
		return nil
	}

	type row struct {
		name                               string
		compile, evaluate, parallel, ratio float64
	}
	var rows []row
	for _, b := range benchmarks {
		c, ok := strings.CutPrefix(b.name, "Compile/")
		if !ok {
			continue
		}
		e := find("Evaluate/" + c)
		if e == nil {
			continue
		}
		r := row{
			name:     c,
			compile:  summarize(b.samples[unitNs]).mean,
			evaluate: summarize(e.samples[unitNs]).mean,
		}
		if p := find("EvaluateParallel/" + c); p != nil {
			r.parallel = summarize(p.samples[unitNs]).mean
		}
		r.ratio = r.compile / r.evaluate
		rows = append(rows, r)
	}
	if len(rows) == 0 {
		return
	}

	w("## Compile vs evaluate\n\n")
	w("A rule is compiled once and evaluated many times. *Compile ÷ evaluate* is how many evaluations one compile costs; ")
	w("below 1 means evaluating is slower than compiling, which points to a problem in the evaluator.\n\n")
	w("| Case | Compile | Evaluate | Evaluate (parallel) | Compile ÷ evaluate |\n")
	w("|---|--:|--:|--:|--:|\n")
	for _, r := range rows {
		parallel := "–"
		if r.parallel > 0 {
			parallel = duration(r.parallel)
		}
		flag := ""
		if r.ratio < 1 {
			flag = " ⚠"
		}
		w("| %s | %s | %s | %s | %.1f×%s |\n", r.name, duration(r.compile), duration(r.evaluate), parallel, r.ratio, flag)
	}
	w("\n")
}

func renderSlowest(w func(string, ...any), benchmarks []*benchmark) {
	sorted := slices.Clone(benchmarks)
	slices.SortFunc(sorted, func(a, b *benchmark) int {
		return cmp.Compare(summarize(b.samples[unitNs]).mean, summarize(a.samples[unitNs]).mean)
	})
	sorted = sorted[:min(5, len(sorted))]

	w("## Slowest benchmarks\n\n")
	w("| Benchmark | Time/op | B/op | Allocs/op |\n|---|--:|--:|--:|\n")
	for _, b := range sorted {
		w("| %s | %s | %s | %s |\n", b.name, duration(summarize(b.samples[unitNs]).mean),
			bytesOrDash(b.samples[unitBytes]), countOrDash(b.samples[unitAllocs]))
	}
	w("\n")
}

func duration(ns float64) string {
	switch {
	case ns >= 1e9:
		return fmt.Sprintf("%.2f s", ns/1e9)
	case ns >= 1e6:
		return fmt.Sprintf("%.2f ms", ns/1e6)
	case ns >= 1e3:
		return fmt.Sprintf("%.2f µs", ns/1e3)
	default:
		return fmt.Sprintf("%.1f ns", ns)
	}
}

func throughput(ns float64) string {
	if ns == 0 {
		return "–"
	}
	ops := 1e9 / ns
	switch {
	case ops >= 1e6:
		return fmt.Sprintf("%.2f M", ops/1e6)
	case ops >= 1e3:
		return fmt.Sprintf("%.1f k", ops/1e3)
	default:
		return fmt.Sprintf("%.0f", ops)
	}
}

func bytesOrDash(values []float64) string {
	if len(values) == 0 {
		return "–"
	}
	b := summarize(values).mean
	switch {
	case b >= 1<<20:
		return fmt.Sprintf("%.1f MiB", b/(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.1f KiB", b/(1<<10))
	default:
		return fmt.Sprintf("%.0f B", b)
	}
}

func countOrDash(values []float64) string {
	if len(values) == 0 {
		return "–"
	}
	return fmt.Sprintf("%.0f", summarize(values).mean)
}

func command(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func orUnknown(s string) string {
	if s == "" {
		return "unknown"
	}
	return s
}
