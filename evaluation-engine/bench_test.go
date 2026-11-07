package evalengine

import (
	"fmt"
	"strings"
	"testing"
)

type benchCase struct {
	name       string
	expression string
	data       map[string]any
}

func benchData() map[string]any {
	return map[string]any{
		"Rider": map[string]any{
			"age":    40,
			"city":   "BANGALORE",
			"gender": "FEMALE",
			"active": true,
			"rating": 4.8,
			"slots":  []int{9, 18, 21},
			"tags":   []string{"new", "vip", "beta"},
			"zones":  zoneNames(100),
			"address": map[string]any{
				"city": "BANGALORE",
				"geo": map[string]any{
					"zone": map[string]any{"code": "SOUTH"},
				},
			},
		},
	}
}

func longChain(n int) string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = fmt.Sprintf("Rider.age > %d", i-n)
	}
	return strings.Join(parts, " and ")
}

func largeList(n int) string {
	values := make([]string, n)
	for i := range values {
		values[i] = fmt.Sprintf("%q", fmt.Sprintf("CITY%d", i))
	}
	values[n-1] = `"BANGALORE"`
	return "Rider.city in one of [" + strings.Join(values, ", ") + "]"
}

func zoneNames(n int) []string {
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf("ZONE%d", i)
	}
	return names
}

func largeAllOfList(n int) string {
	values := make([]string, n)
	for i, name := range zoneNames(n) {
		values[i] = fmt.Sprintf("%q", name)
	}
	return "Rider.zones in all of [" + strings.Join(values, ", ") + "]"
}

func benchCases() []benchCase {
	data := benchData()
	return []benchCase{
		{"number", `Rider.age > 20`, data},
		{"string", `Rider.city == "BANGALORE"`, data},
		{"and", `Rider.city == "BANGALORE" and Rider.age > 20`, data},
		{"short_circuit_or", `Rider.age > 20 or Rider.city == "DELHI"`, data},
		{"nested", `(Rider.age > 20 or Rider.age < 18) and Rider.active == true and not(Rider.gender == "MALE")`, data},
		{"deep_path", `Rider.address.geo.zone.code == "SOUTH"`, data},
		{"in_one_of_numbers", `Rider.age in one of [18, 21, 30, 40]`, data},
		{"in_one_of_strings", `Rider.city in one of ["DELHI", "MUMBAI", "BANGALORE"]`, data},
		{"in_one_of_100", largeList(100), data},
		{"in_all_of_numbers", `Rider.slots in all of [9, 18]`, data},
		{"in_all_of_strings", `Rider.tags in all of ["vip", "new"]`, data},
		{"in_all_of_100", largeAllOfList(100), data},
		{"chain_50", longChain(50), data},
	}
}

func BenchmarkCompile(b *testing.B) {
	for _, bc := range benchCases() {
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := compile(bc.expression); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkCompileSyntaxError(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := compile(`Rider.age > 20 and`); err == nil {
			b.Fatal("expected a syntax error")
		}
	}
}

func BenchmarkEvaluate(b *testing.B) {
	for _, bc := range benchCases() {
		rule, err := compile(bc.expression)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := rule.evaluate(bc.data, nil); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkEvaluateParallel(b *testing.B) {
	for _, bc := range benchCases() {
		rule, err := compile(bc.expression)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					if _, err := rule.evaluate(bc.data, nil); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}

func BenchmarkEvaluateError(b *testing.B) {
	tests := []struct {
		name       string
		expression string
	}{
		{"unknown_identifier", `Rider.missing > 20`},
		{"type_mismatch", `Rider.city > 20`},
	}
	data := benchData()
	for _, tt := range tests {
		rule, err := compile(tt.expression)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := rule.evaluate(data, nil); err == nil {
					b.Fatal("expected an evaluation error")
				}
			}
		})
	}
}
