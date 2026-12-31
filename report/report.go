package report

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"time"

	"github.com/Notice9/city-bike-analyzer/analyzer"
)

//go:embed template.html
var defaultTemplate string

type Meta struct {
	VariantLabel string
	Unit         string
	Source       string
	RunMode      string
	CollectedAt  time.Time
	GeneratedAt  time.Time
	Seed         *int64
}

type CategoryRow struct {
	Name  string
	Count int
}

type DuplicateRow struct {
	Bikes     int
	Frequency int
}

type ValueRow struct {
	Position int
	Bikes    int
	Category string
}

type View struct {
	Title            string
	VariantLabel     string
	Subject          string
	Unit             string
	Source           string
	RunMode          string
	CollectedAt      string
	GeneratedAt      string
	SeedText         string
	Count            int
	Sum              int
	Min              int
	Max              int
	AverageFormatted string
	Categories       []CategoryRow
	CategoryCheckSum int
	CategoryCheckOK  bool
	HasDuplicates    bool
	Duplicates       []DuplicateRow
	Values           []ValueRow
}

func BuildView(r analyzer.BikeReport, meta Meta) View {
	seedText := "не задано"
	if meta.Seed != nil {
		seedText = fmt.Sprintf("%d", *meta.Seed)
	}

	cats := make([]CategoryRow, 0, len(r.Categories))
	checkSum := 0
	for _, c := range r.Categories {
		cats = append(cats, CategoryRow{
			Name:  string(c.Category),
			Count: c.Count,
		})
		checkSum += c.Count
	}

	dups := make([]DuplicateRow, 0, len(r.Duplicates))
	for _, d := range r.Duplicates {
		dups = append(dups, DuplicateRow{
			Bikes:     d.Bikes,
			Frequency: d.Frequency,
		})
	}

	vals := make([]ValueRow, 0, len(r.Values))
	for i, v := range r.Values {
		cat, _ := analyzer.ClassifyBikes(v)
		vals = append(vals, ValueRow{
			Position: i + 1,
			Bikes:    v,
			Category: string(cat),
		})
	}

	return View{
		Title:            "Звіт аналізу доступних велосипедів",
		VariantLabel:     meta.VariantLabel,
		Subject:          r.City,
		Unit:             meta.Unit,
		Source:           meta.Source,
		RunMode:          meta.RunMode,
		CollectedAt:      meta.CollectedAt.Format(time.RFC3339),
		GeneratedAt:      meta.GeneratedAt.Format(time.RFC3339),
		SeedText:         seedText,
		Count:            r.Stats.Count,
		Sum:              r.Stats.Sum,
		Min:              r.Stats.Min,
		Max:              r.Stats.Max,
		AverageFormatted: fmt.Sprintf("%.2f", r.Stats.Average),
		Categories:       cats,
		CategoryCheckSum: checkSum,
		CategoryCheckOK:  checkSum == r.Stats.Count,
		HasDuplicates:    r.HasDuplicates,
		Duplicates:       dups,
		Values:           vals,
	}
}

func Render(w io.Writer, view View) error {
	return RenderWithTemplate(w, defaultTemplate, view)
}

func RenderBytes(view View) ([]byte, error) {
	var buf bytes.Buffer
	if err := Render(&buf, view); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func RenderWithTemplate(w io.Writer, tmplText string, view View) error {
	tmpl, err := template.New("report").Option("missingkey=error").Parse(tmplText)
	if err != nil {
		return fmt.Errorf("помилка розбору HTML-шаблону: %w", err)
	}
	if err := tmpl.Execute(w, view); err != nil {
		return fmt.Errorf("помилка формування HTML-звіту: %w", err)
	}
	return nil
}
