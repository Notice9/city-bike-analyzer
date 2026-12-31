package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/Notice9/city-bike-analyzer/analyzer"
)

const (
	SchemaVersion   = 1
	VariantID       = 12
	SourceGenerator = "generator"
	UnitBikes       = "велосипеди"
	DefaultInput    = "dataset.json"
	MaxFileSize     = 1 << 20
)

type Dataset struct {
	SchemaVersion int
	Variant       int
	Subject       string
	Unit          string
	Source        string
	CollectedAt   time.Time
	Seed          *int64
	Values        []int
}

type AverageReport struct {
	City         string  `json:"city"`
	Average      float64 `json:"average"`
	BelowAverage int     `json:"below_average"`
	EqualAverage int     `json:"equal_average"`
	AboveAverage int     `json:"above_average"`
}

type jsonDataset struct {
	SchemaVersion *int    `json:"schema_version"`
	Variant       *int    `json:"variant"`
	Subject       *string `json:"subject"`
	Unit          *string `json:"unit"`
	Source        *string `json:"source"`
	CollectedAt   *string `json:"collected_at"`
	Seed          *int64  `json:"seed,omitempty"`
	Count         *int    `json:"count"`
	Values        []*int  `json:"values"`
}

func NewDataset(subject string, values []int, collectedAt time.Time, hasSeed bool, seed int64) (Dataset, error) {
	series, err := analyzer.NewBikeSeries(subject, values)
	if err != nil {
		return Dataset{}, err
	}
	if collectedAt.IsZero() {
		return Dataset{}, errors.New("час отримання набору не може бути порожнім")
	}
	var seedPtr *int64
	if hasSeed {
		v := seed
		seedPtr = &v
	}
	return Dataset{
		SchemaVersion: SchemaVersion,
		Variant:       VariantID,
		Subject:       series.City(),
		Unit:          UnitBikes,
		Source:        SourceGenerator,
		CollectedAt:   collectedAt,
		Seed:          seedPtr,
		Values:        series.Values(),
	}, nil
}

func MarshalDataset(ds Dataset) ([]byte, error) {
	series, err := analyzer.NewBikeSeries(ds.Subject, ds.Values)
	if err != nil {
		return nil, err
	}
	if ds.CollectedAt.IsZero() {
		return nil, errors.New("час отримання набору не може бути порожнім")
	}
	vals := series.Values()
	rawVals := make([]*int, len(vals))
	for i := range vals {
		v := vals[i]
		rawVals[i] = &v
	}
	schemaVer := SchemaVersion
	variant := VariantID
	subject := series.City()
	unit := UnitBikes
	source := SourceGenerator
	collected := ds.CollectedAt.Format(time.RFC3339)
	count := len(vals)

	payload := jsonDataset{
		SchemaVersion: &schemaVer,
		Variant:       &variant,
		Subject:       &subject,
		Unit:          &unit,
		Source:        &source,
		CollectedAt:   &collected,
		Seed:          ds.Seed,
		Count:         &count,
		Values:        rawVals,
	}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("не вдалося серіалізувати JSON: %w", err)
	}
	data = append(data, '\n')
	return data, nil
}

func MarshalAverageReport(city string, average float64, comp analyzer.AverageComparison) ([]byte, error) {
	payload := AverageReport{
		City:         city,
		Average:      average,
		BelowAverage: comp.BelowAverage,
		EqualAverage: comp.EqualAverage,
		AboveAverage: comp.AboveAverage,
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("не вдалося серіалізувати JSON-звіт: %w", err)
	}
	data = append(data, '\n')
	return data, nil
}

func DecodeDataset(r io.Reader) (Dataset, error) {
	limited := io.LimitReader(r, MaxFileSize+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return Dataset{}, fmt.Errorf("помилка читання потоку даних: %w", err)
	}
	if len(data) > MaxFileSize {
		return Dataset{}, fmt.Errorf("файл перевищує дозволений розмір %d байтів (1 MiB)", MaxFileSize)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return Dataset{}, errors.New("JSON-файл порожній")
	}

	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()

	var raw jsonDataset
	if err := dec.Decode(&raw); err != nil {
		return Dataset{}, fmt.Errorf("некоректний JSON: %w", err)
	}

	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return Dataset{}, errors.New("очікується один JSON-документ без зайвого тексту")
	}

	if raw.SchemaVersion == nil {
		return Dataset{}, errors.New("відсутнє обов'язкове поле schema_version")
	}
	if *raw.SchemaVersion != SchemaVersion {
		return Dataset{}, fmt.Errorf("непідтримувана версія схеми: %d (очікується %d)", *raw.SchemaVersion, SchemaVersion)
	}
	if raw.Variant == nil {
		return Dataset{}, errors.New("відсутнє обов'язкове поле variant")
	}
	if *raw.Variant != VariantID {
		return Dataset{}, fmt.Errorf("невідповідний варіант: %d (очікується %d)", *raw.Variant, VariantID)
	}
	if raw.Subject == nil {
		return Dataset{}, errors.New("відсутнє обов'язкове поле subject")
	}
	if raw.Unit == nil {
		return Dataset{}, errors.New("відсутнє обов'язкове поле unit")
	}
	if *raw.Unit != UnitBikes {
		return Dataset{}, fmt.Errorf("невідома одиниця вимірювання %q (очікується %q)", *raw.Unit, UnitBikes)
	}
	if raw.Source == nil {
		return Dataset{}, errors.New("відсутнє обов'язкове поле source")
	}
	if *raw.Source != SourceGenerator {
		return Dataset{}, fmt.Errorf("невідоме походження даних %q (очікується %q)", *raw.Source, SourceGenerator)
	}
	if raw.CollectedAt == nil {
		return Dataset{}, errors.New("відсутнє обов'язкове поле collected_at")
	}
	parsedTime, err := time.Parse(time.RFC3339, *raw.CollectedAt)
	if err != nil {
		return Dataset{}, fmt.Errorf("некоректний час collected_at (%q), потрібен формат RFC 3339: %w", *raw.CollectedAt, err)
	}
	if raw.Values == nil {
		return Dataset{}, errors.New("відсутнє обов'язкове поле values")
	}

	values := make([]int, len(raw.Values))
	for i, ptr := range raw.Values {
		if ptr == nil {
			return Dataset{}, fmt.Errorf("значення #%d не може бути null", i+1)
		}
		values[i] = *ptr
	}

	if raw.Count != nil && *raw.Count != len(values) {
		return Dataset{}, fmt.Errorf("поле count (%d) не збігається з довжиною values (%d)", *raw.Count, len(values))
	}

	series, err := analyzer.NewBikeSeries(*raw.Subject, values)
	if err != nil {
		return Dataset{}, err
	}

	return Dataset{
		SchemaVersion: *raw.SchemaVersion,
		Variant:       *raw.Variant,
		Subject:       series.City(),
		Unit:          *raw.Unit,
		Source:        *raw.Source,
		CollectedAt:   parsedTime,
		Seed:          raw.Seed,
		Values:        series.Values(),
	}, nil
}

func ReadDatasetFile(path string) (Dataset, error) {
	if strings.TrimSpace(path) == "" {
		return Dataset{}, errors.New("шлях до вхідного файла не може бути порожнім")
	}
	f, err := os.Open(path)
	if err != nil {
		return Dataset{}, fmt.Errorf("не вдалося відкрити файл %q: %w", path, err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return Dataset{}, fmt.Errorf("не вдалося отримати інформацію про файл %q: %w", path, err)
	}
	if info.IsDir() {
		return Dataset{}, fmt.Errorf("шлях %q вказує на каталог, а не на файл", path)
	}

	ds, err := DecodeDataset(f)
	if err != nil {
		return Dataset{}, fmt.Errorf("файл %q: %w", path, err)
	}
	return ds, nil
}

func WriteFileExclusive(path string, content []byte) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("шлях вихідного файла не може бути порожнім")
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("не вдалося створити файл %q: %w", path, err)
	}

	n, writeErr := f.Write(content)
	if writeErr == nil && n != len(content) {
		writeErr = io.ErrShortWrite
	}
	closeErr := f.Close()

	if writeErr != nil || closeErr != nil {
		baseErr := writeErr
		if baseErr == nil {
			baseErr = closeErr
		}
		if rmErr := os.Remove(path); rmErr != nil {
			return fmt.Errorf("не вдалося записати файл %q: %w (помилка видалення неповного файла: %v)", path, baseErr, rmErr)
		}
		return fmt.Errorf("не вдалося записати файл %q: %w", path, baseErr)
	}
	return nil
}

func PathsEqual(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Clean(absA), filepath.Clean(absB))
	}
	return filepath.Clean(absA) == filepath.Clean(absB)
}
