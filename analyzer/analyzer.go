package analyzer

import (
	"errors"
	"strings"
)

type OrbitalClass string

type AsteroidSeries struct {
	orbitalClass OrbitalClass
	diameters    []float64
}

type CategoryCount struct {
	Name  string
	Count int
}

type DuplicateStat struct {
	Diameter float64
	Count    int
}

type AnalysisReport struct {
	OrbitalClass OrbitalClass
	Count        int
	Sum          float64
	Min          float64
	Max          float64
	Average      float64
	Categories   []CategoryCount
	Duplicates   []DuplicateStat
}

func NewAsteroidSeries(class OrbitalClass, diameters []float64) (AsteroidSeries, error) {
	trimmedClass := strings.TrimSpace(string(class))
	if trimmedClass == "" {
		return AsteroidSeries{}, errors.New("орбітальний клас не може бути порожнім")
	}
	if len(trimmedClass) > 100 {
		return AsteroidSeries{}, errors.New("орбітальний клас занадто довгий (максимум 100 символів)")
	}

	if len(diameters) < 5 || len(diameters) > 100 {
		return AsteroidSeries{}, errors.New("кількість астероїдів має бути від 5 до 100")
	}

	for _, d := range diameters {
		if !(d >= 1.0 && d <= 2000.0) {
			return AsteroidSeries{}, errors.New("діаметр астероїда має бути в межах від 1.0 до 2000.0 м")
		}
	}

	copied := make([]float64, len(diameters))
	copy(copied, diameters)

	return AsteroidSeries{
		orbitalClass: OrbitalClass(trimmedClass),
		diameters:    copied,
	}, nil
}

func (s AsteroidSeries) OrbitalClass() OrbitalClass {
	return s.orbitalClass
}

func (s AsteroidSeries) Count() int {
	return len(s.diameters)
}

func (s AsteroidSeries) Analyze() AnalysisReport {
	sum, minimum, maximum, average := calculateStats(s.diameters)
	categories := countCategories(s.diameters)
	duplicates := findDuplicates(s.diameters)

	return AnalysisReport{
		OrbitalClass: s.orbitalClass,
		Count:        len(s.diameters),
		Sum:          sum,
		Min:          minimum,
		Max:          maximum,
		Average:      average,
		Categories:   categories,
		Duplicates:   duplicates,
	}
}

func calculateStats(values []float64) (float64, float64, float64, float64) {
	if len(values) == 0 {
		return 0, 0, 0, 0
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
	return sum, minimum, maximum, average
}

func countCategories(values []float64) []CategoryCount {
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

	return []CategoryCount{
		{Name: "Малі (< 50 м)", Count: smallCount},
		{Name: "Середні (50 - 199.9 м)", Count: mediumCount},
		{Name: "Великі (200 - 999.9 м)", Count: largeCount},
		{Name: "Дуже великі (>= 1000 м)", Count: veryLargeCount},
	}
}

func findDuplicates(values []float64) []DuplicateStat {
	counts := make(map[float64]int)
	for _, v := range values {
		counts[v]++
	}

	added := make(map[float64]bool)
	var duplicates []DuplicateStat

	for _, v := range values {
		if counts[v] > 1 && !added[v] {
			duplicates = append(duplicates, DuplicateStat{
				Diameter: v,
				Count:    counts[v],
			})
			added[v] = true
		}
	}

	return duplicates
}
