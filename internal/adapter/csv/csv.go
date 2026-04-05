package csv

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/nazzzus/autosuche/internal/adapter/mock"
	"github.com/nazzzus/autosuche/internal/model"
)

// Source reads vehicle data from a CSV file.
type Source struct {
	filePath string
	vehicles []model.Vehicle
	loaded   bool
	mock     *mock.Source // fallback for filtering logic
}

// New creates a new CSV source pointing to the given file.
func New(filePath string) *Source {
	return &Source{
		filePath: filePath,
		mock:     mock.New(),
	}
}

func (s *Source) Name() string { return "csv" }

func (s *Source) HealthCheck(_ context.Context) error {
	absPath, err := filepath.Abs(s.filePath)
	if err != nil {
		return fmt.Errorf("ungültiger Dateipfad: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("datei nicht gefunden: %s", absPath)
	}
	if info.IsDir() {
		return fmt.Errorf("pfad ist ein Verzeichnis, keine Datei: %s", absPath)
	}
	return nil
}

func (s *Source) load() error {
	if s.loaded {
		return nil
	}

	absPath, err := filepath.Abs(s.filePath)
	if err != nil {
		return fmt.Errorf("ungültiger Dateipfad: %w", err)
	}

	// #nosec G304 -- file path is user-provided CLI input
	file, err := os.Open(absPath)
	if err != nil {
		return fmt.Errorf("fehler beim Öffnen der Datei: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ';'
	reader.TrimLeadingSpace = true
	reader.LazyQuotes = true

	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("fehler beim Lesen der CSV: %w", err)
	}

	if len(records) < 2 {
		return fmt.Errorf("CSV-Datei enthält keine Daten (nur Header oder leer)")
	}

	header := normalizeHeader(records[0])
	headerIdx := make(map[string]int)
	for i, h := range header {
		headerIdx[h] = i
	}

	for i, row := range records[1:] {
		v, err := parseRow(row, headerIdx, i+1)
		if err != nil {
			continue // skip malformed rows
		}
		s.vehicles = append(s.vehicles, v)
	}

	s.loaded = true
	return nil
}

func (s *Source) Search(ctx context.Context, filters model.SearchFilters) (*model.SearchResult, error) {
	if err := s.load(); err != nil {
		return nil, err
	}

	var matched []model.Vehicle
	for _, v := range s.vehicles {
		if matchesFilters(v, filters) {
			matched = append(matched, v)
		}
	}

	return &model.SearchResult{
		Vehicles:   matched,
		Total:      len(matched),
		Page:       1,
		PerPage:    len(matched),
		Source:     fmt.Sprintf("csv (%s)", filepath.Base(s.filePath)),
		SearchedAt: time.Now(),
	}, nil
}

func (s *Source) GetByID(_ context.Context, id string) (*model.Vehicle, error) {
	if err := s.load(); err != nil {
		return nil, err
	}

	for _, v := range s.vehicles {
		if v.ID == id {
			return &v, nil
		}
	}
	return nil, fmt.Errorf("fahrzeug mit ID %q nicht gefunden", id)
}

func normalizeHeader(header []string) []string {
	normalized := make([]string, len(header))
	for i, h := range header {
		h = strings.ToLower(strings.TrimSpace(h))
		h = strings.ReplaceAll(h, " ", "_")
		h = strings.ReplaceAll(h, "ä", "ae")
		h = strings.ReplaceAll(h, "ö", "oe")
		h = strings.ReplaceAll(h, "ü", "ue")
		h = strings.ReplaceAll(h, "ß", "ss")
		normalized[i] = h
	}
	return normalized
}

func parseRow(row []string, idx map[string]int, rowNum int) (model.Vehicle, error) {
	get := func(keys ...string) string {
		for _, k := range keys {
			if i, ok := idx[k]; ok && i < len(row) {
				return strings.TrimSpace(row[i])
			}
		}
		return ""
	}

	getInt := func(keys ...string) int {
		s := get(keys...)
		s = strings.ReplaceAll(s, ".", "")
		s = strings.ReplaceAll(s, ",", "")
		s = strings.ReplaceAll(s, "€", "")
		s = strings.ReplaceAll(s, " ", "")
		s = strings.ReplaceAll(s, "km", "")
		s = strings.TrimSpace(s)
		v, _ := strconv.Atoi(s)
		return v
	}

	brand := get("marke", "brand", "hersteller")
	if brand == "" {
		return model.Vehicle{}, fmt.Errorf("zeile %d: keine Marke gefunden", rowNum)
	}

	fuelStr := strings.ToLower(get("kraftstoff", "fuel", "fuel_type", "antrieb"))
	var fuelType model.FuelType
	switch {
	case strings.Contains(fuelStr, "diesel"):
		fuelType = model.FuelDiesel
	case strings.Contains(fuelStr, "benzin") || strings.Contains(fuelStr, "super"):
		fuelType = model.FuelBenzin
	case strings.Contains(fuelStr, "elektro") || strings.Contains(fuelStr, "electric"):
		fuelType = model.FuelElektro
	case strings.Contains(fuelStr, "hybrid"):
		fuelType = model.FuelHybrid
	default:
		fuelType = model.FuelUnknown
	}

	transStr := strings.ToLower(get("getriebe", "transmission"))
	var trans model.Transmission
	switch {
	case strings.Contains(transStr, "auto") || strings.Contains(transStr, "dsg") || strings.Contains(transStr, "dkt"):
		trans = model.TransAutomatic
	case strings.Contains(transStr, "schalt") || strings.Contains(transStr, "manual"):
		trans = model.TransManual
	default:
		trans = model.TransUnknown
	}

	return model.Vehicle{
		ID:           fmt.Sprintf("csv-%d", rowNum),
		Title:        get("titel", "title", "bezeichnung"),
		Brand:        brand,
		Model:        get("modell", "model"),
		Price:        getInt("preis", "price"),
		Mileage:      getInt("km", "mileage", "kilometerstand", "laufleistung"),
		Year:         getInt("baujahr", "year", "ez", "erstzulassung"),
		FuelType:     fuelType,
		Transmission: trans,
		HorsePower:   getInt("ps", "hp", "horse_power", "leistung"),
		Location:     get("standort", "location", "ort", "plz"),
		Color:        get("farbe", "color"),
		DealerName:   get("haendler", "dealer", "anbieter"),
		CreatedAt:    time.Now(),
	}, nil
}

// matchesFilters mirrors the mock adapter's filter logic.
func matchesFilters(v model.Vehicle, f model.SearchFilters) bool {
	if f.Brand != "" && !strings.EqualFold(v.Brand, f.Brand) {
		return false
	}
	if f.Model != "" && !strings.Contains(strings.ToLower(v.Model), strings.ToLower(f.Model)) {
		return false
	}
	if f.MaxPrice > 0 && v.Price > f.MaxPrice {
		return false
	}
	if f.MinPrice > 0 && v.Price < f.MinPrice {
		return false
	}
	if f.MaxMileage > 0 && v.Mileage > f.MaxMileage {
		return false
	}
	if f.MinYear > 0 && v.Year < f.MinYear {
		return false
	}
	if f.MaxYear > 0 && v.Year > f.MaxYear {
		return false
	}
	if f.FuelType != "" && v.FuelType != f.FuelType {
		return false
	}
	if f.Transmission != "" && v.Transmission != f.Transmission {
		return false
	}
	if f.MinHP > 0 && v.HorsePower < f.MinHP {
		return false
	}
	if f.Location != "" && !strings.Contains(strings.ToLower(v.Location), strings.ToLower(f.Location)) {
		return false
	}
	return true
}
