package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Position struct {
	X, Y int
}

func getPosition(house int) Position {
	if house%2 == 1 {
		return Position{
			X: (house - 1) / 2,
			Y: 0,
		}
	}
	return Position{
		X: (house - 1) / 2,
		Y: 1,
	}
}

func calculateDistance(p1, p2 Position) int {
	dx := p1.X - p2.X
	if dx < 0 {
		dx = -dx
	}
	dy := p1.Y - p2.Y
	if dy < 0 {
		dy = -dy
	}
	if dx > dy {
		return dx
	}
	return dy
}

func computeTotalTime(totalHousesStr, housesStr string) (interface{}, error) {
	totalHouses, err := strconv.Atoi(totalHousesStr)
	if err != nil {
		return "Ошибка! Кол-во домов должно быть целым числом.", nil
	}
	if totalHouses <= 0 {
		return "Ошибка! Кол-во домов должно быть > 0.", nil
	}

	houseStrs := strings.Split(housesStr, ",")
	houseNums := make([]int, 0, len(houseStrs))

	for _, houseStr := range houseStrs {
		house, err := strconv.Atoi(strings.TrimSpace(houseStr))
		if err != nil {
			return "Ошибка! Номер дома должен быть целым числом.", nil
		}
		if house <= 0 {
			return "Ошибка! Номер дома должен быть > 0.", nil
		}
		if house > totalHouses {
			return "Ошибка! Номер дома не должен быть > кол-ва домов.", nil
		}
		if house != 1 {
			houseNums = append(houseNums, house)
		}
	}

	var evenList, oddList []int
	for _, h := range houseNums {
		if h%2 == 0 {
			evenList = append(evenList, h)
		} else {
			oddList = append(oddList, h)
		}
	}

	uniqueEvens := getUniqueSorted(evenList, true)
	evenTime := 0
	position := Position{0, 0}

	for _, num := range uniqueEvens {
		newPos := getPosition(num)
		evenTime += calculateDistance(position, newPos)
		position = newPos
	}

	evenCounts := countOccurrences(evenList)
	extraEven := 0
	for _, count := range evenCounts {
		extraEven += 2 * (count - 1)
	}

	uniqueOdds := getUniqueSorted(oddList, false)
	if len(uniqueOdds) > 0 {
		midVal := totalHouses / 2
		if totalHouses%2 == 0 {
			midVal = totalHouses / 2
		} else {
			midVal = (totalHouses + 1) / 2
		}

		var upperGroup, lowerGroup []int
		for _, h := range uniqueOdds {
			if h > midVal {
				upperGroup = append(upperGroup, h)
			} else {
				lowerGroup = append(lowerGroup, h)
			}
		}

		if len(upperGroup) >= len(lowerGroup) {
			uniqueOdds = append(upperGroup, lowerGroup...)
			sortDescending(uniqueOdds)
		} else {
			uniqueOdds = append(upperGroup, lowerGroup...)
			sortAscending(uniqueOdds)
		}
	}

	oddTime := 0
	if len(uniqueOdds) > 0 {
		for _, num := range uniqueOdds {
			newPos := getPosition(num)
			oddTime += calculateDistance(position, newPos)
			position = newPos
		}
	}

	oddCounts := countOccurrences(oddList)
	extraOdd := 0
	for _, count := range oddCounts {
		extraOdd += 2 * (count - 1)
	}

	exitTime := 0
	if len(uniqueEvens) > 0 || len(uniqueOdds) > 0 {
		var finalHouse int
		if len(uniqueOdds) > 0 {
			finalHouse = uniqueOdds[len(uniqueOdds)-1]
		} else {
			finalHouse = uniqueEvens[len(uniqueEvens)-1]
		}

		finalPos := getPosition(finalHouse)
		var maxX int
		if finalPos.Y == 0 {
			if totalHouses%2 == 0 {
				maxX = (totalHouses - 1) / 2
			} else {
				maxX = (totalHouses - 1) / 2
			}
		} else {
			if totalHouses%2 == 0 {
				maxX = totalHouses/2 - 1
			} else {
				maxX = (totalHouses-1)/2 - 1
			}
		}

		leftDist := finalPos.X
		rightDist := maxX - finalPos.X
		if leftDist < rightDist {
			exitTime = leftDist
		} else {
			exitTime = rightDist
		}
	}

	totalTime := evenTime + extraEven + oddTime + extraOdd + exitTime

	allUnique := make(map[int]bool)
	for _, h := range houseNums {
		allUnique[h] = true
	}

	visited := make(map[int]bool)
	for _, h := range uniqueEvens {
		visited[h] = true
	}
	for _, h := range uniqueOdds {
		visited[h] = true
	}

	unvisitedCount := 0
	for h := range allUnique {
		if !visited[h] {
			unvisitedCount++
		}
	}

	return []interface{}{totalTime, unvisitedCount}, nil
}

func getUniqueSorted(slice []int, reverse bool) []int {
	seen := make(map[int]bool)
	var result []int

	for _, item := range slice {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}

	if reverse {
		sortDescending(result)
	} else {
		sortAscending(result)
	}

	return result
}

func countOccurrences(slice []int) map[int]int {
	counts := make(map[int]int)
	for _, item := range slice {
		counts[item]++
	}
	return counts
}

func sortDescending(slice []int) {
	for i := 0; i < len(slice)-1; i++ {
		for j := i + 1; j < len(slice); j++ {
			if slice[i] < slice[j] {
				slice[i], slice[j] = slice[j], slice[i]
			}
		}
	}
}

func sortAscending(slice []int) {
	for i := 0; i < len(slice)-1; i++ {
		for j := i + 1; j < len(slice); j++ {
			if slice[i] > slice[j] {
				slice[i], slice[j] = slice[j], slice[i]
			}
		}
	}
}

func main() {
	var n, s string
	fmt.Scanln(&n)
	fmt.Scanln(&s)

	result, err := computeTotalTime(n, s)
	if err != nil {
		fmt.Println(err)
		return
	}

	if resultSlice, ok := result.([]interface{}); ok {
		fmt.Printf("%v %v\n", resultSlice[0], resultSlice[1])
	} else {
		fmt.Println(result)
	}
}
