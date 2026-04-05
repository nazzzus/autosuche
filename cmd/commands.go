package cmd

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/nazzzus/autosuche/internal/config"
	"github.com/nazzzus/autosuche/internal/display"
	"github.com/nazzzus/autosuche/internal/model"
	"github.com/nazzzus/autosuche/internal/parser"
	"github.com/nazzzus/autosuche/internal/vin"
)

// --- SEARCH COMMAND ---

func runSearch(args []string) error {
	var (
		sortBy    string
		sortOrder string
		limit     int
		saveName  string
	)

	// Extract flags and build query
	var queryParts []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--sort":
			if i+1 < len(args) {
				sortBy = args[i+1]
				i++
			}
		case "--order":
			if i+1 < len(args) {
				sortOrder = args[i+1]
				i++
			}
		case "--limit", "-l":
			if i+1 < len(args) {
				limit, _ = strconv.Atoi(args[i+1])
				i++
			}
		case "--save":
			if i+1 < len(args) {
				saveName = args[i+1]
				i++
			}
		default:
			queryParts = append(queryParts, args[i])
		}
	}

	if len(queryParts) == 0 {
		display.Error("Kein Suchbegriff angegeben")
		fmt.Println("  Verwendung: autosuche search \"BMW 3er unter 25000€ Diesel\"")
		return fmt.Errorf("kein suchbegriff")
	}

	query := strings.Join(queryParts, " ")

	display.Banner()

	// Parse natural language query
	filters := parser.Parse(query)
	display.Filters(filters)

	// Save if requested
	if saveName != "" {
		if err := config.SaveSearch(saveName, query); err != nil {
			display.Error(fmt.Sprintf("Suche konnte nicht gespeichert werden: %v", err))
		} else {
			display.Success(fmt.Sprintf("Suche als %q gespeichert", saveName))
		}
	}

	// Execute search with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	source := getSource()
	result, err := source.Search(ctx, filters)
	if err != nil {
		display.Error(fmt.Sprintf("Suche fehlgeschlagen: %v", err))
		return err
	}

	// Sort results
	if sortBy != "" {
		sortResults(result, sortBy, sortOrder)
	}

	// Limit results
	if limit > 0 && len(result.Vehicles) > limit {
		result.Vehicles = result.Vehicles[:limit]
	}

	display.Results(result)

	if len(result.Vehicles) > 0 {
		display.Hint("Verwende 'autosuche compare <id1> <id2>' zum Vergleichen")
	}

	return nil
}

func sortResults(result *model.SearchResult, field, order string) {
	desc := strings.EqualFold(order, "desc")

	sort.Slice(result.Vehicles, func(i, j int) bool {
		var less bool
		switch model.SortField(field) {
		case model.SortByPrice:
			less = result.Vehicles[i].Price < result.Vehicles[j].Price
		case model.SortByMileage:
			less = result.Vehicles[i].Mileage < result.Vehicles[j].Mileage
		case model.SortByYear:
			less = result.Vehicles[i].Year < result.Vehicles[j].Year
		case model.SortByHorsePower:
			less = result.Vehicles[i].HorsePower < result.Vehicles[j].HorsePower
		default:
			less = result.Vehicles[i].Price < result.Vehicles[j].Price
		}
		if desc {
			return !less
		}
		return less
	})
}

// --- COMPARE COMMAND ---

func runCompare(args []string) error {
	if len(args) < 2 {
		display.Error("Zwei Fahrzeug-IDs erforderlich")
		fmt.Println("  Verwendung: autosuche compare <id1> <id2>")
		return fmt.Errorf("zu wenige argumente")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	source := getSource()

	a, err := source.GetByID(ctx, args[0])
	if err != nil {
		display.Error(fmt.Sprintf("Fahrzeug %q: %v", args[0], err))
		return err
	}

	b, err := source.GetByID(ctx, args[1])
	if err != nil {
		display.Error(fmt.Sprintf("Fahrzeug %q: %v", args[1], err))
		return err
	}

	display.Banner()
	display.CompareVehicles(a, b)
	return nil
}

// --- VIN COMMAND ---

func runVIN(args []string) error {
	if len(args) < 1 {
		display.Error("VIN-Nummer erforderlich")
		fmt.Println("  Verwendung: autosuche vin WBAPH5C55BA123456")
		return fmt.Errorf("keine vin angegeben")
	}

	rawVIN := strings.TrimSpace(strings.ToUpper(args[0]))

	if err := vin.ValidateVIN(rawVIN); err != nil {
		display.Error(err.Error())
		return err
	}

	display.Info(fmt.Sprintf("Dekodiere VIN: %s ...", rawVIN))

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	decoder := vin.NewDecoder()
	result, err := decoder.Decode(ctx, rawVIN)
	if err != nil {
		display.Error(fmt.Sprintf("VIN-Dekodierung fehlgeschlagen: %v", err))
		return err
	}

	display.VINResult(result)
	return nil
}

// --- EXPORT COMMAND ---

func runExport(args []string) error {
	var (
		format string = "csv"
		output string
	)

	var queryParts []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--format", "-f":
			if i+1 < len(args) {
				format = args[i+1]
				i++
			}
		case "--output", "-o":
			if i+1 < len(args) {
				output = args[i+1]
				i++
			}
		default:
			queryParts = append(queryParts, args[i])
		}
	}

	if len(queryParts) == 0 {
		display.Error("Kein Suchbegriff angegeben")
		return fmt.Errorf("kein suchbegriff")
	}

	query := strings.Join(queryParts, " ")
	filters := parser.Parse(query)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	source := getSource()
	result, err := source.Search(ctx, filters)
	if err != nil {
		display.Error(fmt.Sprintf("Suche fehlgeschlagen: %v", err))
		return err
	}

	if len(result.Vehicles) == 0 {
		display.Error("Keine Ergebnisse zum Exportieren")
		return fmt.Errorf("keine ergebnisse")
	}

	var file *os.File
	if output == "" || output == "-" {
		file = os.Stdout
	} else {
		f, err := os.OpenFile(output, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
		if err != nil {
			display.Error(fmt.Sprintf("Datei konnte nicht erstellt werden: %v", err))
			return err
		}
		defer f.Close()
		file = f
	}

	switch strings.ToLower(format) {
	case "json":
		return exportJSON(file, result)
	case "csv":
		return exportCSV(file, result)
	default:
		display.Error(fmt.Sprintf("Unbekanntes Format: %s (verwende json oder csv)", format))
		return fmt.Errorf("unbekanntes format: %s", format)
	}
}

func exportJSON(file *os.File, result *model.SearchResult) error {
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result.Vehicles); err != nil {
		return fmt.Errorf("JSON-Export fehlgeschlagen: %w", err)
	}
	if file != os.Stdout {
		display.Success(fmt.Sprintf("%d Fahrzeuge als JSON exportiert", len(result.Vehicles)))
	}
	return nil
}

func exportCSV(file *os.File, result *model.SearchResult) error {
	writer := csv.NewWriter(file)
	writer.Comma = ';'
	defer writer.Flush()

	header := []string{"ID", "Titel", "Marke", "Modell", "Preis", "KM", "Baujahr", "Kraftstoff", "Getriebe", "PS", "Standort", "Farbe", "Händler"}
	if err := writer.Write(header); err != nil {
		return err
	}

	for _, v := range result.Vehicles {
		row := []string{
			v.ID, v.Title, v.Brand, v.Model,
			strconv.Itoa(v.Price), strconv.Itoa(v.Mileage), strconv.Itoa(v.Year),
			string(v.FuelType), string(v.Transmission), strconv.Itoa(v.HorsePower),
			v.Location, v.Color, v.DealerName,
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	if file != os.Stdout {
		display.Success(fmt.Sprintf("%d Fahrzeuge als CSV exportiert", len(result.Vehicles)))
	}
	return nil
}

// --- SAVED SEARCHES COMMAND ---

func runSaved(args []string) error {
	if len(args) == 0 {
		return savedList()
	}

	switch strings.ToLower(args[0]) {
	case "list", "ls":
		return savedList()
	case "run":
		if len(args) < 2 {
			display.Error("Name der Suche erforderlich: autosuche saved run <name>")
			return fmt.Errorf("kein name")
		}
		return savedRun(args[1])
	case "delete", "rm":
		if len(args) < 2 {
			display.Error("Name der Suche erforderlich: autosuche saved delete <name>")
			return fmt.Errorf("kein name")
		}
		return savedDelete(args[1])
	default:
		// Treat as a run
		return savedRun(args[0])
	}
}

func savedList() error {
	searches, err := config.LoadSearches()
	if err != nil {
		display.Error(fmt.Sprintf("Gespeicherte Suchen konnten nicht geladen werden: %v", err))
		return err
	}
	if len(searches) == 0 {
		display.Info("Keine gespeicherten Suchen vorhanden.")
		display.Hint("Speichere eine Suche mit: autosuche search --save <name> \"<query>\"")
		return nil
	}

	fmt.Printf("\n%s📌 Gespeicherte Suchen:%s\n\n", display.Bold, display.Reset)
	for i, s := range searches {
		fmt.Printf("  %s%d.%s %s%-15s%s %s\n",
			display.BoldCyan, i+1, display.Reset,
			display.Bold, s.Name, display.Reset,
			s.Query,
		)
	}
	fmt.Println()
	display.Hint("Ausführen mit: autosuche saved run <name>")
	return nil
}

func savedRun(name string) error {
	searches, err := config.LoadSearches()
	if err != nil {
		return err
	}

	for _, s := range searches {
		if strings.EqualFold(s.Name, name) {
			display.Info(fmt.Sprintf("Führe gespeicherte Suche %q aus: %s", s.Name, s.Query))
			fmt.Println()

			filters := parser.Parse(s.Query)
			display.Filters(filters)

			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			source := getSource()
			result, err := source.Search(ctx, filters)
			if err != nil {
				display.Error(fmt.Sprintf("Suche fehlgeschlagen: %v", err))
				return err
			}

			display.Results(result)
			return nil
		}
	}

	display.Error(fmt.Sprintf("Suche %q nicht gefunden", name))
	return fmt.Errorf("suche %q nicht gefunden", name)
}

func savedDelete(name string) error {
	if err := config.DeleteSearch(name); err != nil {
		display.Error(fmt.Sprintf("Löschen fehlgeschlagen: %v", err))
		return err
	}
	display.Success(fmt.Sprintf("Suche %q gelöscht", name))
	return nil
}

// --- SOURCES COMMAND ---

func runSources() {
	fmt.Printf("\n%s📦 Verfügbare Datenquellen:%s\n\n", display.Bold, display.Reset)

	for _, name := range registry.List() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		source := registry.Get(name)
		err := source.HealthCheck(ctx)
		cancel()

		status := display.BoldGreen + "✓ online" + display.Reset
		if err != nil {
			status = display.BoldRed + "✗ offline" + display.Reset
		}

		fmt.Printf("  %s%-10s%s  %s\n", display.BoldCyan, name, display.Reset, status)
	}

	fmt.Printf("  %s%-10s%s  %sVerfügbar mit --source csv --csv <pfad>%s\n",
		display.BoldCyan, "csv", display.Reset, display.Dim, display.Reset)
	fmt.Println()
}

// --- VERSION COMMAND ---

func runVersion() {
	fmt.Printf("\n%sautosuche%s %s\n", display.Bold, display.Reset, Version)
	fmt.Printf("  Commit:  %s\n", CommitSHA)
	fmt.Printf("  Build:   %s\n", BuildDate)
	fmt.Println()
}

// --- WATCH HELPER (for future use) ---

func watchSearch(query string, interval time.Duration) error {
	display.Info(fmt.Sprintf("Überwache Suche alle %s: %q", interval, query))
	display.Info("Drücke Ctrl+C zum Beenden")

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	filters := parser.Parse(query)
	source := getSource()

	seen := make(map[string]bool)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	if err := doWatchSearch(ctx, source, filters, seen); err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			fmt.Println()
			display.Info("Überwachung beendet")
			return nil
		case <-ticker.C:
			if err := doWatchSearch(ctx, source, filters, seen); err != nil {
				display.Error(err.Error())
			}
		}
	}
}

func doWatchSearch(ctx context.Context, source interface {
	Search(context.Context, model.SearchFilters) (*model.SearchResult, error)
}, filters model.SearchFilters, seen map[string]bool) error {
	searchCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	result, err := source.Search(searchCtx, filters)
	if err != nil {
		return err
	}

	newCount := 0
	for _, v := range result.Vehicles {
		if !seen[v.ID] {
			seen[v.ID] = true
			newCount++
		}
	}

	timestamp := time.Now().Format("15:04:05")
	if newCount > 0 {
		fmt.Printf("\n%s[%s]%s %s%d neue(s) Ergebnis(se)!%s\n",
			display.Dim, timestamp, display.Reset,
			display.BoldGreen, newCount, display.Reset)
		display.Results(result)
	} else {
		fmt.Printf("%s[%s] Keine neuen Ergebnisse%s\n",
			display.Dim, timestamp, display.Reset)
	}

	return nil
}
