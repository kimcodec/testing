package main

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-6
}

func TestNewPaymentComputesFields(t *testing.T) {
	p := NewPayment("Ivan Petrov", 60000, time.Now().Year()-5, 10, 15, 20)
	if p.GrossAmount <= 0 || p.NetAmount <= 0 {
		t.Fatalf("expected computed positive amounts, got gross=%v net=%v", p.GrossAmount, p.NetAmount)
	}
}

func TestCalculateYearsOfService(t *testing.T) {
	start := time.Now().Year() - 7
	p := NewPayment("A", 30000, start, 0, 0, 20)
	if got := p.CalculateYearsOfService(); got != 7 {
		t.Fatalf("expected 7 years, got %d", got)
	}
}

func TestGrossAmountFormula(t *testing.T) {
	p := NewPayment("A", 30000, 2020, 20, 10, 20)
	daily := 30000.0 / 20.0
	base := daily * 10.0
	bonus := base * 0.20
	expected := base + bonus
	if !almostEqual(p.GrossAmount, expected) {
		t.Fatalf("gross expected %v got %v", expected, p.GrossAmount)
	}
}

func TestPensionContributionOnePercent(t *testing.T) {
	p := NewPayment("A", 50000, 2020, 0, 20, 20)
	expected := p.GrossAmount * 0.01
	if !almostEqual(p.GetPensionContribution(), expected) {
		t.Fatalf("expected pension %v got %v", expected, p.GetPensionContribution())
	}
}

func TestIncomeTaxAndDeductions(t *testing.T) {
	p := NewPayment("A", 40000, 2020, 0, 20, 20)
	pension := p.GrossAmount * 0.01
	taxable := p.GrossAmount - pension
	tax := taxable * 0.13
	expectedTotal := pension + tax
	if !almostEqual(p.IncomeTax, tax) {
		t.Fatalf("expected income tax %v got %v", tax, p.IncomeTax)
	}
	if !almostEqual(p.GetTotalDeductions(), expectedTotal) {
		t.Fatalf("expected total deductions %v got %v", expectedTotal, p.GetTotalDeductions())
	}
}

func TestNetAmount(t *testing.T) {
	p := NewPayment("A", 60000, 2020, 10, 20, 20)
	totalDeductions := p.GetTotalDeductions()
	expected := p.GrossAmount - totalDeductions
	if !almostEqual(p.NetAmount, expected) {
		t.Fatalf("expected net %v got %v", expected, p.NetAmount)
	}
}

func TestUpdateDaysWorkedRecalculates(t *testing.T) {
	p := NewPayment("A", 30000, 2020, 0, 10, 20)
	oldGross := p.GrossAmount
	p.UpdateDaysWorked(20)
	if !(p.GrossAmount > oldGross) {
		t.Fatalf("expected gross to increase after more days worked")
	}
}

func TestUpdateBonusPercentageRecalculates(t *testing.T) {
	p := NewPayment("A", 30000, 2020, 0, 10, 20)
	oldGross := p.GrossAmount
	p.UpdateBonusPercentage(50)
	if !(p.GrossAmount > oldGross) {
		t.Fatalf("expected gross to increase after higher bonus")
	}
}

func TestStringContainsKeyFields(t *testing.T) {
	p := NewPayment("Ivan Petrov", 60000, 2018, 15, 18, 20)
	s := p.String()
	checks := []string{"Ivan Petrov", "Salary Grade: 60000.00₽", "Bonus Percentage: 15.0%", "Days Worked: 18/20"}
	for _, c := range checks {
		if !strings.Contains(s, c) {
			t.Fatalf("expected string to contain %q, got:\n%s", c, s)
		}
	}
}

func TestDetailedBreakdownValuesAppear(t *testing.T) {
	p := NewPayment("A", 20000, 2020, 10, 10, 20)
	d := p.DetailedBreakdown()
	for _, must := range []string{
		"Detailed Calculation Breakdown:",
		"Daily Rate:",
		"Gross Amount:",
		"Income Tax (13%)",
		fmt.Sprintf("%d", p.WorkingDays),
	} {
		if !strings.Contains(d, must) {
			t.Fatalf("expected breakdown to contain %q, got:\n%s", must, d)
		}
	}
}

// Additional tests

func TestZeroDaysNoBonus(t *testing.T) {
	p := NewPayment("A", 50000, 2020, 0, 0, 20)
	if !almostEqual(p.GrossAmount, 0) || !almostEqual(p.GetTotalDeductions(), 0) || !almostEqual(p.NetAmount, 0) {
		t.Fatalf("expected all zero amounts, got gross=%v ded=%v net=%v", p.GrossAmount, p.GetTotalDeductions(), p.NetAmount)
	}
}

func TestHundredPercentBonus(t *testing.T) {
	p := NewPayment("A", 30000, 2020, 100, 10, 20)
	daily := 30000.0 / 20.0
	base := daily * 10.0
	expectedGross := base * 2.0
	if !almostEqual(p.GrossAmount, expectedGross) {
		t.Fatalf("expected gross %v got %v", expectedGross, p.GrossAmount)
	}
}

func TestNegativeBonusReducesGross(t *testing.T) {
	pNoBonus := NewPayment("A", 30000, 2020, 0, 10, 20)
	pNeg := NewPayment("A", 30000, 2020, -50, 10, 20)
	if !(pNeg.GrossAmount < pNoBonus.GrossAmount) {
		t.Fatalf("expected negative bonus to reduce gross")
	}
	if !(pNeg.NetAmount < pNoBonus.NetAmount) {
		t.Fatalf("expected negative bonus to reduce net")
	}
}

func TestDailyRatePrecision(t *testing.T) {
	p := NewPayment("A", 50000, 2020, 0, 11, 22)
	daily := 50000.0 / 22.0
	base := daily * 11.0
	if !almostEqual(p.GrossAmount, base) {
		t.Fatalf("expected gross %v got %v", base, p.GrossAmount)
	}
}

func TestGetTotalDeductionsIdempotentAndNoSideEffectOnNet(t *testing.T) {
	p := NewPayment("A", 45000, 2020, 10, 15, 20)
	beforeNet := p.NetAmount
	_ = p.GetTotalDeductions()
	afterNet := p.NetAmount
	if !almostEqual(beforeNet, afterNet) {
		t.Fatalf("expected GetTotalDeductions not to change NetAmount")
	}
}

func TestSequentialUpdatesConsistency(t *testing.T) {
	p := NewPayment("A", 60000, 2020, 0, 10, 20)
	p.UpdateDaysWorked(15)
	p.UpdateBonusPercentage(20)

	q := NewPayment("A", 60000, 2020, 20, 15, 20)
	if !almostEqual(p.GrossAmount, q.GrossAmount) || !almostEqual(p.NetAmount, q.NetAmount) {
		t.Fatalf("sequential updates should match recomputation: p=%v q=%v", p.GrossAmount, q.GrossAmount)
	}
}

func TestDetailedBreakdownNumbersMatch(t *testing.T) {
	p := NewPayment("A", 42000, 2020, 25, 12, 21)
	daily := 42000.0 / 21.0
	base := daily * 12.0
	bonus := base * 0.25
	pension := (base + bonus) * 0.01
	taxable := (base + bonus) - pension
	tax := taxable * 0.13
	d := p.DetailedBreakdown()
	for _, val := range []string{
		fmt.Sprintf("%.2f", daily),
		fmt.Sprintf("%.2f", base),
		fmt.Sprintf("%.2f", bonus),
		fmt.Sprintf("%.2f", pension),
		fmt.Sprintf("%.2f", taxable),
		fmt.Sprintf("%.2f", tax),
	} {
		if !strings.Contains(d, val) {
			t.Fatalf("breakdown missing %q in:\n%s", val, d)
		}
	}
}

func TestStringBonusPercentageOneDecimal(t *testing.T) {
	p := NewPayment("A", 10000, 2020, 12.34, 1, 20)
	s := p.String()
	if !strings.Contains(s, "Bonus Percentage: 12.3%") {
		t.Fatalf("expected formatted bonus with one decimal, got:\n%s", s)
	}
}

func TestYearsOfServiceFutureYear(t *testing.T) {
	future := time.Now().Year() + 2
	p := NewPayment("A", 10000, future, 0, 0, 20)
	if got := p.CalculateYearsOfService(); got != -2 {
		t.Fatalf("expected -2, got %d", got)
	}
}

func TestIncomeTaxMonotonicWithBonus(t *testing.T) {
	low := NewPayment("A", 30000, 2020, 0, 20, 20)
	high := NewPayment("A", 30000, 2020, 50, 20, 20)
	if !(high.IncomeTax > low.IncomeTax) {
		t.Fatalf("expected higher bonus to increase income tax")
	}
}
