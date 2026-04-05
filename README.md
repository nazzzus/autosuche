# 🚗 autosuche

[![CI](https://github.com/nazzzus/autosuche/actions/workflows/ci.yml/badge.svg)](https://github.com/nazzzus/autosuche/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**Fahrzeugsuche direkt im Terminal.** Suche mit natürlicher Sprache, vergleiche Angebote, dekodiere VINs und exportiere Ergebnisse – ohne einen Browser zu öffnen.

<p align="center">
  <img src="docs/demo.gif" alt="autosuche demo" width="700">
</p>

---

## Features

- **Natürliche Sprache** – Schreib einfach was du suchst: `"BMW 3er unter 25000€ Diesel ab 2020 Hamburg"`
- **Plugin-Architektur** – Austauschbare Datenquellen über ein sauberes Interface (Mock, CSV, erweiterbar)
- **VIN-Dekodierung** – Echte Fahrzeugdaten über die öffentliche NHTSA-API abrufen
- **Vergleichsmodus** – Zwei Fahrzeuge direkt nebeneinander vergleichen
- **Export** – Ergebnisse als CSV oder JSON exportieren
- **Gespeicherte Suchen** – Suchprofile speichern und wiederverwenden
- **Farbige Terminalausgabe** – Übersichtliche, formatierte Darstellung

## Schnellstart

### Installation

```bash
# Von Source bauen
git clone https://github.com/nazzzus/autosuche.git
cd autosuche
make build

# Oder direkt installieren
go install github.com/nazzzus/autosuche@latest
```

### Erste Suche

```bash
# Einfache Suche
autosuche search "VW Transporter unter 30000€ Diesel"

# Mit allen Filtern
autosuche search "BMW 3er unter 25000€ max 100000km Diesel ab 2019 Automatik Hamburg"

# Elektrofahrzeuge
autosuche search "Elektro unter 35000€ ab 2022"

# Sortiert nach Preis
autosuche search "Mercedes Sprinter" --sort price --order asc

# Ergebnisse limitieren
autosuche search "Audi" --limit 5
```

## Verwendung

### Suche

Der Parser erkennt automatisch folgende Suchkriterien in natürlicher Sprache:

| Kriterium    | Beispiele                                         |
|-------------|---------------------------------------------------|
| Marke       | `BMW`, `Mercedes`, `VW`, `volkswagen`, `Tesla`    |
| Modell      | `3er`, `Golf`, `Sprinter`, `Model 3`, `Transporter` |
| Preis       | `unter 20000€`, `ab 10000 bis 30000`, `max 25000` |
| Kilometer   | `max 100000km`, `bis 50.000 Kilometer`            |
| Baujahr     | `ab 2020`, `2019`, `seit 2018`                    |
| Kraftstoff  | `Diesel`, `Benzin`, `Elektro`, `Hybrid`           |
| Getriebe    | `Automatik`, `Schaltgetriebe`, `DSG`              |
| Standort    | `Hamburg`, `Berlin`, `München`, oder `HH`, `B`, `M` |
| Leistung    | `ab 200 PS`, `150 PS`                             |

### VIN-Dekodierung

Fahrzeugdaten über die 17-stellige Fahrzeug-Identifizierungsnummer abfragen (echte API):

```bash
autosuche vin WBAPH5C55BA123456
```

### Vergleich

Zwei Fahrzeuge nebeneinander vergleichen:

```bash
autosuche compare m001 m005
```

### Export

```bash
# Als CSV exportieren
autosuche export "BMW Diesel" --format csv --output ergebnisse.csv

# Als JSON exportieren
autosuche export "Elektro" --format json --output elektro.json

# In stdout pipen
autosuche export "VW" --format json | jq '.[] | .title'
```

### Gespeicherte Suchen

```bash
# Suche speichern
autosuche search "Sprinter unter 20000€ Hamburg" --save mein-sprinter

# Gespeicherte Suchen anzeigen
autosuche saved list

# Gespeicherte Suche ausführen
autosuche saved run mein-sprinter

# Gespeicherte Suche löschen
autosuche saved delete mein-sprinter
```

### Datenquellen

```bash
# Verfügbare Quellen anzeigen
autosuche sources

# Mock-Daten (Standard)
autosuche search "BMW" --source mock

# Eigene CSV-Datei verwenden
autosuche search "Diesel" --source csv --csv ./meine-fahrzeuge.csv
```

## Architektur

```
autosuche/
├── cmd/                    # CLI-Befehle (Cobra)
│   ├── root.go             # App-Setup, Adapter-Registry
│   └── commands.go         # Alle Subcommands
├── internal/
│   ├── model/              # Datenmodelle (Vehicle, SearchFilters, etc.)
│   ├── adapter/            # Datenquellen-Interface + Registry
│   │   ├── adapter.go      # VehicleSource Interface
│   │   ├── mock/           # Mock-Adapter mit realistischen Daten
│   │   └── csv/            # CSV-Import-Adapter
│   ├── parser/             # NL-Query → SearchFilters
│   ├── display/            # Terminal-Ausgabe (Farben, Tabellen)
│   ├── config/             # Konfiguration + gespeicherte Suchen
│   └── vin/                # VIN-Dekodierung (NHTSA-API)
├── testdata/               # Test-CSV-Dateien
├── .github/workflows/      # CI/CD Pipeline
├── .goreleaser.yml         # Release-Automatisierung
├── Makefile                # Build, Test, Lint
└── README.md
```

### Design-Prinzipien

- **Interface-basierte Architektur** – `VehicleSource` als zentrale Abstraktion. Neue Datenquellen implementieren ein Interface und werden in der Registry registriert.
- **Separation of Concerns** – Parser, Adapter, Display und Config sind vollständig entkoppelt.
- **Context-basierte Timeouts** – Alle I/O-Operationen verwenden `context.Context` für saubere Cancellation.
- **Sicherheit** – Konfigurationsdateien mit restriktiven Permissions (`0600`), VIN-Validierung gegen Injection, keine Secrets im Code.

### Eigene Datenquelle hinzufügen

```go
package myapi

import (
    "context"
    "github.com/nazzzus/autosuche/internal/adapter"
    "github.com/nazzzus/autosuche/internal/model"
)

type MySource struct{}

func (s *MySource) Name() string { return "myapi" }

func (s *MySource) Search(ctx context.Context, f model.SearchFilters) (*model.SearchResult, error) {
    // Deine Implementierung hier
}

func (s *MySource) GetByID(ctx context.Context, id string) (*model.Vehicle, error) {
    // Deine Implementierung hier
}

func (s *MySource) HealthCheck(ctx context.Context) error {
    // Deine Implementierung hier
}
```

Registrierung in `cmd/root.go`:

```go
registry.Register(&myapi.MySource{})
```

## Entwicklung

```bash
# Dependencies installieren
go mod tidy

# Tests ausführen
make test

# Linting
make lint

# Formatierung
make fmt

# Demo
make demo

# Cross-Compilation
make cross
```

## CSV-Format

Eigene Fahrzeugdaten können als CSV importiert werden. Trennzeichen: `;`

```csv
Titel;Marke;Modell;Preis;KM;Baujahr;Kraftstoff;Getriebe;PS;Standort;Farbe;Händler
BMW 320d Touring;BMW;320d;28900;67000;2021;Diesel;Automatik;190;Hamburg;Grau;Autohaus XY
```

Unterstützte Spaltenbezeichnungen (deutsch und englisch):
- Marke / Brand / Hersteller
- Modell / Model
- Preis / Price
- KM / Mileage / Kilometerstand
- Baujahr / Year / EZ
- Kraftstoff / Fuel / Antrieb
- Getriebe / Transmission
- PS / HP / Leistung

## Tech Stack

| Technologie | Zweck |
|------------|-------|
| **Go 1.23** | Sprache |
| **Cobra** | CLI-Framework |
| **NHTSA API** | VIN-Dekodierung (öffentlich, kostenlos) |
| **GitHub Actions** | CI/CD |
| **GoReleaser** | Automatisierte Releases |
| **govulncheck** | Security-Scanning |

## Roadmap

- [ ] Interaktiver Modus mit Bubble Tea TUI
- [ ] AutoScout24 API-Integration (wenn verfügbar)
- [ ] Watch-Modus für automatische Benachrichtigungen
- [ ] Preishistorie und Trendanalyse
- [ ] Konfigurierbare Webhook-Benachrichtigungen

## Lizenz

[MIT](LICENSE) – Nazir Sultani
