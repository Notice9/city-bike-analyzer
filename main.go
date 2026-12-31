package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Notice9/city-bike-analyzer/analyzer"
	"github.com/Notice9/city-bike-analyzer/report"
	"github.com/Notice9/city-bike-analyzer/storage"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/bikesharing"
)

const (
	appName    = "city-bike-analyzer"
	appVersion = "2.0.0"
	appVariant = "Варіант 12: Міський велопрокат"
)

const (
	exitOK       = 0
	exitDataErr  = 1
	exitUsageErr = 2
)

const (
	modeOnline  = "online"
	modeOffline = "offline"
)

type deps struct {
	generate func(count int, subject string, hasSeed bool, seed int64) ([]int, error)
	now      func() time.Time
}

func defaultDeps() deps {
	return deps{
		generate: func(count int, subject string, hasSeed bool, seed int64) ([]int, error) {
			if hasSeed {
				return bikesharing.GenerateWithSeed(count, subject, seed)
			}
			return bikesharing.Generate(count, subject)
		},
		now: time.Now,
	}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, defaultDeps()))
}

func run(args []string, stdout, stderr io.Writer, d deps) int {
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
		return runAnalyze(args[1:], stdout, stderr, d)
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

func runAnalyze(args []string, stdout, stderr io.Writer, d deps) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}

	mode := fs.String("mode", modeOnline, "режим роботи: online або offline")
	count := fs.Int("count", 0, "кількість станцій (від 5 до 100)")
	subject := fs.String("subject", "", "назва міста")
	seed := fs.Int64("seed", 0, "необов'язковий seed для відтворюваної генерації")
	savePath := fs.String("save", "", "шлях нового JSON-файла")
	inputPath := fs.String("input", storage.DefaultInput, "шлях до JSON-файла в режимі offline")
	reportPath := fs.String("report", "", "шлях нового HTML-звіту")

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

	activeMode := *mode
	if !seen["mode"] {
		activeMode = modeOnline
	}
	if activeMode != modeOnline && activeMode != modeOffline {
		fmt.Fprintf(stderr, "Помилка: невідомий режим %q (дозволені: online, offline).\n", activeMode)
		return exitUsageErr
	}

	if seen["save"] && strings.TrimSpace(*savePath) == "" {
		fmt.Fprintln(stderr, "Помилка: шлях для --save не може бути порожнім.")
		return exitUsageErr
	}
	if seen["input"] && strings.TrimSpace(*inputPath) == "" {
		fmt.Fprintln(stderr, "Помилка: шлях для --input не може бути порожнім.")
		return exitUsageErr
	}
	if seen["report"] && strings.TrimSpace(*reportPath) == "" {
		fmt.Fprintln(stderr, "Помилка: шлях для --report не може бути порожнім.")
		return exitUsageErr
	}

	if activeMode == modeOnline {
		if seen["input"] {
			fmt.Fprintln(stderr, "Помилка: прапорець --input заборонений у режимі online.")
			return exitUsageErr
		}
		if !seen["count"] {
			fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --count не вказано.")
			return exitUsageErr
		}
		if !seen["subject"] {
			fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --subject не вказано.")
			return exitUsageErr
		}
		if err := analyzer.ValidateCount(*count); err != nil {
			fmt.Fprintf(stderr, "Помилка: %v.\n", err)
			return exitUsageErr
		}
		if _, err := analyzer.ValidateCity(*subject); err != nil {
			fmt.Fprintf(stderr, "Помилка: %v.\n", err)
			return exitUsageErr
		}
		if seen["save"] && seen["report"] && storage.PathsEqual(*savePath, *reportPath) {
			fmt.Fprintln(stderr, "Помилка: шляхи --save і --report не можуть збігатися.")
			return exitUsageErr
		}
	} else {
		if seen["count"] {
			fmt.Fprintln(stderr, "Помилка: прапорець --count заборонений у режимі offline.")
			return exitUsageErr
		}
		if seen["subject"] {
			fmt.Fprintln(stderr, "Помилка: прапорець --subject заборонений у режимі offline.")
			return exitUsageErr
		}
		if seen["seed"] {
			fmt.Fprintln(stderr, "Помилка: прапорець --seed заборонений у режимі offline.")
			return exitUsageErr
		}
		if seen["save"] {
			fmt.Fprintln(stderr, "Помилка: прапорець --save заборонений у режимі offline.")
			return exitUsageErr
		}
	}

	var ds storage.Dataset
	var err error
	if activeMode == modeOnline {
		city, _ := analyzer.ValidateCity(*subject)
		raw, genErr := d.generate(*count, city, seen["seed"], *seed)
		if genErr != nil {
			fmt.Fprintf(stderr, "Помилка генератора даних: %v\n", genErr)
			return exitDataErr
		}
		if len(raw) != *count {
			fmt.Fprintf(stderr, "Помилка: очікувалося %d значень, але отримано %d.\n", *count, len(raw))
			return exitDataErr
		}
		ds, err = storage.NewDataset(city, raw, d.now(), seen["seed"], *seed)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка перевірки даних: %v.\n", err)
			return exitDataErr
		}
	} else {
		ds, err = storage.ReadDatasetFile(*inputPath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка читання даних: %v.\n", err)
			return exitDataErr
		}
	}

	series, err := analyzer.NewBikeSeries(ds.Subject, ds.Values)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка перевірки даних: %v.\n", err)
		return exitDataErr
	}
	bikeReport := series.Analyze()

	var jsonBytes []byte
	if seen["save"] {
		jsonBytes, err = storage.MarshalDataset(ds)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка підготовки JSON: %v.\n", err)
			return exitDataErr
		}
	}

	var htmlBytes []byte
	if seen["report"] {
		view := report.BuildView(bikeReport, report.Meta{
			VariantLabel: appVariant,
			Unit:         ds.Unit,
			Source:       ds.Source,
			RunMode:      activeMode,
			CollectedAt:  ds.CollectedAt,
			GeneratedAt:  d.now(),
			Seed:         ds.Seed,
		})
		htmlBytes, err = report.RenderBytes(view)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка формування HTML-звіту: %v.\n", err)
			return exitDataErr
		}
	}

	savedJSON := false
	if seen["save"] {
		if err := storage.WriteFileExclusive(*savePath, jsonBytes); err != nil {
			fmt.Fprintf(stderr, "Помилка запису JSON: %v.\n", err)
			return exitDataErr
		}
		savedJSON = true
	}

	if seen["report"] {
		if err := storage.WriteFileExclusive(*reportPath, htmlBytes); err != nil {
			if savedJSON {
				fmt.Fprintf(stderr, "Помилка запису HTML: %v. Увага: JSON-файл %q уже створено.\n", err, *savePath)
			} else {
				fmt.Fprintf(stderr, "Помилка запису HTML: %v.\n", err)
			}
			return exitDataErr
		}
	}

	printConsoleReport(stdout, bikeReport, ds, activeMode)
	if seen["save"] {
		fmt.Fprintf(stdout, "\nJSON збережено у файл: %s\n", *savePath)
	}
	if seen["report"] {
		fmt.Fprintf(stdout, "HTML-звіт збережено у файл: %s\n", *reportPath)
	}
	return exitOK
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, "%s — %s\n", appName, appVariant)
	fmt.Fprintln(w, "Показник: доступні велосипеди на станції (int, 0–80)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Використання:")
	fmt.Fprintf(w, "  %s analyze [--mode online] --count <5..100> --subject <місто> [--seed <число>] [--save <json>] [--report <html>]\n", appName)
	fmt.Fprintf(w, "  %s analyze --mode offline [--input <json>] [--report <html>]\n", appName)
	fmt.Fprintf(w, "  %s help\n", appName)
	fmt.Fprintf(w, "  %s version\n", appName)
}

func printAnalyzeUsage(w io.Writer) {
	fmt.Fprintf(w, "Режим online (типовий): %s analyze [--mode online] --count <5..100> --subject <місто> [--seed <число>] [--save <json>] [--report <html>]\n", appName)
	fmt.Fprintf(w, "Режим offline:          %s analyze --mode offline [--input <json>] [--report <html>]\n", appName)
	fmt.Fprintln(w, "Прапорці:")
	fmt.Fprintln(w, "  --mode     режим роботи: online або offline (типовий: online)")
	fmt.Fprintln(w, "  --count    кількість станцій від 5 до 100 (обов'язковий в online)")
	fmt.Fprintln(w, "  --subject  назва міста, непорожня, до 100 символів (обов'язковий в online)")
	fmt.Fprintln(w, "  --seed     ціле число для відтворюваної генерації (необов'язковий в online)")
	fmt.Fprintln(w, "  --save     шлях нового JSON-файла (необов'язковий в online; наявні файли не перезаписуються)")
	fmt.Fprintln(w, "  --input    шлях до вхідного JSON-файла (необов'язковий в offline; типовий: dataset.json)")
	fmt.Fprintln(w, "  --report   шлях нового HTML-звіту (необов'язковий; наявні файли не перезаписуються)")
	fmt.Fprintln(w, "Шляхи обчислюються від поточного робочого каталогу. Наявні файли ніколи не перезаписуються.")
}

func printConsoleReport(w io.Writer, r analyzer.BikeReport, ds storage.Dataset, runMode string) {
	fmt.Fprintf(w, "Режим запуску: %s\n", runMode)
	fmt.Fprintf(w, "Походження набору: %s\n", ds.Source)
	fmt.Fprintf(w, "Час отримання даних: %s\n", ds.CollectedAt.Format(time.RFC3339))
	fmt.Fprintf(w, "Місто: %s\n", r.City)
	if ds.Seed != nil {
		fmt.Fprintf(w, "Seed генерації: %d\n", *ds.Seed)
	}
	fmt.Fprintf(w, "Отримані дані (%d станцій, %s):\n", r.Stats.Count, ds.Unit)
	fmt.Fprint(w, "[")
	for i, v := range r.Values {
		if i > 0 {
			fmt.Fprint(w, ", ")
		}
		fmt.Fprintf(w, "%d", v)
	}
	fmt.Fprintln(w, "]")

	fmt.Fprintln(w, "\nСтатистика:")
	fmt.Fprintf(w, "  Кількість станцій: %d\n", r.Stats.Count)
	fmt.Fprintf(w, "  Загальна кількість велосипедів: %d вело.\n", r.Stats.Sum)
	fmt.Fprintf(w, "  Мінімум: %d вело.\n", r.Stats.Min)
	fmt.Fprintf(w, "  Максимум: %d вело.\n", r.Stats.Max)
	fmt.Fprintf(w, "  Середнє на станцію: %.2f вело.\n", r.Stats.Average)

	fmt.Fprintln(w, "\nКатегорії станцій:")
	totalChecked := 0
	for _, c := range r.Categories {
		totalChecked += c.Count
		fmt.Fprintf(w, "  %-10s: %d\n", c.Category, c.Count)
	}
	fmt.Fprintf(w, "  Контрольна сума частот: %d (збігається: %t)\n", totalChecked, totalChecked == r.Stats.Count)

	fmt.Fprintln(w, "\nПовторювані значення (у порядку першої появи):")
	if !r.HasDuplicates {
		fmt.Fprintln(w, "  Повторів не знайдено.")
		return
	}
	for _, d := range r.Duplicates {
		fmt.Fprintf(w, "  %d вело. — зустрічається %d раз(ів)\n", d.Bikes, d.Frequency)
	}
}
