package report

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/Notice9/city-bike-analyzer/analyzer"
)

func TestRenderContainsContentAndEscapesUntrustedText(t *testing.T) {
	t0 := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	t1 := time.Date(2026, 12, 31, 9, 5, 0, 0, time.UTC)
	seed := int64(42)

	payload := `<b>Тест</b> & "дані" <script>document.title='НЕБЕЗПЕЧНО'</script>`
	series, err := analyzer.NewBikeSeries(payload, []int{1, 2, 3, 4, 5})
	if err != nil {
		t.Fatalf("NewBikeSeries error: %v", err)
	}
	view := BuildView(series.Analyze(), Meta{
		VariantLabel: "Варіант 12: Міський велопрокат",
		Unit:         "велосипеди",
		Source:       "generator",
		RunMode:      "offline",
		CollectedAt:  t0,
		GeneratedAt:  t1,
		Seed:         &seed,
	})

	var buf bytes.Buffer
	if err := Render(&buf, view); err != nil {
		t.Fatalf("Render error: %v", err)
	}
	html := buf.String()

	if strings.Contains(html, "<script>") {
		t.Fatalf("raw <script> tag must not appear in rendered HTML")
	}
	if !strings.Contains(html, "&lt;b&gt;Тест&lt;/b&gt;") {
		t.Fatalf("expected escaped bold tag in HTML")
	}
	if !strings.Contains(html, "Повторів у наборі не знайдено.") {
		t.Fatalf("expected empty duplicates message")
	}
	if !strings.Contains(html, "немає") || !strings.Contains(html, "багато") {
		t.Fatalf("expected zero-count categories in HTML")
	}
	if !strings.Contains(html, "3.00") {
		t.Fatalf("expected formatted average 3.00")
	}
}

func TestRenderBrokenTemplate(t *testing.T) {
	series, err := analyzer.NewBikeSeries("Вінниця", []int{0, 1, 2, 3, 4})
	if err != nil {
		t.Fatalf("NewBikeSeries error: %v", err)
	}
	view := BuildView(series.Analyze(), Meta{
		VariantLabel: "Варіант 12",
		Unit:         "велосипеди",
		Source:       "generator",
		RunMode:      "online",
		CollectedAt:  time.Now(),
		GeneratedAt:  time.Now(),
	})

	var buf bytes.Buffer
	if err := RenderWithTemplate(&buf, `{{.UnknownField}}`, view); err == nil {
		t.Fatalf("expected error for unknown template field")
	}
}
