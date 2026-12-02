package analyzer

import "testing"

func TestNewAsteroidSeries(t *testing.T) {
	tests := []struct {
		name      string
		class     string
		diameters []float64
		wantErr   bool
	}{
		{"коректний набір", "  Apollo  ", []float64{10, 50, 200, 1000, 2000}, false},
		{"порожній клас", "   ", []float64{10, 20, 30, 40, 50}, true},
		{"менше 5 елементів", "Apollo", []float64{10, 20, 30, 40}, true},
		{"більше 100 елементів", "Apollo", make([]float64, 101), true},
		{"діаметр менший за 1.0", "Apollo", []float64{0.5, 20, 30, 40, 50}, true},
		{"діаметр більший за 2000.0", "Apollo", []float64{10, 20, 30, 40, 2000.1}, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			series, err := NewAsteroidSeries(OrbitalClass(tc.class), tc.diameters)
			if (err != nil) != tc.wantErr {
				t.Fatalf("помилка = %v, очікувалося wantErr = %v", err, tc.wantErr)
			}
			if !tc.wantErr && (series.OrbitalClass() != "Apollo" || series.Count() != len(tc.diameters)) {
				t.Errorf("некоректні дані: клас=%q, кількість=%d", series.OrbitalClass(), series.Count())
			}
		})
	}
}

func TestAnalyze(t *testing.T) {
	tests := []struct {
		name       string
		diameters  []float64
		sum        float64
		min        float64
		max        float64
		avg        float64
		categories [4]int
		duplicates []DuplicateStat
	}{
		{
			name:       "усі категорії та повтор",
			diameters:  []float64{10, 60, 250, 1200, 60},
			sum:        1580,
			min:        10,
			max:        1200,
			avg:        316,
			categories: [4]int{1, 2, 1, 1},
			duplicates: []DuplicateStat{{Diameter: 60, Count: 2}},
		},
		{
			name:       "граничні значення без повторів",
			diameters:  []float64{1, 50, 200, 1000, 2000},
			sum:        3251,
			min:        1,
			max:        2000,
			avg:        650.2,
			categories: [4]int{1, 1, 1, 2},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			series, err := NewAsteroidSeries("Amor", tc.diameters)
			if err != nil {
				t.Fatalf("помилка створення: %v", err)
			}

			got := series.Analyze()
			if got.Sum != tc.sum || got.Min != tc.min || got.Max != tc.max || got.Average != tc.avg {
				t.Errorf("статистика = (%.2f, %.2f, %.2f, %.2f), очікувалося (%.2f, %.2f, %.2f, %.2f)",
					got.Sum, got.Min, got.Max, got.Average, tc.sum, tc.min, tc.max, tc.avg)
			}

			for i, want := range tc.categories {
				if got.Categories[i].Count != want {
					t.Errorf("категорія %q = %d, очікувалося %d", got.Categories[i].Name, got.Categories[i].Count, want)
				}
			}

			if len(got.Duplicates) != len(tc.duplicates) {
				t.Fatalf("повторів = %d, очікувалося %d", len(got.Duplicates), len(tc.duplicates))
			}
			for i, want := range tc.duplicates {
				if got.Duplicates[i] != want {
					t.Errorf("повтор[%d] = %+v, очікувалося %+v", i, got.Duplicates[i], want)
				}
			}
		})
	}
}
