package main

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

func createRandomList() []int {
	rand.Seed(time.Now().UnixNano())
	size := rand.Intn(21) + 10
	list := make([]int, size)
	for i := 0; i < size; i++ {
		list[i] = rand.Intn(191) - 153
	}
	return list
}

func countNegatives(lst []int) int {
	count := 0
	for _, x := range lst {
		if x < 0 {
			count++
		}
	}
	return count
}

func modifySigns(lst []int) []int {
	result := make([]int, len(lst))
	for i, x := range lst {
		if rand.Float64() < 0.5 {
			result[i] = x * -1
		} else {
			result[i] = x
		}
	}
	return result
}

func processList(lst []int) (int, int, int) {
	evenPositionPositiveEvens := 0
	twoDigitPositives := 0
	oddSumsEvenPositions := 0

	for i, x := range lst {
		if i%2 == 0 && x > 0 && x%2 == 0 {
			evenPositionPositiveEvens++
		}
		if x >= 10 && x <= 99 {
			twoDigitPositives += 2
		}
		if i%2 == 0 && x%2 != 0 {
			oddSumsEvenPositions += x
		}
	}

	return evenPositionPositiveEvens, twoDigitPositives, oddSumsEvenPositions
}

func intSliceToString(slice []int) string {
	strSlice := make([]string, len(slice))
	for i, v := range slice {
		strSlice[i] = strconv.Itoa(v)
	}
	return strings.Join(strSlice, " ")
}

func main() {
	numbers := createRandomList()
	signChanges := 0
	totalElements := len(numbers)
	negativeCount := countNegatives(numbers)

	file, err := os.Create("output.txt")
	if err != nil {
		fmt.Println("Ошибка! Доступ к файлу запрещен!")
		return
	}
	defer file.Close()

	file.WriteString(intSliceToString(numbers) + "\n")

	for negativeCount > totalElements/2 {
		numbers = modifySigns(numbers)
		file.WriteString(intSliceToString(numbers) + "\n")
		negativeCount = countNegatives(numbers)
		signChanges++
	}
	count1, count2, count3 := processList(numbers)
	finalResult := (count1 + count2 + count3) * signChanges

	fmt.Printf("Final result: %d\n", finalResult)
}
