package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Notice9/city-bike-analyzer/analyzer"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/bikesharing"
)

const (
	appName    = "city-bike-analyzer"
	appVersion = "1.0.0"
	appVariant = "Варіант 12: Міський велопрокат"
)

const (
	exitOK       = 0
	exitDataErr  = 1
	exitUsageErr = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}

	if len(args) == 0 {
		fmt.Fprintln(stderr, "Помилка: не вказано підкоманду.")
		printUsage(stderr)
		return exitUsageErr
	}

	switch args[0] {
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		if len(args) > 1 {
			fmt.Fprintln(stderr, "Помилка: підкоманда help не приймає додаткових аргументів.")
			return exitUsageErr
		}
		printUsage(stdout)
		return exitOK
	case "version":
		if len(args) > 1 {
			fmt.Fprintln(stderr, "Помилка: підкоманда version не приймає додаткових аргументів.")
			return exitUsageErr
		}
		fmt.Fprintf(stdout, "%s %s (%s)\n", appName, appVersion, appVariant)
		return exitOK
	default:
		fmt.Fprintf(stderr, "Помилка: невідома підкоманда %q.\n", args[0])
		printUsage(stderr)
		return exitUsageErr
	}
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}

	count := fs.Int("count", 0, "кількість станцій (від 5 до 100)")
	subject := fs.String("subject", "", "назва міста")
	seed := fs.Int64("seed", 0, "необов'язковий seed для відтворюваної генерації")
	category := fs.String("category", "", "необов'язкова категорія (немає, мало, достатньо, багато)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printAnalyzeUsage(stdout)
			return exitOK
		}
		fmt.Fprintln(stderr, "Помилка: перевірте параметри підкоманди analyze.")
		printAnalyzeUsage(stderr)
		return exitUsageErr
	}

	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "Помилка: зайві позиційні аргументи: %v\n", fs.Args())
		printAnalyzeUsage(stderr)
		return exitUsageErr
	}

	seen := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		seen[f.Name] = true
	})

	if !seen["count"] {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --count не вказано.")
		printAnalyzeUsage(stderr)
		return exitUsageErr
	}
	if !seen["subject"] {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --subject не вказано.")
		printAnalyzeUsage(stderr)
		return exitUsageErr
	}

	if err := analyzer.ValidateCount(*count); err != nil {
		fmt.Fprintf(stderr, "Помилка: %v.\n", err)
		return exitUsageErr
	}

	city, err := analyzer.ValidateCity(*subject)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка: %v.\n", err)
		return exitUsageErr
	}

	var selectedCategory analyzer.StationCategory
	hasCategory := seen["category"]
	if hasCategory {
		selectedCategory, err = analyzer.ParseCategory(*category)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка: %v.\n", err)
			return exitUsageErr
		}
	}

	var raw []int
	if seen["seed"] {
		raw, err = bikesharing.GenerateWithSeed(*count, city, *seed)
	} else {
		raw, err = bikesharing.Generate(*count, city)
	}
	if err != nil {
		fmt.Fprintf(stderr, "Помилка генератора даних: %v\n", err)
		return exitDataErr
	}

	if len(raw) != *count {
		fmt.Fprintf(stderr, "Помилка: очікувалося %d значень, але отримано %d.\n", *count, len(raw))
		return exitDataErr
	}

	series, err := analyzer.NewBikeSeries(city, raw)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка перевірки даних: %v.\n", err)
		return exitDataErr
	}

	report := series.Analyze()
	var stationNumbers []int
	if hasCategory {
		stationNumbers = series.StationNumbersByCategory(selectedCategory)
	}
	printReport(stdout, report, seen["seed"], *seed, hasCategory, selectedCategory, stationNumbers)
	return exitOK
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, "%s — %s\n", appName, appVariant)
	fmt.Fprintln(w, "Показник: доступні велосипеди на станції (int, 0–80)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Використання:")
	fmt.Fprintf(w, "  %s analyze --count <5..100> --subject <місто> [--seed <число>] [--category <категорія>]\n", appName)
	fmt.Fprintf(w, "  %s help\n", appName)
	fmt.Fprintf(w, "  %s version\n", appName)
}

func printAnalyzeUsage(w io.Writer) {
	fmt.Fprintf(w, "Використання: %s analyze --count <5..100> --subject <місто> [--seed <число>] [--category <категорія>]\n", appName)
	fmt.Fprintln(w, "Прапорці:")
	fmt.Fprintln(w, "  --count    кількість станцій від 5 до 100 (обов'язковий)")
	fmt.Fprintln(w, "  --subject  назва міста, непорожня, до 100 символів (обов'язковий)")
	fmt.Fprintln(w, "  --seed     ціле число для відтворюваної генерації (необов'язковий)")
	fmt.Fprintln(w, "  --category фільтр номерів станцій: немає, мало, достатньо, багато (необов'язковий)")
}

func printReport(
	w io.Writer,
	report analyzer.BikeReport,
	hasSeed bool,
	seed int64,
	hasCategory bool,
	selectedCategory analyzer.StationCategory,
	stationNumbers []int,
) {
	fmt.Fprintf(w, "Місто: %s\n", report.City)
	if hasSeed {
		fmt.Fprintf(w, "Режим генерації: фіксований seed (%d)\n", seed)
	}
	fmt.Fprintf(w, "Отримані дані (%d станцій, у велосипедах):\n", report.Stats.Count)
	fmt.Fprint(w, "[")
	for i, v := range report.Values {
		if i > 0 {
			fmt.Fprint(w, ", ")
		}
		fmt.Fprintf(w, "%d", v)
	}
	fmt.Fprintln(w, "]")

	fmt.Fprintln(w, "\nСтатистика:")
	fmt.Fprintf(w, "  Кількість станцій: %d\n", report.Stats.Count)
	fmt.Fprintf(w, "  Загальна кількість велосипедів: %d вело.\n", report.Stats.Sum)
	fmt.Fprintf(w, "  Мінімум: %d вело.\n", report.Stats.Min)
	fmt.Fprintf(w, "  Максимум: %d вело.\n", report.Stats.Max)
	fmt.Fprintf(w, "  Середнє на станцію: %.2f вело.\n", report.Stats.Average)

	fmt.Fprintln(w, "\nКатегорії станцій:")
	totalChecked := 0
	for _, c := range report.Categories {
		totalChecked += c.Count
		fmt.Fprintf(w, "  %-10s: %d\n", c.Category, c.Count)
	}
	fmt.Fprintf(w, "  Контрольна сума частот: %d (збігається: %t)\n", totalChecked, totalChecked == report.Stats.Count)

	fmt.Fprintln(w, "\nПовторювані значення (у порядку першої появи):")
	if !report.HasDuplicates {
		fmt.Fprintln(w, "  Повторів не знайдено.")
	} else {
		for _, d := range report.Duplicates {
			fmt.Fprintf(w, "  %d вело. — зустрічається %d раз(ів)\n", d.Bikes, d.Frequency)
		}
	}

	if hasCategory {
		fmt.Fprintf(w, "\nНомери станцій категорії %q (у початковому порядку, від 1):\n", selectedCategory)
		if len(stationNumbers) == 0 {
			fmt.Fprintln(w, "  Станцій цієї категорії не знайдено.")
			return
		}
		fmt.Print("  ")
		for i, n := range stationNumbers {
			if i > 0 {
				fmt.Fprint(w, ", ")
			}
			fmt.Fprintf(w, "%d", n)
		}
		fmt.Fprintln(w)
	}
}
