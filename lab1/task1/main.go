package main

import (
	"fmt"
	"math"
)

func getPosition(house int) (int, int) {
	if house%2 == 1 {
		return (house - 1) / 2, 0
	}
	return (house - 1) / 2, 1
}

func calculateDistance(p1, p2 [2]int) int {
	dx := int(math.Abs(float64(p1[0] - p2[0])))
	dy := int(math.Abs(float64(p1[1] - p2[1])))
	if dx > dy {
		return dx
	}
	return dy
}

func findTravelDuration(totalHouses, house1, house2 int) interface{} {
	if totalHouses <= 0 {
		return "Ошибка! Количество домов должно быть больше 0."
	}
	if house1 <= 0 || house2 <= 0 || house1 > totalHouses || house2 > totalHouses {
		return "Ошибка! Введите корректные номера домов."
	}
	if house1 == house2 {
		return 1
	}

	start := [2]int{0, 0}
	pos1X, pos1Y := getPosition(house1)
	pos1 := [2]int{pos1X, pos1Y}
	pos2X, pos2Y := getPosition(house2)
	pos2 := [2]int{pos2X, pos2Y}

	var first, second [2]int
	if calculateDistance(start, pos1) < calculateDistance(start, pos2) {
		first, second = pos1, pos2
	} else if calculateDistance(start, pos1) > calculateDistance(start, pos2) {
		first, second = pos2, pos1
	} else {
		if house1 < house2 {
			first, second = pos1, pos2
		} else {
			first, second = pos2, pos1
		}
	}

	timeToFirst := calculateDistance(start, first)
	timeBetween := calculateDistance(first, second)

	var maxX int
	if totalHouses%2 == 1 {
		maxX = (totalHouses - 1) / 2
	} else {
		maxX = (totalHouses / 2) - 1
	}

	exitTime := int(math.Min(float64(int(math.Abs(float64(second[0]-0)))), float64(int(math.Abs(float64(maxX-second[0]))))))

	return timeToFirst + timeBetween + exitTime
}

func main() {
	var N, h1, h2 int
	_, err := fmt.Scan(&N)
	if err != nil {
		fmt.Println("Ошибка! Введите корректные целые числа.")
		return
	}
	_, err = fmt.Scan(&h1)
	if err != nil {
		fmt.Println("Ошибка! Введите корректные целые числа.")
		return
	}
	_, err = fmt.Scan(&h2)
	if err != nil {
		fmt.Println("Ошибка! Введите корректные целые числа.")
		return
	}

	result := findTravelDuration(N, h1, h2)
	fmt.Println(result)
}
