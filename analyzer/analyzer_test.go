package analyzer

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestNewBikeSeries(t *testing.T) {
	tests := []struct {
		name    string
		city    string
		bikes   []int
		wantErr bool
	}{
		{name: "valid static dataset", city: " Вінниця ", bikes: []int{0, 5, 10, 25, 30}, wantErr: false},
		{name: "empty slice", city: "Вінниця", bikes: []int{}, wantErr: true},
		{name: "too few stations", city: "Вінниця", bikes: []int{1, 2, 3, 4}, wantErr: true},
		{name: "too many stations", city: "Вінниця", bikes: make([]int, MaxCount+1), wantErr: true},
		{name: "negative value", city: "Вінниця", bikes: []int{0, -1, 5, 10, 20}, wantErr: true},
		{name: "value above maximum", city: "Вінниця", bikes: []int{0, 5, 10, 20, 81}, wantErr: true},
		{name: "blank city", city: "   ", bikes: []int{0, 5, 10, 20, 30}, wantErr: true},
		{name: "city too long", city: strings.Repeat("а", MaxCityLen+1), bikes: []int{0, 5, 10, 20, 30}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewBikeSeries(tc.city, tc.bikes)
			if tc.wantErr && err == nil {
				t.Fatalf("очікувалась помилка, але отримано nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("неочікувана помилка: %v", err)
			}
			if !tc.wantErr && got.City() != strings.TrimSpace(tc.city) {
				t.Fatalf("очікувалось місто %q, отримано %q", strings.TrimSpace(tc.city), got.City())
			}
		})
	}
}

func TestParseCategory(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    StationCategory
		wantErr bool
	}{
		{name: "none", raw: "немає", want: CategoryNone},
		{name: "low trimmed", raw: "  мало  ", want: CategoryLow},
		{name: "enough", raw: "достатньо", want: CategoryEnough},
		{name: "many", raw: "багато", want: CategoryMany},
		{name: "empty", raw: "", wantErr: true},
		{name: "unknown", raw: "середньо", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseCategory(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("для %q очікувалась помилка, отримано nil", tc.raw)
				}
				return
			}
			if err != nil {
				t.Fatalf("для %q неочікувана помилка: %v", tc.raw, err)
			}
			if got != tc.want {
				t.Fatalf("для %q очікувалась категорія %q, отримано %q", tc.raw, tc.want, got)
			}
		})
	}
}

func TestClassifyBikesBoundaries(t *testing.T) {
	tests := []struct {
		name    string
		bikes   int
		want    StationCategory
		wantErr bool
	}{
		{name: "below zero", bikes: -1, wantErr: true},
		{name: "zero none", bikes: 0, want: CategoryNone},
		{name: "one low", bikes: 1, want: CategoryLow},
		{name: "five low", bikes: 5, want: CategoryLow},
		{name: "six enough", bikes: 6, want: CategoryEnough},
		{name: "twenty five enough", bikes: 25, want: CategoryEnough},
		{name: "twenty six many", bikes: 26, want: CategoryMany},
		{name: "eighty many", bikes: 80, want: CategoryMany},
		{name: "above eighty", bikes: 81, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ClassifyBikes(tc.bikes)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("для %d очікувалась помилка, отримано nil", tc.bikes)
				}
				return
			}
			if err != nil {
				t.Fatalf("для %d неочікувана помилка: %v", tc.bikes, err)
			}
			if got != tc.want {
				t.Fatalf("для %d очікувалась категорія %q, отримано %q", tc.bikes, tc.want, got)
			}
		})
	}
}

func TestBikeSeriesAnalyze(t *testing.T) {
	tests := []struct {
		name       string
		bikes      []int
		wantStats  BikeStats
		wantCats   []CategoryCount
		wantDups   []DuplicateEntry
		wantHasDup bool
	}{
		{
			name:  "boundaries without duplicates",
			bikes: []int{0, 1, 5, 6, 25, 26, 80},
			wantStats: BikeStats{
				Count:   7,
				Sum:     143,
				Min:     0,
				Max:     80,
				Average: 143.0 / 7.0,
			},
			wantCats: []CategoryCount{
				{Category: CategoryNone, Count: 1},
				{Category: CategoryLow, Count: 2},
				{Category: CategoryEnough, Count: 2},
				{Category: CategoryMany, Count: 2},
			},
			wantDups:   []DuplicateEntry{},
			wantHasDup: false,
		},
		{
			name:  "multiple duplicates in first appearance order",
			bikes: []int{10, 0, 10, 30, 0, 10},
			wantStats: BikeStats{
				Count:   6,
				Sum:     60,
				Min:     0,
				Max:     30,
				Average: 10.0,
			},
			wantCats: []CategoryCount{
				{Category: CategoryNone, Count: 2},
				{Category: CategoryLow, Count: 0},
				{Category: CategoryEnough, Count: 3},
				{Category: CategoryMany, Count: 1},
			},
			wantDups: []DuplicateEntry{
				{Bikes: 10, Frequency: 3},
				{Bikes: 0, Frequency: 2},
			},
			wantHasDup: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			series, err := NewBikeSeries("Вінниця", tc.bikes)
			if err != nil {
				t.Fatalf("неочікувана помилка конструктора: %v", err)
			}
			got := series.Analyze()
			if got.Stats.Count != tc.wantStats.Count ||
				got.Stats.Sum != tc.wantStats.Sum ||
				got.Stats.Min != tc.wantStats.Min ||
				got.Stats.Max != tc.wantStats.Max ||
				math.Abs(got.Stats.Average-tc.wantStats.Average) > 1e-9 {
				t.Fatalf("статистика: очікувалось %+v, отримано %+v", tc.wantStats, got.Stats)
			}
			if !reflect.DeepEqual(got.Categories, tc.wantCats) {
				t.Fatalf("категорії: очікувалось %+v, отримано %+v", tc.wantCats, got.Categories)
			}
			if got.HasDuplicates != tc.wantHasDup {
				t.Fatalf("HasDuplicates: очікувалось %t, отримано %t", tc.wantHasDup, got.HasDuplicates)
			}
			if !reflect.DeepEqual(got.Duplicates, tc.wantDups) {
				t.Fatalf("повтори: очікувалось %+v, отримано %+v", tc.wantDups, got.Duplicates)
			}
		})
	}
}

func TestStationNumbersByCategory(t *testing.T) {
	series, err := NewBikeSeries("Вінниця", []int{10, 0, 4, 30, 0, 2, 10})
	if err != nil {
		t.Fatalf("неочікувана помилка: %v", err)
	}
	tests := []struct {
		name     string
		category StationCategory
		want     []int
	}{
		{name: "none", category: CategoryNone, want: []int{2, 5}},
		{name: "low", category: CategoryLow, want: []int{3, 6}},
		{name: "enough", category: CategoryEnough, want: []int{1, 7}},
		{name: "many", category: CategoryMany, want: []int{4}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := series.StationNumbersByCategory(tc.category)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("для %q очікувалось %v, отримано %v", tc.category, tc.want, got)
			}
		})
	}

	noZeroSeries, err := NewBikeSeries("Вінниця", []int{1, 2, 3, 4, 5})
	if err != nil {
		t.Fatalf("неочікувана помилка: %v", err)
	}
	gotEmpty := noZeroSeries.StationNumbersByCategory(CategoryNone)
	if len(gotEmpty) != 0 {
		t.Fatalf("очікувався порожній зріз, отримано %v", gotEmpty)
	}
}

func TestBikeSeriesDefensiveCopy(t *testing.T) {
	input := []int{1, 2, 3, 4, 5}
	series, err := NewBikeSeries("Вінниця", input)
	if err != nil {
		t.Fatalf("неочікувана помилка: %v", err)
	}
	input[0] = 99
	vals := series.Values()
	vals[1] = 88
	got := series.Values()
	want := []int{1, 2, 3, 4, 5}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("очікувались незмінені дані %v, отримано %v", want, got)
	}
}
