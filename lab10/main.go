package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func computeSin(x float64) float64 {
	return math.Sin(x)
}

func computeT(a, b, c float64) (float64, error) {
	numerator := 2 * math.Cos(a-math.Pi/6)
	denominator := 0.5 + math.Pow(math.Sin(b), 2)
	secondTermDenom := 3 - (c*c)/5

	if math.Abs(secondTermDenom) < 1e-10 {
		return 0, fmt.Errorf("недопустимое значение z: z²/5 ≈ 3")
	}

	factor := 1 + (c*c)/secondTermDenom
	return numerator / denominator * factor, nil
}

func computeU(x, y, z float64) float64 {
	num := math.Pow(8+(x-y)*(x-y)+1, 1.0/3.0)
	denom := x*x + y*y + 2
	part1 := num / denom

	expr := math.Exp(math.Abs(x-y)) * math.Pow(math.Pow(math.Tan(z), 2)+1, x)
	return part1 - expr
}

func computeV(a, b, c float64) (float64, error) {
	combined := 1 + a*a*b*b
	denominator := math.Abs(a - 2*b/combined)

	if denominator == 0 {
		return 0, fmt.Errorf("ошибка в v: деление на ноль")
	}

	left := (1 + math.Pow(math.Sin(a+b), 2)) / denominator * math.Pow(a, math.Abs(b))
	right := math.Pow(math.Cos(math.Atan2(1, c)), 2)
	return left + right, nil
}

func computeL(a, b float64) float64 {
	sinA := computeSin(a)

	if 1 <= a && a < 5 {
		return sinA*sinA + math.Atan(sinA)
	}

	if b > a {
		return math.Pow(b-sinA, 2) + math.Atan(sinA)
	}

	return math.Pow(b+sinA, 3) + 0.5
}

func computeC(a, b float64) float64 {
	s3 := math.Pow(computeSin(a), 3)
	product := a * b

	if product > 12 {
		return s3 + 1/math.Tan(b)
	}

	if product < 7 {
		return math.Sinh(s3) + b*b
	}

	return math.Cos(a - s3)
}

func computeM(x, y float64) float64 {
	s3 := math.Pow(computeSin(x), 3)
	prod := x * y

	if prod < 5 {
		return s3 + math.Sin(y)
	}

	if prod > 7 {
		return math.Cosh(s3) + y*y
	}

	return math.Cos(x + s3)
}

func readNumberInput(label string, reader *bufio.Reader) (*float64, error) {
	for {
		fmt.Printf("%s ('b' для возврата, 'q' для выхода): ", label)
		input, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		input = strings.TrimSpace(input)

		if strings.ToLower(input) == "b" || strings.ToLower(input) == "back" {
			return nil, nil
		}

		if strings.ToLower(input) == "q" || strings.ToLower(input) == "exit" {
			os.Exit(0)
		}

		if value, err := strconv.ParseFloat(input, 64); err == nil {
			return &value, nil
		}

		switch strings.ToLower(input) {
		case "pi":
			value := math.Pi
			return &value, nil
		case "pi/2":
			value := math.Pi / 2
			return &value, nil
		case "pi/3":
			value := math.Pi / 3
			return &value, nil
		case "pi/4":
			value := math.Pi / 4
			return &value, nil
		case "pi/6":
			value := math.Pi / 6
			return &value, nil
		case "-pi/6":
			value := -math.Pi / 6
			return &value, nil
		case "sqrt(15)":
			value := math.Sqrt(15)
			return &value, nil
		default:
			fmt.Println("Ошибка. Введите корректное выражение или 'q' для выхода.")
		}
	}
}

func runInteractiveLoop() {
	reader := bufio.NewReader(os.Stdin)

	options := map[string]string{
		"1": "t(x,y,z)",
		"2": "u(x,y,z)",
		"3": "v(x,y,z)",
		"4": "l(x,y)",
		"5": "c(x,y)",
		"6": "m(x,y)",
		"0": "Выход",
	}

	for {
		fmt.Println("\nВыберите действие:")
		for i := 0; i <= 6; i++ {
			key := strconv.Itoa(i)
			if label, exists := options[key]; exists {
				fmt.Printf("%s: %s\n", key, label)
			}
		}

		fmt.Print("Ваш выбор: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Ошибка чтения ввода")
			continue
		}

		selected := strings.TrimSpace(input)

		if selected == "0" {
			break
		}

		if _, exists := options[selected]; !exists {
			fmt.Println("Неверный ввод")
			continue
		}

		switch selected {
		case "1":
			x, err := readNumberInput("x", reader)
			if err != nil || x == nil {
				continue
			}
			y, err := readNumberInput("y", reader)
			if err != nil || y == nil {
				continue
			}
			z, err := readNumberInput("z", reader)
			if err != nil || z == nil {
				continue
			}

			result, calcErr := computeT(*x, *y, *z)
			if calcErr != nil {
				fmt.Printf("Ошибка деления на ноль: %v\n", calcErr)
			} else {
				fmt.Printf("t(x,y,z) = %f\n", result)
			}

		case "2":
			x, err := readNumberInput("x", reader)
			if err != nil || x == nil {
				continue
			}
			y, err := readNumberInput("y", reader)
			if err != nil || y == nil {
				continue
			}
			z, err := readNumberInput("z", reader)
			if err != nil || z == nil {
				continue
			}

			result := computeU(*x, *y, *z)
			fmt.Printf("u(x,y,z) = %f\n", result)

		case "3":
			x, err := readNumberInput("x", reader)
			if err != nil || x == nil {
				continue
			}
			y, err := readNumberInput("y", reader)
			if err != nil || y == nil {
				continue
			}
			z, err := readNumberInput("z", reader)
			if err != nil || z == nil {
				continue
			}

			result, calcErr := computeV(*x, *y, *z)
			if calcErr != nil {
				fmt.Printf("Ошибка деления на ноль: %v\n", calcErr)
			} else {
				fmt.Printf("v(x,y,z) = %f\n", result)
			}

		case "4":
			x, err := readNumberInput("x", reader)
			if err != nil || x == nil {
				continue
			}
			y, err := readNumberInput("y", reader)
			if err != nil || y == nil {
				continue
			}

			result := computeL(*x, *y)
			fmt.Printf("l(x,y) = %f\n", result)

		case "5":
			x, err := readNumberInput("x", reader)
			if err != nil || x == nil {
				continue
			}
			y, err := readNumberInput("y", reader)
			if err != nil || y == nil {
				continue
			}

			result := computeC(*x, *y)
			fmt.Printf("c(x,y) = %f\n", result)

		case "6":
			x, err := readNumberInput("x", reader)
			if err != nil || x == nil {
				continue
			}
			y, err := readNumberInput("y", reader)
			if err != nil || y == nil {
				continue
			}

			result := computeM(*x, *y)
			fmt.Printf("m(x,y) = %f\n", result)
		}
	}
}

func main() {
	runInteractiveLoop()
}
