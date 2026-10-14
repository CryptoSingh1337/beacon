package rules

import "testing"

func riderData() map[string]any {
	return map[string]any{
		"Rider": map[string]any{
			"age":    40,
			"rating": 4.5,
			"trips":  int64(120),
			"score":  float32(-2.5),
			"city":   "Bangalore",
			"gender": "MALE",
			"note":   `Bangalore "Central"`,
			"phone":  nil,
			"address": map[string]any{
				"city":    "Bangalore",
				"pincode": "560001",
			},
		},
	}
}

func TestCompiledRule_Evaluate(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		want       bool
	}{
		// numeric operators
		{"gt true", `Rider.age > 30`, true},
		{"gt false", `Rider.age > 40`, false},
		{"lt true", `Rider.age < 50`, true},
		{"lt false", `Rider.age < 40`, false},
		{"gte equal", `Rider.age >= 40`, true},
		{"gte false", `Rider.age >= 41`, false},
		{"lte equal", `Rider.age <= 40`, true},
		{"lte false", `Rider.age <= 39`, false},
		{"eq true", `Rider.age == 40`, true},
		{"eq false", `Rider.age == 41`, false},
		{"eq int vs decimal constant", `Rider.age == 40.0`, true},
		{"float64 value", `Rider.rating > 4.25`, true},
		{"float64 eq", `Rider.rating == 4.5`, true},
		{"int64 value", `Rider.trips >= 120`, true},
		{"float32 value", `Rider.score == -2.5`, true},
		{"negative constant", `Rider.age > -1`, true},

		// string comparison
		{"string eq true", `Rider.city == "Bangalore"`, true},
		{"string eq false", `Rider.city == "Delhi"`, false},
		{"string eq case-sensitive", `Rider.city == "BANGALORE"`, false},
		{"string empty", `Rider.city == ""`, false},
		{"string escaped quotes", `Rider.note == "Bangalore \"Central\""`, true},
		{"nested identifier", `Rider.address.city == "Bangalore"`, true},
		{"numeric-looking string", `Rider.address.pincode == "560001"`, true},

		// and
		{"and true", `Rider.age == 40 and Rider.city == "Bangalore"`, true},
		{"and first false", `Rider.age == 20 and Rider.city == "Bangalore"`, false},
		{"and last false", `Rider.age == 40 and Rider.city == "Delhi"`, false},
		{"and three", `Rider.age == 40 and Rider.city == "Bangalore" and Rider.gender == "MALE"`, true},

		// or
		{"or first true", `Rider.age == 40 or Rider.city == "Delhi"`, true},
		{"or last true", `Rider.age == 20 or Rider.city == "Bangalore"`, true},
		{"or both false", `Rider.age == 20 or Rider.city == "Delhi"`, false},
		{"or three", `Rider.age == 20 or Rider.city == "Delhi" or Rider.gender == "MALE"`, true},

		// not
		{"not true", `not(Rider.age > 60)`, true},
		{"not false", `not(Rider.age > 30)`, false},
		{"double not", `not(not(Rider.city == "Bangalore"))`, true},
		{"not over or", `not(Rider.age == 20 or Rider.city == "Delhi")`, true},

		// precedence and grouping
		{"and binds tighter than or", `Rider.age == 20 and Rider.city == "Delhi" or Rider.gender == "MALE"`, true},
		{"and binds tighter than or (right)", `Rider.gender == "MALE" or Rider.age == 20 and Rider.city == "Delhi"`, true},
		{"parentheses override precedence", `Rider.age == 20 and (Rider.city == "Delhi" or Rider.gender == "MALE")`, false},
		{"parentheses", `(Rider.age == 40)`, true},
		{"nested parentheses", `((Rider.age == 40) and (Rider.city == "Bangalore"))`, true},
		{"combined", `Rider.age == 40 and Rider.city == "Bangalore" and not(Rider.age > 60)`, true},

		// short-circuit: the unresolvable right-hand side is never evaluated
		{"and short-circuit skips missing", `Rider.age == 20 and Rider.missing > 1`, false},
		{"or short-circuit skips missing", `Rider.age == 40 or Rider.missing > 1`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule, err := Compile(tt.expression)
			if err != nil {
				t.Fatalf("Compile(%q): unexpected error: %v", tt.expression, err)
			}
			got, err := rule.Evaluate(riderData())
			if err != nil {
				t.Fatalf("Evaluate(%q): unexpected error: %v", tt.expression, err)
			}
			if got != tt.want {
				t.Fatalf("Evaluate(%q) = %v, want %v", tt.expression, got, tt.want)
			}
		})
	}
}

func TestCompiledRule_Evaluate_Error(t *testing.T) {
	tests := []struct {
		name       string
		expression string
	}{
		{"unknown identifier", `Rider.missing > 1`},
		{"unknown root", `Driver.age > 1`},
		{"path through non-object", `Rider.age.value > 1`},
		{"path through nil", `Rider.phone.number == "1"`},
		{"number operator on string", `Rider.city > 1`},
		{"number operator on nil", `Rider.phone == 1`},
		{"number operator on object", `Rider.address > 1`},
		{"string comparison on number", `Rider.age == "40"`},
		{"string comparison on nil", `Rider.phone == "123"`},
		{"string comparison on object", `Rider.address == "Bangalore"`},
		{"error inside not", `not(Rider.missing > 1)`},
		{"error inside parentheses", `(Rider.missing > 1)`},
		{"error on and right side", `Rider.age == 40 and Rider.missing > 1`},
		{"error on or left side", `Rider.missing > 1 or Rider.age == 40`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule, err := Compile(tt.expression)
			if err != nil {
				t.Fatalf("Compile(%q): unexpected error: %v", tt.expression, err)
			}
			got, err := rule.Evaluate(riderData())
			if err == nil {
				t.Fatalf("Evaluate(%q) = %v, expected error", tt.expression, got)
			}
			if got {
				t.Fatalf("Evaluate(%q) = true alongside error %v, want false", tt.expression, err)
			}
		})
	}
}

func TestCompiledRule_Evaluate_NilData(t *testing.T) {
	rule, err := Compile(`Rider.age > 1`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rule.Evaluate(nil); err == nil {
		t.Fatal("Evaluate(nil): expected error, got nil")
	}
}

func TestCompiledRule_Evaluate_Reusable(t *testing.T) {
	rule, err := Compile(`Rider.age >= 18`)
	if err != nil {
		t.Fatal(err)
	}
	for age, want := range map[int]bool{10: false, 18: true, 40: true} {
		got, err := rule.Evaluate(map[string]any{"Rider": map[string]any{"age": age}})
		if err != nil {
			t.Fatalf("age %d: unexpected error: %v", age, err)
		}
		if got != want {
			t.Fatalf("age %d: got %v, want %v", age, got, want)
		}
	}
}
