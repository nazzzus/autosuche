package model

import (
	"fmt"
	"strings"
	"time"
)

// FuelType represents the fuel type of a vehicle.
type FuelType string

const (
	FuelDiesel  FuelType = "Diesel"
	FuelBenzin  FuelType = "Benzin"
	FuelElektro FuelType = "Elektro"
	FuelHybrid  FuelType = "Hybrid"
	FuelLPG     FuelType = "LPG"
	FuelCNG     FuelType = "CNG"
	FuelUnknown FuelType = "Unbekannt"
)

// Transmission represents the transmission type.
type Transmission string

const (
	TransManual    Transmission = "Schaltgetriebe"
	TransAutomatic Transmission = "Automatik"
	TransUnknown   Transmission = "Unbekannt"
)

// Vehicle represents a vehicle listing with all relevant attributes.
type Vehicle struct {
	ID           string       `json:"id"`
	Title        string       `json:"title"`
	Brand        string       `json:"brand"`
	Model        string       `json:"model"`
	Price        int          `json:"price"`
	Mileage      int          `json:"mileage"`
	Year         int          `json:"year"`
	FuelType     FuelType     `json:"fuel_type"`
	Transmission Transmission `json:"transmission"`
	HorsePower   int          `json:"horse_power"`
	Location     string       `json:"location"`
	Color        string       `json:"color"`
	Doors        int          `json:"doors"`
	VIN          string       `json:"vin,omitempty"`
	Description  string       `json:"description,omitempty"`
	URL          string       `json:"url,omitempty"`
	DealerName   string       `json:"dealer_name,omitempty"`
	FirstRegDate time.Time    `json:"first_reg_date,omitempty"`
	ImageURL     string       `json:"image_url,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
}

// Summary returns a one-line summary of the vehicle.
func (v Vehicle) Summary() string {
	return fmt.Sprintf("%s – %d km – %s – %s",
		v.Title,
		v.Mileage,
		v.FuelType,
		v.Location,
	)
}

// PriceFormatted returns the price as a formatted EUR string.
func (v Vehicle) PriceFormatted() string {
	if v.Price <= 0 {
		return "VB"
	}
	priceStr := fmt.Sprintf("%d", v.Price)
	// Add thousand separators
	var result []byte
	for i, c := range priceStr {
		if i > 0 && (len(priceStr)-i)%3 == 0 {
			result = append(result, '.')
		}
		result = append(result, byte(c))
	}
	return fmt.Sprintf("€%s", string(result))
}

// MileageFormatted returns mileage as a formatted string.
func (v Vehicle) MileageFormatted() string {
	mStr := fmt.Sprintf("%d", v.Mileage)
	var result []byte
	for i, c := range mStr {
		if i > 0 && (len(mStr)-i)%3 == 0 {
			result = append(result, '.')
		}
		result = append(result, byte(c))
	}
	return fmt.Sprintf("%s km", string(result))
}

// SearchFilters holds the parsed search criteria from a natural language query.
type SearchFilters struct {
	Brand        string       `json:"brand,omitempty"`
	Model        string       `json:"model,omitempty"`
	MaxPrice     int          `json:"max_price,omitempty"`
	MinPrice     int          `json:"min_price,omitempty"`
	MaxMileage   int          `json:"max_mileage,omitempty"`
	MinMileage   int          `json:"min_mileage,omitempty"`
	MinYear      int          `json:"min_year,omitempty"`
	MaxYear      int          `json:"max_year,omitempty"`
	FuelType     FuelType     `json:"fuel_type,omitempty"`
	Transmission Transmission `json:"transmission,omitempty"`
	MinHP        int          `json:"min_hp,omitempty"`
	MaxHP        int          `json:"max_hp,omitempty"`
	Location     string       `json:"location,omitempty"`
	Query        string       `json:"query,omitempty"`
}

// IsEmpty returns true if no filters have been set.
func (f SearchFilters) IsEmpty() bool {
	return f.Brand == "" &&
		f.Model == "" &&
		f.MaxPrice == 0 &&
		f.MinPrice == 0 &&
		f.MaxMileage == 0 &&
		f.MinMileage == 0 &&
		f.MinYear == 0 &&
		f.MaxYear == 0 &&
		f.FuelType == "" &&
		f.Transmission == "" &&
		f.Location == ""
}

// String returns a human-readable representation of the active filters.
func (f SearchFilters) String() string {
	var parts []string
	if f.Brand != "" {
		parts = append(parts, fmt.Sprintf("Marke: %s", f.Brand))
	}
	if f.Model != "" {
		parts = append(parts, fmt.Sprintf("Modell: %s", f.Model))
	}
	if f.MaxPrice > 0 {
		parts = append(parts, fmt.Sprintf("Max. Preis: €%d", f.MaxPrice))
	}
	if f.MinPrice > 0 {
		parts = append(parts, fmt.Sprintf("Min. Preis: €%d", f.MinPrice))
	}
	if f.MaxMileage > 0 {
		parts = append(parts, fmt.Sprintf("Max. KM: %d", f.MaxMileage))
	}
	if f.MinYear > 0 {
		parts = append(parts, fmt.Sprintf("Ab Baujahr: %d", f.MinYear))
	}
	if f.FuelType != "" {
		parts = append(parts, fmt.Sprintf("Kraftstoff: %s", f.FuelType))
	}
	if f.Transmission != "" {
		parts = append(parts, fmt.Sprintf("Getriebe: %s", f.Transmission))
	}
	if f.Location != "" {
		parts = append(parts, fmt.Sprintf("Standort: %s", f.Location))
	}
	if len(parts) == 0 {
		return "Keine Filter aktiv"
	}
	return strings.Join(parts, " | ")
}

// SortField defines how results can be sorted.
type SortField string

const (
	SortByPrice      SortField = "price"
	SortByMileage    SortField = "mileage"
	SortByYear       SortField = "year"
	SortByHorsePower SortField = "hp"
)

// SortOrder defines ascending or descending.
type SortOrder string

const (
	SortAsc  SortOrder = "asc"
	SortDesc SortOrder = "desc"
)

// SearchResult holds the result of a vehicle search.
type SearchResult struct {
	Vehicles   []Vehicle `json:"vehicles"`
	Total      int       `json:"total"`
	Page       int       `json:"page"`
	PerPage    int       `json:"per_page"`
	Source     string    `json:"source"`
	SearchedAt time.Time `json:"searched_at"`
}

// VINDecodeResult holds decoded VIN information.
type VINDecodeResult struct {
	VIN          string `json:"vin"`
	Make         string `json:"make"`
	Model        string `json:"model"`
	Year         int    `json:"year"`
	BodyClass    string `json:"body_class"`
	DriveType    string `json:"drive_type"`
	FuelType     string `json:"fuel_type"`
	Transmission string `json:"transmission"`
	EngineSize   string `json:"engine_size"`
	Manufacturer string `json:"manufacturer"`
	PlantCountry string `json:"plant_country"`
}
