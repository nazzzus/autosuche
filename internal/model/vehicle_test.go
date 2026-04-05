package model

import (
	"testing"
)

func TestPriceFormatted(t *testing.T) {
	tests := []struct {
		price  int
		expect string
	}{
		{28900, "€28.900"},
		{1500, "€1.500"},
		{100, "€100"},
		{0, "VB"},
		{-1, "VB"},
	}

	for _, tc := range tests {
		v := Vehicle{Price: tc.price}
		got := v.PriceFormatted()
		if got != tc.expect {
			t.Errorf("PriceFormatted(%d): got %q, want %q", tc.price, got, tc.expect)
		}
	}
}

func TestMileageFormatted(t *testing.T) {
	tests := []struct {
		mileage int
		expect  string
	}{
		{67000, "67.000 km"},
		{1500, "1.500 km"},
		{100, "100 km"},
		{0, "0 km"},
	}

	for _, tc := range tests {
		v := Vehicle{Mileage: tc.mileage}
		got := v.MileageFormatted()
		if got != tc.expect {
			t.Errorf("MileageFormatted(%d): got %q, want %q", tc.mileage, got, tc.expect)
		}
	}
}

func TestSearchFiltersString(t *testing.T) {
	f := SearchFilters{
		Brand:    "BMW",
		MaxPrice: 30000,
		FuelType: FuelDiesel,
	}

	s := f.String()
	if s == "Keine Filter aktiv" {
		t.Error("expected filter string, got 'Keine Filter aktiv'")
	}

	empty := SearchFilters{}
	if !empty.IsEmpty() {
		t.Error("expected empty filters to return IsEmpty=true")
	}
}

func TestVehicleSummary(t *testing.T) {
	v := Vehicle{
		Title:    "BMW 320d",
		Mileage:  67000,
		FuelType: FuelDiesel,
		Location: "Hamburg",
	}

	summary := v.Summary()
	if summary == "" {
		t.Error("expected non-empty summary")
	}
}
