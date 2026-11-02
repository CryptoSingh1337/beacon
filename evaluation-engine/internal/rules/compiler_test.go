package rules

import (
	"errors"
	"strings"
	"testing"
)

func TestCompile_ValidExpression(t *testing.T) {
	valid := []string{
		`Rider.age > 20`,
		`Rider.city == "BANGALORE"`,
		`Rider.city == "Bangalore \"Central\""`,
		`Rider.age >= 18`,
		`Rider.age <= 60`,
		`Rider.age > 20 and Rider.age < 60`,
		`Rider.age > 20 or Rider.age < 18`,
		`not(Rider.gender == "MALE")`,
		`(Rider.age > 20)`,
		`(Rider.age > 20 or Rider.age < 18) and Rider.active == true`,
		`Rider.city == "BANGALORE" and Rider.age > 20 and not(Rider.gender == "MALE")`,
		`Rider.age > 20 and Rider.age < 60 and Rider.gender == "MALE"`,
		`not(not(Rider.active == true))`,
		`Rider.active == false`,
		`Rider.active == "true"`,
		`Rider.age > 20.5`,
		`Rider.address.city == "BANGALORE"`,
		`Rider.age > -20`,
	}
	for _, expression := range valid {
		t.Run(expression, func(t *testing.T) {
			rule, err := Compile(expression)
			if err != nil {
				t.Fatalf("Compile(%q): unexpected error: %v", expression, err)
			}
			if rule == nil || rule.tree == nil {
				t.Fatalf("Compile(%q): expected a compiled rule, got nil", expression)
			}
		})
	}
}

func TestCompile_InvalidExpression(t *testing.T) {
	invalid := []string{
		``,
		`not Rider.active == true`,
		`Rider.age >`,
		`== 20`,
		`Rider.age >< 20`,
		`Rider.age => 20`,
		`Rider.age = 20`,
		`Rider.age != 20`,
		`Rider.age > 20 and`,
		`and Rider.age > 20`,
		`Rider.age > 20 or or Rider.age < 18`,
		`(Rider.age > 20`,
		`Rider.age > 20)`,
		`()`,
		`not`,
		`Rider.age > 20 Rider.city == "BANGALORE"`,
		`Rider.age > 20 > 10`,
		`Rider.city == BANGALORE`,
		`Rider.city > BANGALORE`,
		`Rider.active > true`,
		`Rider.active == True`,
		`true == Rider.active`,
		`Rider.true == true`,
		`in.city == "BANGALORE"`,
	}
	for _, expression := range invalid {
		t.Run(expression, func(t *testing.T) {
			_, err := Compile(expression)
			if err == nil {
				t.Fatalf("Compile(%q): expected error, got nil", expression)
			}
			if !errors.Is(err, ErrSyntax) {
				t.Fatalf("Compile(%q): error %v does not wrap ErrSyntax", expression, err)
			}
		})
	}
}

func TestCompile_ReservedWordInPath(t *testing.T) {
	_, err := Compile(`Rider.age > 20 and Rider.true == true`)
	if !errors.Is(err, ErrSyntax) || !strings.Contains(err.Error(), "line 1:19 Rider.true uses a reserved word") {
		t.Fatalf("err = %v, want ErrSyntax naming Rider.true", err)
	}
}

func TestCompile_Limits(t *testing.T) {
	nested := func(open string, depth int) string {
		return strings.Repeat(open, depth) + `Rider.age > 20` + strings.Repeat(")", depth)
	}
	stringOfLength := func(length int) string {
		prefix := `Rider.name == "`
		return prefix + strings.Repeat("a", length-len(prefix)-1) + `"`
	}
	tests := []struct {
		name       string
		expression string
		wantErr    string
	}{
		{"nesting at the limit", nested("(", maxNestingDepth), ""},
		{"nesting past the limit", nested("(", maxNestingDepth+1), "parentheses nest deeper"},
		{"not nesting past the limit", nested("not(", maxNestingDepth+1), "parentheses nest deeper"},
		{"parentheses inside a string", `Rider.name == "` + strings.Repeat("(", maxNestingDepth+1) + `"`, ""},
		{"length at the limit", stringOfLength(maxExpressionLength), ""},
		{"length past the limit", stringOfLength(maxExpressionLength + 1), "longer than"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Compile(tt.expression)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if !errors.Is(err, ErrSyntax) || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want ErrSyntax containing %q", err, tt.wantErr)
			}
		})
	}
}
