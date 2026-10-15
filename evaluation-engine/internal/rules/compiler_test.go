package rules

import (
	"errors"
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
		`(Rider.age > 20 or Rider.age < 18) and Rider.active == "true"`,
		`Rider.city == "BANGALORE" and Rider.age > 20 and not(Rider.gender == "MALE")`,
		`Rider.age > 20 and Rider.age < 60 and Rider.gender == "MALE"`,
		`not(not(Rider.active == "true"))`,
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
		`not Rider.active == "true"`,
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
