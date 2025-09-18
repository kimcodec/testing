package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Payment struct {
	FullName         string
	SalaryGrade      float64
	YearOfEmployment int
	BonusPercentage  float64
	IncomeTax        float64
	DaysWorked       int
	WorkingDays      int
	GrossAmount      float64
	NetAmount        float64
}

func NewPayment(fullName string, salaryGrade float64, yearOfEmployment int,
	bonusPercentage float64, daysWorked, workingDays int) *Payment {

	payment := &Payment{
		FullName:         fullName,
		SalaryGrade:      salaryGrade,
		YearOfEmployment: yearOfEmployment,
		BonusPercentage:  bonusPercentage,
		DaysWorked:       daysWorked,
		WorkingDays:      workingDays,
	}

	payment.calculateGrossAmount()
	payment.calculateDeductions()
	payment.calculateNetAmount()

	return payment
}

func (p *Payment) CalculateYearsOfService() int {
	currentYear := time.Now().Year()
	return currentYear - p.YearOfEmployment
}

func (p *Payment) calculateGrossAmount() {
	dailyRate := p.SalaryGrade / float64(p.WorkingDays)
	baseAmount := dailyRate * float64(p.DaysWorked)
	bonusAmount := baseAmount * (p.BonusPercentage / 100.0)
	p.GrossAmount = baseAmount + bonusAmount
}

func (p *Payment) calculateDeductions() float64 {
	pensionContribution := p.GrossAmount * 0.01
	taxableAmount := p.GrossAmount - pensionContribution
	p.IncomeTax = taxableAmount * 0.13
	totalDeductions := pensionContribution + p.IncomeTax
	return totalDeductions
}

func (p *Payment) calculateNetAmount() {
	totalDeductions := p.calculateDeductions()
	p.NetAmount = p.GrossAmount - totalDeductions
}

func (p *Payment) GetPensionContribution() float64 {
	return p.GrossAmount * 0.01
}

func (p *Payment) GetTotalDeductions() float64 {
	return p.calculateDeductions()
}

func (p *Payment) UpdateDaysWorked(daysWorked int) {
	p.DaysWorked = daysWorked
	p.calculateGrossAmount()
	p.calculateDeductions()
	p.calculateNetAmount()
}

func (p *Payment) UpdateBonusPercentage(bonusPercentage float64) {
	p.BonusPercentage = bonusPercentage
	p.calculateGrossAmount()
	p.calculateDeductions()
	p.calculateNetAmount()
}

func (p *Payment) String() string {
	return fmt.Sprintf(`
Employee: %s
Salary Grade: %.2f₽
Year of Employment: %d
Years of Service: %d
Bonus Percentage: %.1f%%
Days Worked: %d/%d
Gross Amount: %.2f₽
Pension Contribution (1%%): %.2f₽
Income Tax (13%%): %.2f₽
Total Deductions: %.2f₽
Net Amount (Take-home): %.2f₽`,
		p.FullName,
		p.SalaryGrade,
		p.YearOfEmployment,
		p.CalculateYearsOfService(),
		p.BonusPercentage,
		p.DaysWorked, p.WorkingDays,
		p.GrossAmount,
		p.GetPensionContribution(),
		p.IncomeTax,
		p.GetTotalDeductions(),
		p.NetAmount)
}

func (p *Payment) DetailedBreakdown() string {
	dailyRate := p.SalaryGrade / float64(p.WorkingDays)
	baseAmount := dailyRate * float64(p.DaysWorked)
	bonusAmount := baseAmount * (p.BonusPercentage / 100.0)
	pensionContribution := p.GetPensionContribution()
	taxableAmount := p.GrossAmount - pensionContribution

	return fmt.Sprintf(`
Detailed Calculation Breakdown:
===============================
1. Daily Rate: %.2f₽ ÷ %d days = %.2f₽/day
2. Base Amount: %.2f₽/day × %d days = %.2f₽
3. Bonus: %.2f₽ × %.1f%% = %.2f₽
4. Gross Amount: %.2f₽ + %.2f₽ = %.2f₽

Deductions:
5. Pension Fund (1%%): %.2f₽ × 1%% = %.2f₽
6. Taxable Amount: %.2f₽ - %.2f₽ = %.2f₽
7. Income Tax (13%%): %.2f₽ × 13%% = %.2f₽
8. Total Deductions: %.2f₽ + %.2f₽ = %.2f₽

9. Net Amount: %.2f₽ - %.2f₽ = %.2f₽`,
		p.SalaryGrade, p.WorkingDays, dailyRate,
		dailyRate, p.DaysWorked, baseAmount,
		baseAmount, p.BonusPercentage, bonusAmount,
		baseAmount, bonusAmount, p.GrossAmount,
		p.GrossAmount, pensionContribution,
		p.GrossAmount, pensionContribution, taxableAmount,
		taxableAmount, p.IncomeTax,
		pensionContribution, p.IncomeTax, p.GetTotalDeductions(),
		p.GrossAmount, p.GetTotalDeductions(), p.NetAmount)
}

func getInput(prompt string) string {
	fmt.Print(prompt)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func getFloatInput(prompt string) float64 {
	for {
		input := getInput(prompt)
		if value, err := strconv.ParseFloat(input, 64); err == nil {
			return value
		}
		fmt.Println("Invalid input. Please enter a valid number.")
	}
}

func getIntInput(prompt string) int {
	for {
		input := getInput(prompt)
		if value, err := strconv.Atoi(input); err == nil {
			return value
		}
		fmt.Println("Invalid input. Please enter a valid integer.")
	}
}

func main() {
	fmt.Println("Russian Payroll System")
	fmt.Println("======================")

	var employees []*Payment

	for {
		fmt.Println("\nEnter employee information (or 'quit' to finish):")

		fullName := getInput("Full Name: ")
		if fullName == "quit" {
			break
		}

		salaryGrade := getFloatInput("Salary Grade: ")
		yearOfEmployment := getIntInput("Year of Employment: ")
		bonusPercentage := getFloatInput("Bonus Percentage: ")
		daysWorked := getIntInput("Days Worked: ")
		workingDays := getIntInput("Working Days in Month: ")

		employee := NewPayment(fullName, salaryGrade, yearOfEmployment, bonusPercentage, daysWorked, workingDays)
		employees = append(employees, employee)

		fmt.Println("\nEmployee added successfully!")
		fmt.Println(employee.String())
	}

	if len(employees) == 0 {
		fmt.Println("No employees entered. Exiting.")
		return
	}

	fmt.Println("\n=== All Employees ===")
	for i, emp := range employees {
		fmt.Printf("\n--- Employee %d ---", i+1)
		fmt.Println(emp.String())
	}

	if len(employees) > 0 {
		fmt.Println("\n" + employees[0].DetailedBreakdown())
	}

	fmt.Println("\n=== Payroll Summary ===")
	totalGross := 0.0
	totalNet := 0.0
	totalTax := 0.0
	totalYears := 0

	for _, emp := range employees {
		totalGross += emp.GrossAmount
		totalNet += emp.NetAmount
		totalTax += emp.IncomeTax + emp.GetPensionContribution()
		totalYears += emp.CalculateYearsOfService()
	}

	fmt.Printf("Total Gross Payroll: %.2f₽\n", totalGross)
	fmt.Printf("Total Net Payroll: %.2f₽\n", totalNet)
	fmt.Printf("Total Deductions: %.2f₽\n", totalTax)
	fmt.Printf("Average Years of Service: %.1f years\n", float64(totalYears)/float64(len(employees)))
}
