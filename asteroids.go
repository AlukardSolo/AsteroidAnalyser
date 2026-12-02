package main

import (
	"fmt"
	"strconv"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/asteroids"
)

func main() {
	var countText string
	var orbitalClass string
	var seedText string

	fmt.Print("Введіть кількість астероїдів (від 5 до 100): ")
	_, err := fmt.Scanln(&countText)
	if err != nil {
		if countText == "" {
			fmt.Println("Помилка: рядок не може бути порожнім")
		} else {
			fmt.Println("Помилка: кількість астероїдів має бути цілим числом.")
		}
		return
	}

	count, err := strconv.Atoi(countText)
	if err != nil {
		fmt.Println("Помилка: число має бути цілим.")
		return
	}

	if count < 5 || count > 100 {
		fmt.Println("Помилка: кількість астероїдів має бути від 5 до 100.")
		return
	}

	fmt.Print("Введіть орбітальний клас (наприклад, Apollo): ")
	_, err = fmt.Scanln(&orbitalClass)
	if err != nil || orbitalClass == "" {
		if orbitalClass == "" {
			fmt.Println("Помилка: рядок не може бути порожнім")
		} else {
			fmt.Println("Помилка: введіть одне слово без пробілів.")
		}
		return
	}

	fmt.Print("Введіть seed для генератора (ціле число): ")
	_, err = fmt.Scanln(&seedText)
	if err != nil {
		if seedText == "" {
			fmt.Println("Помилка: рядок не може бути порожнім")
		} else {
			fmt.Println("Помилка: seed має бути цілим числом.")
		}
		return
	}

	seed, err := strconv.ParseInt(seedText, 10, 64)
	if err != nil {
		fmt.Println("Помилка: seed має бути цілим числом.")
		return
	}

	values, err := asteroids.GenerateWithSeed(count, orbitalClass, seed)
	if err != nil {
		fmt.Println("Помилка генерації даних:", err)
		return
	}

	fmt.Println("\n--- Згенеровані дані ---")
	fmt.Printf("Орбітальний клас: %s\n", orbitalClass)
	fmt.Printf("Seed генератора: %d\n", seed)
	fmt.Printf("Діаметри астероїдів (м): %v\n", values)

	if len(values) == 0 {
		fmt.Println("Зріз порожній.")
		return
	}

	minimum := values[0]
	maximum := values[0]
	sum := 0.0

	for _, v := range values {
		if v < minimum {
			minimum = v
		}
		if v > maximum {
			maximum = v
		}
		sum += v
	}

	average := sum / float64(len(values))

	fmt.Println("\n--- Результати обчислень ---")
	fmt.Printf("Проміжна сума діаметрів: %.2f м\n", sum)
	fmt.Printf("Мінімальний діаметр: %.2f м\n", minimum)
	fmt.Printf("Максимальний діаметр: %.2f м\n", maximum)
	fmt.Printf("Середній діаметр: %.2f м\n", average)

	smallCount := 0
	mediumCount := 0
	largeCount := 0
	veryLargeCount := 0

	for _, v := range values {
		switch {
		case v < 50.0:
			smallCount++
		case v < 200.0:
			mediumCount++
		case v < 1000.0:
			largeCount++
		default:
			veryLargeCount++
		}
	}

	fmt.Println("\n--- Категорії розмірів ---")
	fmt.Printf("Малі (< 50 м): %d\n", smallCount)
	fmt.Printf("Середні (50 - 199.9 м): %d\n", mediumCount)
	fmt.Printf("Великі (200 - 999.9 м): %d\n", largeCount)
	fmt.Printf("Дуже великі (>= 1000 м): %d\n", veryLargeCount)

	nestedDuplicates := 0
	for i := 0; i < len(values); i++ {
		for j := i + 1; j < len(values); j++ {
			if values[i] == values[j] {
				nestedDuplicates++
				break
			}
		}
	}

	countsMap := make(map[float64]int)
	for _, v := range values {
		countsMap[v]++
	}

	mapDuplicates := 0
	for _, freq := range countsMap {
		if freq > 1 {
			mapDuplicates += freq - 1
		}
	}

	fmt.Println("\n--- Аналіз повторів ---")
	fmt.Printf("Кількість повторюваних значень (вкладені цикли): %d\n", nestedDuplicates)
	fmt.Printf("Кількість повторюваних значень (через map): %d\n", mapDuplicates)

	inRange := true
	for _, v := range values {
		if v < 1.0 || v > 2000.0 {
			inRange = false
			break
		}
	}

	fmt.Println("\n--- Перевірка діапазону (1 - 2000 м) ---")
	if inRange {
		fmt.Println("Усі значення знаходяться в межах дозволеного діапазону.")
	} else {
		fmt.Println("УВАГА: Знайдено значення поза межами діапазону!")
	}

	var limit float64
	fmt.Print("Введіть діаметр астероїда: ")
	_, err = fmt.Scanln(&limit)
	if err != nil {
		fmt.Println("Помилка: потрібно ввести число.")
		return
	}

	var smallerAsteroids []float64
	for _, v := range values {
		if v < limit {
			smallerAsteroids = append(smallerAsteroids, v)
		}
	}

	if len(smallerAsteroids) == 0 {
		fmt.Println("Астероїдів, менших за вказаний немає.")
		return
	}

	smallest := smallerAsteroids[0]
	for _, v := range smallerAsteroids {
		if v < smallest {
			smallest = v
		}
	}

	fmt.Println("Менші астероїди:", smallerAsteroids)
	fmt.Printf("Найменший з них: %.2f м\n", smallest)

}
