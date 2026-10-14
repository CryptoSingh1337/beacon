package rules

import (
	"reflect"
	"testing"
)

func TestResolve(t *testing.T) {
	city := map[string]any{
		"pincode": "110092",
		"name":    "Bangalore",
	}
	data := map[string]any{
		"Rider": map[string]any{
			"age":     20,
			"city":    city,
			"phone":   nil,
			"tags":    []string{"new"},
			"manager": nil,
		},
		"active": true,
	}

	tests := []struct {
		path string
		want any
	}{
		{"active", true},
		{"Rider.age", 20},
		{"Rider.city.name", "Bangalore"},
		{"Rider.city.pincode", "110092"},
		{"Rider.city", city},
		{"Rider.phone", nil},
		{"Rider.tags", []string{"new"}},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got, err := Resolve(data, tt.path)
			if err != nil {
				t.Fatalf("Resolve(%q): unexpected error: %v", tt.path, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Resolve(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestResolve_Error(t *testing.T) {
	data := map[string]any{
		"Rider": map[string]any{
			"age":     20,
			"city":    map[string]any{"name": "Bangalore"},
			"manager": nil,
		},
	}

	invalid := []string{
		``,
		`Driver`,
		`Driver.age`,
		`Rider.gender`,
		`Rider.city.pincode`,
		`Rider.age.value`,     // age is not an object
		`Rider.manager.name`,  // manager is nil
		`Rider.city.name.len`, // name is a string
		`rider.age`,           // lookup is case-sensitive
	}
	for _, path := range invalid {
		t.Run(path, func(t *testing.T) {
			if got, err := Resolve(data, path); err == nil {
				t.Fatalf("Resolve(%q) = %v, expected error", path, got)
			}
		})
	}
}

func TestResolve_NilData(t *testing.T) {
	if _, err := Resolve(nil, "Rider.age"); err == nil {
		t.Fatal("Resolve(nil, \"Rider.age\"): expected error, got nil")
	}
}

func TestToFloat64(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  float64
	}{
		{"int", 20, 20},
		{"negative int", -5, -5},
		{"int32", int32(20), 20},
		{"int64", int64(20), 20},
		{"float32", float32(20.5), 20.5},
		{"float64", 20.5, 20.5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := toFloat64(tt.value)
			if err != nil {
				t.Fatalf("toFloat64(%v): unexpected error: %v", tt.value, err)
			}
			if got != tt.want {
				t.Fatalf("toFloat64(%v) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}

func TestToFloat64_Error(t *testing.T) {
	invalid := map[string]any{
		"string": "20",
		"bool":   true,
		"nil":    nil,
		"uint":   uint(20),
		"map":    map[string]any{},
	}
	for name, value := range invalid {
		t.Run(name, func(t *testing.T) {
			if got, err := toFloat64(value); err == nil {
				t.Fatalf("toFloat64(%v) = %v, expected error", value, got)
			}
		})
	}
}
