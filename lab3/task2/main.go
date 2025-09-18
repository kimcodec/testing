package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type Money struct {
	Rubles5000 int
	Rubles1000 int
	Rubles500  int
	Rubles100  int
	Rubles50   int
	Rubles10   int
	Rubles5    int
	Rubles2    int
	Rubles1    int
	Kopecks50  int
	Kopecks10  int
	Kopecks5   int
	Kopecks1   int
}

func NewMoney(amount float64) *Money {
	money := &Money{}
	totalKopecks := int(math.Round(amount * 100))
	money.Rubles5000 = totalKopecks / 500000
	totalKopecks %= 500000
	money.Rubles1000 = totalKopecks / 100000
	totalKopecks %= 100000
	money.Rubles500 = totalKopecks / 50000
	totalKopecks %= 50000
	money.Rubles100 = totalKopecks / 10000
	totalKopecks %= 10000
	money.Rubles50 = totalKopecks / 5000
	totalKopecks %= 5000
	money.Rubles10 = totalKopecks / 1000
	totalKopecks %= 1000
	money.Rubles5 = totalKopecks / 500
	totalKopecks %= 500
	money.Rubles2 = totalKopecks / 200
	totalKopecks %= 200
	money.Rubles1 = totalKopecks / 100
	totalKopecks %= 100
	money.Kopecks50 = totalKopecks / 50
	totalKopecks %= 50
	money.Kopecks10 = totalKopecks / 10
	totalKopecks %= 10
	money.Kopecks5 = totalKopecks / 5
	totalKopecks %= 5
	money.Kopecks1 = totalKopecks
	return money
}

func (m *Money) ToFloat() float64 {
	total := 0.0
	total += float64(m.Rubles5000) * 5000
	total += float64(m.Rubles1000) * 1000
	total += float64(m.Rubles500) * 500
	total += float64(m.Rubles100) * 100
	total += float64(m.Rubles50) * 50
	total += float64(m.Rubles10) * 10
	total += float64(m.Rubles5) * 5
	total += float64(m.Rubles2) * 2
	total += float64(m.Rubles1) * 1
	total += float64(m.Kopecks50) * 0.5
	total += float64(m.Kopecks10) * 0.1
	total += float64(m.Kopecks5) * 0.05
	total += float64(m.Kopecks1) * 0.01
	return total
}

func (m *Money) Add(other *Money) *Money {
	return NewMoney(m.ToFloat() + other.ToFloat())
}

func (m *Money) Subtract(other *Money) *Money {
	result := m.ToFloat() - other.ToFloat()
	if result < 0 {
		result = 0
	}
	return NewMoney(result)
}

func (m *Money) Multiply(factor float64) *Money {
	return NewMoney(m.ToFloat() * factor)
}

func (m *Money) Divide(divisor float64) *Money {
	if divisor == 0 {
		return NewMoney(0)
	}
	return NewMoney(m.ToFloat() / divisor)
}

func (m *Money) Compare(other *Money) int {
	diff := m.ToFloat() - other.ToFloat()
	if math.Abs(diff) < 0.001 {
		return 0
	}
	if diff < 0 {
		return -1
	}
	return 1
}

func (m *Money) String() string {
	amount := m.ToFloat()
	rubles := int(amount)
	kopecks := int(math.Round((amount - float64(rubles)) * 100))
	if kopecks == 0 {
		return fmt.Sprintf("%d,00", rubles)
	}
	return fmt.Sprintf("%d,%02d", rubles, kopecks)
}

func (m *Money) ShowDenominations() string {
	result := "Denominations:\n"
	if m.Rubles5000 > 0 {
		result += fmt.Sprintf("  5000₽ × %d = %.2f₽\n", m.Rubles5000, float64(m.Rubles5000)*5000)
	}
	if m.Rubles1000 > 0 {
		result += fmt.Sprintf("  1000₽ × %d = %.2f₽\n", m.Rubles1000, float64(m.Rubles1000)*1000)
	}
	if m.Rubles500 > 0 {
		result += fmt.Sprintf("   500₽ × %d = %.2f₽\n", m.Rubles500, float64(m.Rubles500)*500)
	}
	if m.Rubles100 > 0 {
		result += fmt.Sprintf("   100₽ × %d = %.2f₽\n", m.Rubles100, float64(m.Rubles100)*100)
	}
	if m.Rubles50 > 0 {
		result += fmt.Sprintf("    50₽ × %d = %.2f₽\n", m.Rubles50, float64(m.Rubles50)*50)
	}
	if m.Rubles10 > 0 {
		result += fmt.Sprintf("    10₽ × %d = %.2f₽\n", m.Rubles10, float64(m.Rubles10)*10)
	}
	if m.Rubles5 > 0 {
		result += fmt.Sprintf("     5₽ × %d = %.2f₽\n", m.Rubles5, float64(m.Rubles5)*5)
	}
	if m.Rubles2 > 0 {
		result += fmt.Sprintf("     2₽ × %d = %.2f₽\n", m.Rubles2, float64(m.Rubles2)*2)
	}
	if m.Rubles1 > 0 {
		result += fmt.Sprintf("     1₽ × %d = %.2f₽\n", m.Rubles1, float64(m.Rubles1)*1)
	}
	if m.Kopecks50 > 0 {
		result += fmt.Sprintf("  50коп × %d = %.2f₽\n", m.Kopecks50, float64(m.Kopecks50)*0.5)
	}
	if m.Kopecks10 > 0 {
		result += fmt.Sprintf("  10коп × %d = %.2f₽\n", m.Kopecks10, float64(m.Kopecks10)*0.1)
	}
	if m.Kopecks5 > 0 {
		result += fmt.Sprintf("   5коп × %d = %.2f₽\n", m.Kopecks5, float64(m.Kopecks5)*0.05)
	}
	if m.Kopecks1 > 0 {
		result += fmt.Sprintf("   1коп × %d = %.2f₽\n", m.Kopecks1, float64(m.Kopecks1)*0.01)
	}
	return result
}

func getMoneyFromInput(prompt string) *Money {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print(prompt)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		amount, err := strconv.ParseFloat(input, 64)
		if err != nil {
			fmt.Println("Invalid input. Please enter a valid number.")
			continue
		}

		if amount < 0 {
			fmt.Println("Amount cannot be negative. Please enter a positive number.")
			continue
		}

		return NewMoney(amount)
	}
}

func main() {
	fmt.Println("Russian Ruble Money Calculator")
	fmt.Println("==============================")

	money1 := getMoneyFromInput("Enter first amount: ")
	money2 := getMoneyFromInput("Enter second amount: ")

	fmt.Printf("Money 1: %s₽\n", money1.String())
	fmt.Println(money1.ShowDenominations())

	fmt.Printf("Money 2: %s₽\n", money2.String())
	fmt.Println(money2.ShowDenominations())

	fmt.Println("Operations:")

	sum := money1.Add(money2)
	fmt.Printf("Addition: %s₽ + %s₽ = %s₽\n", money1.String(), money2.String(), sum.String())

	diff := money1.Subtract(money2)
	fmt.Printf("Subtraction: %s₽ - %s₽ = %s₽\n", money1.String(), money2.String(), diff.String())

	product := money1.Multiply(1.5)
	fmt.Printf("Multiplication: %s₽ × 1.5 = %s₽\n", money1.String(), product.String())

	quotient := money1.Divide(2.0)
	fmt.Printf("Division: %s₽ ÷ 2.0 = %s₽\n", money1.String(), quotient.String())

	fmt.Printf("Comparison: %s₽ vs %s₽ = ", money1.String(), money2.String())
	switch money1.Compare(money2) {
	case -1:
		fmt.Println("less than")
	case 0:
		fmt.Println("equal to")
	case 1:
		fmt.Println("greater than")
	}
}
