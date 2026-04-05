package parser

import (
	"testing"

	"github.com/nazzzus/autosuche/internal/model"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name   string
		query  string
		expect model.SearchFilters
	}{
		{
			name:  "full query with all filters",
			query: "BMW 3er unter 25000€ max 100000km Diesel ab 2019",
			expect: model.SearchFilters{
				Brand:      "BMW",
				Model:      "3er",
				MaxPrice:   25000,
				MaxMileage: 100000,
				FuelType:   model.FuelDiesel,
				MinYear:    2019,
			},
		},
		{
			name:  "brand only",
			query: "Mercedes",
			expect: model.SearchFilters{
				Brand: "Mercedes-Benz",
			},
		},
		{
			name:  "VW alias",
			query: "volkswagen golf",
			expect: model.SearchFilters{
				Brand: "VW",
				Model: "Golf",
			},
		},
		{
			name:  "price range",
			query: "ab 10000€ bis 20000€",
			expect: model.SearchFilters{
				MinPrice: 10000,
				MaxPrice: 20000,
			},
		},
		{
			name:  "electric vehicles",
			query: "Tesla Elektro unter 40000",
			expect: model.SearchFilters{
				Brand:    "Tesla",
				FuelType: model.FuelElektro,
				MaxPrice: 40000,
			},
		},
		{
			name:  "transmission automatic",
			query: "Audi A4 Automatik",
			expect: model.SearchFilters{
				Brand:        "Audi",
				Model:        "A4",
				Transmission: model.TransAutomatic,
			},
		},
		{
			name:  "location Hamburg",
			query: "VW Transporter Hamburg",
			expect: model.SearchFilters{
				Brand:    "VW",
				Model:    "Transporter",
				Location: "Hamburg",
			},
		},
		{
			name:  "mileage with dots",
			query: "max 150.000km",
			expect: model.SearchFilters{
				MaxMileage: 150000,
			},
		},
		{
			name:  "horsepower filter",
			query: "BMW ab 200 PS",
			expect: model.SearchFilters{
				Brand: "BMW",
				MinHP: 200,
			},
		},
		{
			name:  "city alias HH",
			query: "Sprinter in HH",
			expect: model.SearchFilters{
				Model:    "Sprinter",
				Location: "Hamburg",
			},
		},
		{
			name:  "hybrid fuel type",
			query: "Toyota RAV4 Hybrid",
			expect: model.SearchFilters{
				Brand:    "Toyota",
				Model:    "RAV4",
				FuelType: model.FuelHybrid,
			},
		},
		{
			name:   "empty query",
			query:  "",
			expect: model.SearchFilters{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := Parse(tc.query)

			// Set the Query field on expected since Parse always sets it
			tc.expect.Query = tc.query

			if result.Brand != tc.expect.Brand {
				t.Errorf("Brand: got %q, want %q", result.Brand, tc.expect.Brand)
			}
			if result.Model != tc.expect.Model {
				t.Errorf("Model: got %q, want %q", result.Model, tc.expect.Model)
			}
			if result.MaxPrice != tc.expect.MaxPrice {
				t.Errorf("MaxPrice: got %d, want %d", result.MaxPrice, tc.expect.MaxPrice)
			}
			if result.MinPrice != tc.expect.MinPrice {
				t.Errorf("MinPrice: got %d, want %d", result.MinPrice, tc.expect.MinPrice)
			}
			if result.MaxMileage != tc.expect.MaxMileage {
				t.Errorf("MaxMileage: got %d, want %d", result.MaxMileage, tc.expect.MaxMileage)
			}
			if result.FuelType != tc.expect.FuelType {
				t.Errorf("FuelType: got %q, want %q", result.FuelType, tc.expect.FuelType)
			}
			if result.MinYear != tc.expect.MinYear {
				t.Errorf("MinYear: got %d, want %d", result.MinYear, tc.expect.MinYear)
			}
			if result.Transmission != tc.expect.Transmission {
				t.Errorf("Transmission: got %q, want %q", result.Transmission, tc.expect.Transmission)
			}
			if result.MinHP != tc.expect.MinHP {
				t.Errorf("MinHP: got %d, want %d", result.MinHP, tc.expect.MinHP)
			}
			if result.Location != tc.expect.Location {
				t.Errorf("Location: got %q, want %q", result.Location, tc.expect.Location)
			}
		})
	}
}

func TestParseNumber(t *testing.T) {
	tests := []struct {
		input  string
		expect int
	}{
		{"15000", 15000},
		{"15.000", 15000},
		{"150.000", 150000},
		{"1.500.000", 1500000},
		{"0", 0},
	}

	for _, tc := range tests {
		result := parseNumber(tc.input)
		if result != tc.expect {
			t.Errorf("parseNumber(%q): got %d, want %d", tc.input, result, tc.expect)
		}
	}
}
