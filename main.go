package main

import (
	"fmt"
	"strconv"

	"github.com/AlukardSolo/AsteroidAnalyser/analyzer"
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

	series, err := analyzer.NewAsteroidSeries(analyzer.OrbitalClass(orbitalClass), values)
	if err != nil {
		fmt.Println("Помилка перевірки даних:", err)
		return
	}

	report := series.Analyze()

	fmt.Println("\n--- Згенеровані дані ---")
	fmt.Printf("Орбітальний клас: %s\n", report.OrbitalClass)
	fmt.Printf("Seed генератора: %d\n", seed)
	fmt.Printf("Діаметри астероїдів (м): %v\n", values)

	fmt.Println("\n--- Результати обчислень ---")
	fmt.Printf("Кількість астероїдів: %d\n", report.Count)
	fmt.Printf("Проміжна сума діаметрів: %.2f м\n", report.Sum)
	fmt.Printf("Мінімальний діаметр: %.2f м\n", report.Min)
	fmt.Printf("Максимальний діаметр: %.2f м\n", report.Max)
	fmt.Printf("Середній діаметр: %.2f м\n", report.Average)

	fmt.Println("\n--- Категорії розмірів ---")
	for _, cat := range report.Categories {
		fmt.Printf("%s: %d\n", cat.Name, cat.Count)
	}

	fmt.Println("\n--- Аналіз повторів ---")
	if len(report.Duplicates) == 0 {
		fmt.Println("Повторюваних значень не знайдено.")
	} else {
		for _, dup := range report.Duplicates {
			fmt.Printf("Діаметр %.2f м — повторюється %d раз(ів)\n", dup.Diameter, dup.Count)
		}
	}
}
