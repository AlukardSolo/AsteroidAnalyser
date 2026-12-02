package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/AlukardSolo/AsteroidAnalyser/analyzer"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/asteroids"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Помилка: вкажіть підкоманду (analyze, help або version).")
		return 2
	}

	switch args[0] {
	case "help":
		if len(args) > 1 {
			fmt.Fprintln(os.Stderr, "Помилка: підкоманда help не приймає додаткових параметрів.")
			return 2
		}
		printHelp()
		return 0

	case "version":
		if len(args) > 1 {
			fmt.Fprintln(os.Stderr, "Помилка: підкоманда version не приймає додаткових параметрів.")
			return 2
		}
		fmt.Println("AsteroidAnalyser v1.0.0")
		return 0

	case "analyze":
		return runAnalyze(args[1:])

	default:
		fmt.Fprintf(os.Stderr, "Помилка: невідома підкоманда %q.\n", args[0])
		return 2
	}
}

func runAnalyze(args []string) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() {}

	count := fs.Int("count", 0, "кількість астероїдів (від 5 до 100)")
	subject := fs.String("subject", "", "орбітальний клас астероїдів")
	seed := fs.Int64("seed", 0, "seed для генератора")

	err := fs.Parse(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printHelp()
			return 0
		}
		return 2
	}

	if fs.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "Помилка: зайві аргументи %v\n", fs.Args())
		return 2
	}

	if *count < 5 || *count > 100 {
		fmt.Fprintln(os.Stderr, "Помилка: --count має бути від 5 до 100.")
		return 2
	}

	cleanSubject := strings.TrimSpace(*subject)
	if cleanSubject == "" || len(cleanSubject) > 100 {
		fmt.Fprintln(os.Stderr, "Помилка: --subject не може бути порожнім або довшим за 100 символів.")
		return 2
	}

	seedProvided := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "seed" {
			seedProvided = true
		}
	})

	var values []float64
	if seedProvided {
		values, err = asteroids.GenerateWithSeed(*count, cleanSubject, *seed)
	} else {
		values, err = asteroids.Generate(*count, cleanSubject)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Помилка генерації даних: %v\n", err)
		return 1
	}

	series, err := analyzer.NewAsteroidSeries(analyzer.OrbitalClass(cleanSubject), values)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Помилка перевірки даних: %v\n", err)
		return 1
	}

	printReport(series.Analyze(), values, seedProvided, *seed)
	return 0
}

func printHelp() {
	fmt.Println("AsteroidAnalyser — консольний аналізатор діаметрів астероїдів")
	fmt.Println("Використання:")
	fmt.Println("  go run . analyze --count <5..100> --subject <клас> [--seed <число>]")
	fmt.Println("  go run . help")
	fmt.Println("  go run . version")
}

func printReport(report analyzer.AnalysisReport, values []float64, seedProvided bool, seed int64) {
	fmt.Println("--- Згенеровані дані ---")
	fmt.Printf("Орбітальний клас: %s\n", report.OrbitalClass)
	if seedProvided {
		fmt.Printf("Seed генератора: %d\n", seed)
	}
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
