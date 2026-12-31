package analyzer

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	MinCount   = 5
	MaxCount   = 100
	MinBikes   = 0
	MaxBikes   = 80
	MaxCityLen = 100
)

type StationCategory string

const (
	CategoryNone   StationCategory = "немає"
	CategoryLow    StationCategory = "мало"
	CategoryEnough StationCategory = "достатньо"
	CategoryMany   StationCategory = "багато"
)

func CategoryOrder() []StationCategory {
	return []StationCategory{
		CategoryNone,
		CategoryLow,
		CategoryEnough,
		CategoryMany,
	}
}

func ParseCategory(raw string) (StationCategory, error) {
	trimmed := strings.TrimSpace(raw)
	for _, cat := range CategoryOrder() {
		if trimmed == string(cat) {
			return cat, nil
		}
	}
	return "", fmt.Errorf("невідома категорія %q (дозволені: немає, мало, достатньо, багато)", trimmed)
}

func ClassifyBikes(bikes int) (StationCategory, error) {
	if bikes < MinBikes || bikes > MaxBikes {
		return "", fmt.Errorf("значення %d виходить за межі %d–%d", bikes, MinBikes, MaxBikes)
	}
	switch {
	case bikes == 0:
		return CategoryNone, nil
	case bikes <= 5:
		return CategoryLow, nil
	case bikes <= 25:
		return CategoryEnough, nil
	default:
		return CategoryMany, nil
	}
}

func ValidateCount(count int) error {
	if count < MinCount || count > MaxCount {
		return fmt.Errorf("кількість станцій має бути в межах від %d до %d (отримано %d)", MinCount, MaxCount, count)
	}
	return nil
}

func ValidateCity(raw string) (string, error) {
	city := strings.TrimSpace(raw)
	if city == "" {
		return "", fmt.Errorf("назва міста не може бути порожньою")
	}
	if utf8.RuneCountInString(city) > MaxCityLen {
		return "", fmt.Errorf("назва міста задовга: максимум %d символів", MaxCityLen)
	}
	return city, nil
}

type BikeSeries struct {
	city  string
	bikes []int
}

func NewBikeSeries(rawCity string, bikes []int) (BikeSeries, error) {
	city, err := ValidateCity(rawCity)
	if err != nil {
		return BikeSeries{}, err
	}
	if err := ValidateCount(len(bikes)); err != nil {
		return BikeSeries{}, err
	}
	copied := make([]int, len(bikes))
	for i, v := range bikes {
		if v < MinBikes || v > MaxBikes {
			return BikeSeries{}, fmt.Errorf("значення #%d (%d) виходить за межі %d–%d", i+1, v, MinBikes, MaxBikes)
		}
		copied[i] = v
	}
	return BikeSeries{
		city:  city,
		bikes: copied,
	}, nil
}

func (s BikeSeries) City() string {
	return s.city
}

func (s BikeSeries) Values() []int {
	copied := make([]int, len(s.bikes))
	copy(copied, s.bikes)
	return copied
}

type BikeStats struct {
	Count   int
	Sum     int
	Min     int
	Max     int
	Average float64
}

type CategoryCount struct {
	Category StationCategory
	Count    int
}

type DuplicateEntry struct {
	Bikes     int
	Frequency int
}

type AverageComparison struct {
	BelowAverage int
	EqualAverage int
	AboveAverage int
}

type BikeReport struct {
	City          string
	Values        []int
	Stats         BikeStats
	Categories    []CategoryCount
	Duplicates    []DuplicateEntry
	HasDuplicates bool
}

func (s BikeSeries) ComputeStats() BikeStats {
	sum := s.bikes[0]
	minVal := s.bikes[0]
	maxVal := s.bikes[0]
	for i := 1; i < len(s.bikes); i++ {
		v := s.bikes[i]
		sum += v
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}
	return BikeStats{
		Count:   len(s.bikes),
		Sum:     sum,
		Min:     minVal,
		Max:     maxVal,
		Average: float64(sum) / float64(len(s.bikes)),
	}
}

func (s BikeSeries) CompareToAverage() AverageComparison {
	stats := s.ComputeStats()
	var result AverageComparison
	for _, v := range s.bikes {
		scaled := v * stats.Count
		switch {
		case scaled < stats.Sum:
			result.BelowAverage++
		case scaled == stats.Sum:
			result.EqualAverage++
		default:
			result.AboveAverage++
		}
	}
	return result
}

func (s BikeSeries) CountCategories() []CategoryCount {
	order := CategoryOrder()
	counts := make(map[StationCategory]int, len(order))
	for _, cat := range order {
		counts[cat] = 0
	}
	for _, v := range s.bikes {
		cat, _ := ClassifyBikes(v)
		counts[cat]++
	}
	result := make([]CategoryCount, 0, len(order))
	for _, cat := range order {
		result = append(result, CategoryCount{
			Category: cat,
			Count:    counts[cat],
		})
	}
	return result
}

func (s BikeSeries) StationNumbersByCategory(target StationCategory) []int {
	numbers := make([]int, 0)
	for i, v := range s.bikes {
		cat, _ := ClassifyBikes(v)
		if cat == target {
			numbers = append(numbers, i+1)
		}
	}
	return numbers
}

func (s BikeSeries) FindDuplicates() []DuplicateEntry {
	freq := make(map[int]int, len(s.bikes))
	for _, v := range s.bikes {
		freq[v]++
	}
	seen := make(map[int]bool, len(s.bikes))
	duplicates := make([]DuplicateEntry, 0)
	for _, v := range s.bikes {
		if freq[v] > 1 && !seen[v] {
			seen[v] = true
			duplicates = append(duplicates, DuplicateEntry{
				Bikes:     v,
				Frequency: freq[v],
			})
		}
	}
	return duplicates
}

func (s BikeSeries) Analyze() BikeReport {
	duplicates := s.FindDuplicates()
	return BikeReport{
		City:          s.City(),
		Values:        s.Values(),
		Stats:         s.ComputeStats(),
		Categories:    s.CountCategories(),
		Duplicates:    duplicates,
		HasDuplicates: len(duplicates) > 0,
	}
}
