package main

import (
	"math"
	"testing"
)

func TestSimpsonIntegratesSine(t *testing.T) {
	f, err := compile("sin(x)")
	if err != nil {
		t.Fatal(err)
	}
	got, err := integrate(f, 0, math.Pi, 1000, "simpson")
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-2) > 1e-9 {
		t.Fatalf("integral of sin over [0, pi] = %v, want 2", got)
	}
}

func TestTrapezoidIntegratesLine(t *testing.T) {
	f, _ := compile("x")
	got, err := integrate(f, 0, 2, 100, "trapezoid")
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-2) > 1e-12 {
		t.Fatalf("integral of x over [0, 2] = %v, want 2", got)
	}
}

func TestSimpsonExactForCubic(t *testing.T) {
	f, _ := compile("x^3")
	got, err := integrate(f, 0, 1, 10, "simpson")
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-0.25) > 1e-12 {
		t.Fatalf("integral of x^3 over [0, 1] = %v, want 0.25", got)
	}
}

func TestIntegrateRejectsUndefinedFunction(t *testing.T) {
	f, _ := compile("log(x)")
	if _, err := integrate(f, 0, 1, 100, "simpson"); err == nil {
		t.Fatal("integrating log(x) from 0 should fail")
	}
}

func TestCompileRejectsInvalidExpressions(t *testing.T) {
	for _, expr := range []string{"", "x +", "foo(x)", "(x"} {
		if _, err := compile(expr); err == nil {
			t.Errorf("compile(%q) should have failed", expr)
		}
	}
}
