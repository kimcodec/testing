package main

import (
	"math"
	"strings"
	"testing"
)

func floatEquals(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestNewMoneyToFloat(t *testing.T) {
	m := NewMoney(1234.56)
	if !floatEquals(m.ToFloat(), 1234.56, 1e-2) {
		t.Fatalf("expected 1234.56, got %v", m.ToFloat())
	}
}

func TestDenominationsBreakdown(t *testing.T) {
	m := NewMoney(5763.66)
	if m.Rubles5000 != 1 {
		t.Fatalf("Rubles5000 expected 1, got %d", m.Rubles5000)
	}
	if m.Rubles1000 != 0 {
		t.Fatalf("Rubles1000 expected 0, got %d", m.Rubles1000)
	}
	if m.Rubles500 != 1 {
		t.Fatalf("Rubles500 expected 1, got %d", m.Rubles500)
	}
	if m.Rubles100 != 2 {
		t.Fatalf("Rubles100 expected 2, got %d", m.Rubles100)
	}
	if m.Rubles50 != 1 {
		t.Fatalf("Rubles50 expected 1, got %d", m.Rubles50)
	}
	if m.Rubles10 != 1 {
		t.Fatalf("Rubles10 expected 1, got %d", m.Rubles10)
	}
	if m.Rubles5 != 0 {
		t.Fatalf("Rubles5 expected 0, got %d", m.Rubles5)
	}
	if m.Rubles2 != 1 {
		t.Fatalf("Rubles2 expected 1, got %d", m.Rubles2)
	}
	if m.Rubles1 != 1 {
		t.Fatalf("Rubles1 expected 1, got %d", m.Rubles1)
	}
	if m.Kopecks50 != 1 {
		t.Fatalf("Kopecks50 expected 1, got %d", m.Kopecks50)
	}
	if m.Kopecks10 != 1 {
		t.Fatalf("Kopecks10 expected 1, got %d", m.Kopecks10)
	}
	if m.Kopecks5 != 1 {
		t.Fatalf("Kopecks5 expected 1, got %d", m.Kopecks5)
	}
	if m.Kopecks1 != 1 {
		t.Fatalf("Kopecks1 expected 1, got %d", m.Kopecks1)
	}
}

func TestAdd(t *testing.T) {
	m1 := NewMoney(10.25)
	m2 := NewMoney(5.75)
	sum := m1.Add(m2)
	if !floatEquals(sum.ToFloat(), 16.00, 1e-2) {
		t.Fatalf("expected 16.00, got %v", sum.ToFloat())
	}
}

func TestSubtractFloorAtZero(t *testing.T) {
	m1 := NewMoney(3.0)
	m2 := NewMoney(5.0)
	diff := m1.Subtract(m2)
	if !floatEquals(diff.ToFloat(), 0.0, 1e-2) {
		t.Fatalf("expected 0.0, got %v", diff.ToFloat())
	}
}

func TestMultiply(t *testing.T) {
	m := NewMoney(20.00)
	prod := m.Multiply(1.25)
	if !floatEquals(prod.ToFloat(), 25.00, 1e-2) {
		t.Fatalf("expected 25.00, got %v", prod.ToFloat())
	}
}

func TestDivide(t *testing.T) {
	m := NewMoney(10.00)
	q := m.Divide(4)
	if !floatEquals(q.ToFloat(), 2.50, 1e-2) {
		t.Fatalf("expected 2.50, got %v", q.ToFloat())
	}
}

func TestDivideByZero(t *testing.T) {
	m := NewMoney(10.00)
	q := m.Divide(0)
	if !floatEquals(q.ToFloat(), 0.00, 1e-2) {
		t.Fatalf("expected 0.00, got %v", q.ToFloat())
	}
}

func TestCompareWithTolerance(t *testing.T) {
	m1 := NewMoney(1.000)
	m2 := NewMoney(1.0004) // within 0.001 tolerance
	if m1.Compare(m2) != 0 {
		t.Fatalf("expected equal comparison")
	}
}

func TestStringFormatZeroKopecks(t *testing.T) {
	m := NewMoney(42.0)
	if m.String() != "42,00" {
		t.Fatalf("expected 42,00 got %s", m.String())
	}
}

func TestShowDenominationsContainsOnlyPresent(t *testing.T) {
	m := NewMoney(50.50)
	out := m.ShowDenominations()
	if !strings.Contains(out, "50₽ × 1") {
		t.Fatalf("expected 50₽ line present")
	}
	if !strings.Contains(out, "50коп × 1") {
		t.Fatalf("expected 50коп line present")
	}
	if strings.Contains(out, "10₽ ×") {
		t.Fatalf("did not expect 10₽ line present")
	}
}
