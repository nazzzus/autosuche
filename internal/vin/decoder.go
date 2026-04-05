package vin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/nazzzus/autosuche/internal/model"
)

const (
	nhtsaBaseURL   = "https://vpic.nhtsa.dot.gov/api/vehicles/decodevin"
	requestTimeout = 10 * time.Second
)

// vinRegex validates basic VIN format: 17 alphanumeric characters, no I, O, Q.
var vinRegex = regexp.MustCompile(`^[A-HJ-NPR-Z0-9]{17}$`)

// Decoder provides VIN decoding via the NHTSA Vehicle Product Information Catalog API.
// This is a free, public API that requires no authentication.
type Decoder struct {
	client *http.Client
}

// NewDecoder creates a new VIN decoder with sensible defaults.
func NewDecoder() *Decoder {
	return &Decoder{
		client: &http.Client{
			Timeout: requestTimeout,
		},
	}
}

// ValidateVIN checks if the given string is a valid VIN format.
func ValidateVIN(vin string) error {
	vin = strings.TrimSpace(strings.ToUpper(vin))
	if len(vin) != 17 {
		return fmt.Errorf("VIN muss exakt 17 Zeichen lang sein (eingegeben: %d)", len(vin))
	}
	if !vinRegex.MatchString(vin) {
		return fmt.Errorf("ungültiges VIN-Format: erlaubt sind A-Z (ohne I, O, Q) und 0-9")
	}
	return nil
}

// Decode queries the NHTSA API and returns decoded vehicle information.
func (d *Decoder) Decode(ctx context.Context, rawVIN string) (*model.VINDecodeResult, error) {
	vin := strings.TrimSpace(strings.ToUpper(rawVIN))
	if err := ValidateVIN(vin); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/%s?format=json", nhtsaBaseURL, vin)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("anfrage konnte nicht erstellt werden: %w", err)
	}
	req.Header.Set("User-Agent", "autosuche-cli/1.0")
	req.Header.Set("Accept", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("NHTSA-API nicht erreichbar: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("NHTSA-API Fehler: HTTP %d", resp.StatusCode)
	}

	var apiResp nhtsaResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("API-Antwort konnte nicht gelesen werden: %w", err)
	}

	return parseNHTSAResponse(vin, apiResp), nil
}

// nhtsaResponse represents the raw NHTSA API response structure.
type nhtsaResponse struct {
	Results []nhtsaResult `json:"Results"`
}

type nhtsaResult struct {
	Variable string `json:"Variable"`
	Value    string `json:"Value"`
}

func parseNHTSAResponse(vin string, resp nhtsaResponse) *model.VINDecodeResult {
	values := make(map[string]string)
	for _, r := range resp.Results {
		if r.Value != "" && r.Value != "Not Applicable" {
			values[r.Variable] = r.Value
		}
	}

	yearStr := values["Model Year"]
	year := 0
	if yearStr != "" {
		fmt.Sscanf(yearStr, "%d", &year)
	}

	return &model.VINDecodeResult{
		VIN:          vin,
		Make:         values["Make"],
		Model:        values["Model"],
		Year:         year,
		BodyClass:    values["Body Class"],
		DriveType:    values["Drive Type"],
		FuelType:     values["Fuel Type - Primary"],
		Transmission: values["Transmission Style"],
		EngineSize:   formatEngine(values["Displacement (L)"], values["Engine Number of Cylinders"]),
		Manufacturer: values["Manufacturer Name"],
		PlantCountry: values["Plant Country"],
	}
}

func formatEngine(displacement, cylinders string) string {
	var parts []string
	if displacement != "" {
		parts = append(parts, displacement+"L")
	}
	if cylinders != "" {
		parts = append(parts, cylinders+"-Zylinder")
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ", ")
}
