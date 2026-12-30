package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/bikesharing"
)

const (
	minCount = 5
	maxCount = 100
	minBikes = 0
	maxBikes = 80
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Лабораторна робота № 2. Консольний аналізатор даних")
	fmt.Println("Варіант 12: Міський велопрокат")
	fmt.Println("Показник: доступні велосипеди на станції (int, шт.)")
	fmt.Printf("Діапазон значень: %d–%d велосипедів\n", minBikes, maxBikes)
	fmt.Println("Категорії: немає (0); мало (1–5); достатньо (6–25); багато (понад 25)")
	fmt.Println()

	fmt.Printf("Введіть кількість станцій (%d–%d): ", minCount, maxCount)
	countLine, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Помилка зчитування кількості:", err)
		return
	}
	countStr := strings.TrimSpace(countLine)
	count, err := strconv.Atoi(countStr)
	if err != nil {
		fmt.Println("Помилка: кількість має бути цілим числом.")
		return
	}
	if count < minCount || count > maxCount {
		fmt.Printf("Помилка: кількість має бути в межах від %d до %d (введено %d).\n", minCount, maxCount, count)
		return
	}

	fmt.Print("Введіть назву міста (наприклад, New York): ")
	cityLine, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Помилка зчитування назви міста:", err)
		return
	}
	city := strings.TrimSpace(cityLine)
	if city == "" {
		fmt.Println("Помилка: назва міста не може бути порожньою.")
		return
	}

	data, err := bikesharing.Generate(count, city)
	if err != nil {
		fmt.Println("Помилка генератора даних:", err)
		return
	}

	if len(data) != count {
		fmt.Printf("Помилка: очікувалося %d значень, але отримано %d.\n", count, len(data))
		return
	}
	for i, v := range data {
		if v < minBikes || v > maxBikes {
			fmt.Printf("Помилка: значення #%d (%d) виходить за межі %d–%d.\n", i+1, v, minBikes, maxBikes)
			return
		}
	}

	fmt.Printf("\nМісто: %s\n", city)
	fmt.Printf("Отримані дані (%d станцій, у велосипедах):\n", len(data))
	fmt.Print("[")
	for i, v := range data {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Printf("%d", v)
	}
	fmt.Println("]")

	sum := data[0]
	minVal := data[0]
	maxVal := data[0]
	for i := 1; i < len(data); i++ {
		sum += data[i]
		if data[i] < minVal {
			minVal = data[i]
		}
		if data[i] > maxVal {
			maxVal = data[i]
		}
	}
	avg := float64(sum) / float64(len(data))

	fmt.Println("\nСтатистика:")
	fmt.Printf("  Кількість станцій: %d\n", len(data))
	fmt.Printf("  Загальна кількість велосипедів: %d вело.\n", sum)
	fmt.Printf("  Мінімум: %d вело.\n", minVal)
	fmt.Printf("  Максимум: %d вело.\n", maxVal)
	fmt.Printf("  Середнє на станцію: %.2f вело.\n", avg)

	categoryOrder := []string{"немає", "мало", "достатньо", "багато"}
	categories := make(map[string]int)
	for _, cat := range categoryOrder {
		categories[cat] = 0
	}

	for _, v := range data {
		switch {
		case v == 0:
			categories["немає"]++
		case v >= 1 && v <= 5:
			categories["мало"]++
		case v >= 6 && v <= 25:
			categories["достатньо"]++
		default:
			categories["багато"]++
		}
	}

	fmt.Println("\nКатегорії станцій:")
	totalChecked := 0
	for _, cat := range categoryOrder {
		cnt := categories[cat]
		totalChecked += cnt
		fmt.Printf("  %-10s: %d\n", cat, cnt)
	}
	fmt.Printf("  Контрольна сума частот: %d (збігається: %t)\n", totalChecked, totalChecked == len(data))

	hasDupBrute := false
	for i := 0; i < len(data); i++ {
		for j := i + 1; j < len(data); j++ {
			if data[i] == data[j] {
				hasDupBrute = true
				break
			}
		}
		if hasDupBrute {
			break
		}
	}

	freq := make(map[int]int)
	for _, v := range data {
		freq[v]++
	}

	hasDupMap := false
	printed := make(map[int]bool)
	fmt.Println("\nПовторювані значення (у порядку першої появи):")
	for _, v := range data {
		if freq[v] > 1 && !printed[v] {
			hasDupMap = true
			printed[v] = true
			fmt.Printf("  %d вело. — зустрічається %d раз(ів)\n", v, freq[v])
		}
	}
	if !hasDupMap {
		fmt.Println("  Повторів не знайдено.")
	}

	fmt.Printf("\nПеревірка наявності повторів:\n")
	fmt.Printf("  Повний перебір O(n²): %t\n", hasDupBrute)
	fmt.Printf("  Частотний map O(n):   %t\n", hasDupMap)
	fmt.Printf("  Висновки збігаються:  %t\n", hasDupBrute == hasDupMap)
}
