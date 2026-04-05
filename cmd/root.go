package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/nazzzus/autosuche/internal/adapter"
	csvadapter "github.com/nazzzus/autosuche/internal/adapter/csv"
	"github.com/nazzzus/autosuche/internal/adapter/mock"
	"github.com/nazzzus/autosuche/internal/config"
	"github.com/nazzzus/autosuche/internal/display"
)

var (
	// Version is set at build time via ldflags.
	Version   = "dev"
	CommitSHA = "unknown"
	BuildDate = "unknown"

	cfg      config.Config
	registry *adapter.Registry

	// Global flags
	sourceName string
	csvPath    string
)

// Execute runs the CLI application.
func Execute() error {
	cfg = config.Load()

	registry = adapter.NewRegistry()
	registry.Register(mock.New())

	if len(os.Args) < 2 {
		printUsage()
		return nil
	}

	command := strings.ToLower(os.Args[1])

	// Parse global flags from remaining args
	args := os.Args[2:]
	args = extractGlobalFlags(args)

	switch command {
	case "search", "s":
		return runSearch(args)
	case "compare", "cmp":
		return runCompare(args)
	case "vin":
		return runVIN(args)
	case "export":
		return runExport(args)
	case "saved":
		return runSaved(args)
	case "sources":
		runSources()
		return nil
	case "version", "-v", "--version":
		runVersion()
		return nil
	case "help", "-h", "--help":
		printUsage()
		return nil
	default:
		// If it doesn't match a command, treat as implicit search
		return runSearch(os.Args[1:])
	}
}

func extractGlobalFlags(args []string) []string {
	var remaining []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--source", "-s":
			if i+1 < len(args) {
				sourceName = args[i+1]
				i++
			}
		case "--csv":
			if i+1 < len(args) {
				csvPath = args[i+1]
				i++
			}
		default:
			remaining = append(remaining, args[i])
		}
	}
	return remaining
}

func getSource() adapter.VehicleSource {
	name := sourceName
	if name == "" {
		name = cfg.DefaultSource
	}

	if name == "csv" {
		path := csvPath
		if path == "" {
			path = cfg.CSVPath
		}
		if path == "" {
			display.Error("CSV-Pfad nicht angegeben. Verwende --csv <pfad>")
			os.Exit(1)
		}
		return csvadapter.New(path)
	}

	source := registry.Get(name)
	if source == nil {
		display.Error(fmt.Sprintf("Quelle %q nicht gefunden. Verfügbar: %v", name, registry.List()))
		os.Exit(1)
	}
	return source
}

func printUsage() {
	display.Banner()
	fmt.Println(`Verwendung:
  autosuche <command> [flags] [argumente]

Befehle:
  search, s      Fahrzeuge suchen mit natürlicher Sprache
  compare, cmp   Zwei Fahrzeuge nebeneinander vergleichen
  vin            VIN (Fahrzeug-Identifizierungsnummer) dekodieren
  export         Suchergebnisse als CSV oder JSON exportieren
  saved          Gespeicherte Suchen verwalten
  sources        Verfügbare Datenquellen anzeigen
  version        Versionsinformationen anzeigen
  help           Diese Hilfe anzeigen

Globale Flags:
  --source, -s   Datenquelle wählen (mock, csv)
  --csv          Pfad zur CSV-Datei (bei --source csv)

Beispiele:
  autosuche search "BMW 3er unter 25000€ Diesel ab 2020"
  autosuche search "VW Transporter max 100000km Hamburg"
  autosuche search "Elektro unter 35000€" --sort price
  autosuche vin WBAPH5C55BA123456
  autosuche compare m001 m002
  autosuche export "Mercedes" --format json --output ergebnisse.json`)
	fmt.Println()
}
