package display

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/nazzzus/autosuche/internal/model"
)

// ANSI color codes for terminal styling.
const (
	Reset      = "\033[0m"
	Bold       = "\033[1m"
	Dim        = "\033[2m"
	Italic     = "\033[3m"
	Cyan       = "\033[36m"
	Green      = "\033[32m"
	Yellow     = "\033[33m"
	Red        = "\033[31m"
	Magenta    = "\033[35m"
	Blue       = "\033[34m"
	White      = "\033[37m"
	BoldCyan   = "\033[1;36m"
	BoldGreen  = "\033[1;32m"
	BoldYellow = "\033[1;33m"
	BoldRed    = "\033[1;31m"
	BgCyan     = "\033[46m"
	BgBlue     = "\033[44m"
)

// Banner prints the application banner.
func Banner() {
	fmt.Println(BoldCyan + `
   ▄▀█ █ █ ▀█▀ █▀█ █▀ █ █ █▀▀ █ █ █▀▀
   █▀█ █▄█  █  █▄█ ▄█ █▄█ █▄▄ █▀█ ██▄` + Reset)
	fmt.Println(Dim + "   Fahrzeugsuche direkt im Terminal" + Reset)
	fmt.Println()
}

// Filters prints the active search filters.
func Filters(f model.SearchFilters) {
	fmt.Printf("%s🔎 Filter:%s %s\n\n", Bold, Reset, f.String())
}

// Results prints search results as a formatted table.
func Results(result *model.SearchResult) {
	if result == nil || len(result.Vehicles) == 0 {
		fmt.Printf("%s⚠  Keine Ergebnisse gefunden.%s\n", Yellow, Reset)
		fmt.Println(Dim + "   Versuche breitere Suchbegriffe oder weniger Filter." + Reset)
		return
	}

	fmt.Printf("%s✅ %d Ergebnis(se) gefunden%s %s(Quelle: %s)%s\n\n",
		BoldGreen, result.Total, Reset,
		Dim, result.Source, Reset,
	)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	// Header
	fmt.Fprintf(w, "%s  #\tTitel\tPreis\tKM\tBJ\tKraftstoff\tStandort%s\n",
		Bold+Cyan, Reset)
	fmt.Fprintf(w, "%s  ─\t─────\t─────\t──\t──\t──────────\t────────%s\n",
		Dim, Reset)

	for i, v := range result.Vehicles {
		priceColor := Green
		if v.Price > 40000 {
			priceColor = Yellow
		}
		if v.Price > 60000 {
			priceColor = Red
		}

		fuelIcon := fuelIcon(v.FuelType)

		fmt.Fprintf(w, "  %s%d%s\t%s\t%s%s%s\t%s\t%d\t%s %s\t%s\n",
			BoldCyan, i+1, Reset,
			truncate(v.Title, 40),
			priceColor, v.PriceFormatted(), Reset,
			v.MileageFormatted(),
			v.Year,
			fuelIcon, string(v.FuelType),
			v.Location,
		)
	}

	w.Flush()
	fmt.Println()
}

// Detail prints a detailed view of a single vehicle.
func Detail(v *model.Vehicle) {
	fmt.Println()
	fmt.Printf("%s╔══════════════════════════════════════════════╗%s\n", Cyan, Reset)
	fmt.Printf("%s║%s %s%-44s%s %s║%s\n", Cyan, Reset, Bold, v.Title, Reset, Cyan, Reset)
	fmt.Printf("%s╚══════════════════════════════════════════════╝%s\n", Cyan, Reset)
	fmt.Println()

	printField("Marke", v.Brand)
	printField("Modell", v.Model)
	printField("Preis", v.PriceFormatted())
	printField("Kilometerstand", v.MileageFormatted())
	printField("Baujahr", fmt.Sprintf("%d", v.Year))
	printField("Kraftstoff", fmt.Sprintf("%s %s", fuelIcon(v.FuelType), string(v.FuelType)))
	printField("Getriebe", string(v.Transmission))
	printField("Leistung", fmt.Sprintf("%d PS", v.HorsePower))
	printField("Farbe", v.Color)
	printField("Standort", v.Location)

	if v.DealerName != "" {
		printField("Händler", v.DealerName)
	}
	if v.VIN != "" {
		printField("VIN", v.VIN)
	}
	if v.URL != "" {
		printField("Link", v.URL)
	}

	fmt.Println()
}

// CompareVehicles prints two vehicles side by side for comparison.
func CompareVehicles(a, b *model.Vehicle) {
	fmt.Println()
	fmt.Printf("%s📊 Fahrzeugvergleich%s\n\n", Bold, Reset)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)

	fmt.Fprintf(w, "%s  Eigenschaft\t%s\t%s%s\n", Bold+Cyan, truncate(a.Title, 30), truncate(b.Title, 30), Reset)
	fmt.Fprintf(w, "%s  ───────────\t──────────────────────────────\t──────────────────────────────%s\n", Dim, Reset)

	compareRow(w, "Preis", a.PriceFormatted(), b.PriceFormatted(), a.Price < b.Price)
	compareRow(w, "Kilometerstand", a.MileageFormatted(), b.MileageFormatted(), a.Mileage < b.Mileage)
	compareRow(w, "Baujahr", fmt.Sprintf("%d", a.Year), fmt.Sprintf("%d", b.Year), a.Year > b.Year)
	compareRow(w, "Leistung", fmt.Sprintf("%d PS", a.HorsePower), fmt.Sprintf("%d PS", b.HorsePower), a.HorsePower > b.HorsePower)
	compareRow(w, "Kraftstoff", string(a.FuelType), string(b.FuelType), false)
	compareRow(w, "Getriebe", string(a.Transmission), string(b.Transmission), false)
	compareRow(w, "Standort", a.Location, b.Location, false)

	w.Flush()
	fmt.Println()
}

// VINResult prints decoded VIN information.
func VINResult(r *model.VINDecodeResult) {
	fmt.Println()
	fmt.Printf("%s🔍 VIN Dekodierung: %s%s\n\n", Bold, r.VIN, Reset)

	printField("Hersteller", r.Make)
	printField("Modell", r.Model)
	printField("Baujahr", fmt.Sprintf("%d", r.Year))
	printField("Karosserie", r.BodyClass)
	printField("Antrieb", r.DriveType)
	printField("Kraftstoff", r.FuelType)
	printField("Getriebe", r.Transmission)
	printField("Motorleistung", r.EngineSize)
	printField("Hersteller", r.Manufacturer)
	printField("Produktionsland", r.PlantCountry)

	fmt.Println()
}

// Error prints a styled error message.
func Error(msg string) {
	fmt.Fprintf(os.Stderr, "\n%s✗ Fehler:%s %s\n\n", BoldRed, Reset, msg)
}

// Success prints a styled success message.
func Success(msg string) {
	fmt.Printf("%s✓%s %s\n", BoldGreen, Reset, msg)
}

// Info prints a styled info message.
func Info(msg string) {
	fmt.Printf("%sℹ%s %s\n", BoldCyan, Reset, msg)
}

// Hint prints usage hints.
func Hint(msg string) {
	fmt.Printf("%s💡 Tipp:%s %s\n", Yellow, Reset, msg)
}

func printField(label, value string) {
	if value == "" || value == "0" || value == "Unbekannt" {
		return
	}
	fmt.Printf("  %s%-18s%s %s\n", Dim, label+":", Reset, value)
}

func compareRow(w *tabwriter.Writer, label, valA, valB string, aWins bool) {
	markerA, markerB := "", ""
	if aWins {
		markerA = Green + " ◀" + Reset
	} else if valA != valB {
		markerB = Green + " ◀" + Reset
	}
	fmt.Fprintf(w, "  %s\t%s%s\t%s%s\n", label, valA, markerA, valB, markerB)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-1] + "…"
}

func fuelIcon(f model.FuelType) string {
	switch f {
	case model.FuelDiesel:
		return "⛽"
	case model.FuelBenzin:
		return "⛽"
	case model.FuelElektro:
		return "⚡"
	case model.FuelHybrid:
		return "🔋"
	case model.FuelLPG, model.FuelCNG:
		return "🟢"
	default:
		return "❓"
	}
}
