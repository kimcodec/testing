package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func hypotenuse(a, b float64) float64 {
	return math.Sqrt(a*a + b*b)
}

func hypotenuseStable(a, b float64) float64 {
	return math.Hypot(a, b)
}

func main() {
	fmt.Println("Hypotenuse calculator")
	fmt.Println("====================")

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter first catet (a): ")
	input1, _ := reader.ReadString('\n')
	input1 = strings.TrimSpace(input1)
	a1, err1 := strconv.ParseFloat(input1, 64)
	if err1 != nil {
		fmt.Printf("Error parsing first catet: %v\n", err1)
		return
	}

	fmt.Print("Enter second catet (b): ")
	input2, _ := reader.ReadString('\n')
	input2 = strings.TrimSpace(input2)
	b1, err2 := strconv.ParseFloat(input2, 64)
	if err2 != nil {
		fmt.Printf("Error parsing second catet: %v\n", err2)
		return
	}

	result1 := hypotenuse(a1, b1)
	fmt.Printf("\nLegs: %.1f, %.1f -> Hypotenuse: %.2f\n", a1, b1, result1)

	fmt.Println("\nComparison with math.Hypot:")
	fmt.Printf("Custom function: %.10f\n", hypotenuse(a1, b1))
	fmt.Printf("math.Hypot:      %.10f\n", hypotenuseStable(a1, b1))
}
