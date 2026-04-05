package mock

import (
	"context"
	"testing"

	"github.com/nazzzus/autosuche/internal/model"
)

func TestNew(t *testing.T) {
	s := New()
	if s.Name() != "mock" {
		t.Errorf("Name: got %q, want %q", s.Name(), "mock")
	}
}

func TestHealthCheck(t *testing.T) {
	s := New()
	if err := s.HealthCheck(context.Background()); err != nil {
		t.Errorf("HealthCheck: unexpected error: %v", err)
	}
}

func TestSearchAll(t *testing.T) {
	s := New()
	result, err := s.Search(context.Background(), model.SearchFilters{})
	if err != nil {
		t.Fatalf("Search: unexpected error: %v", err)
	}
	if result.Total < 10 {
		t.Errorf("Search all: expected at least 10 vehicles, got %d", result.Total)
	}
}

func TestSearchByBrand(t *testing.T) {
	s := New()
	result, err := s.Search(context.Background(), model.SearchFilters{Brand: "BMW"})
	if err != nil {
		t.Fatalf("Search: unexpected error: %v", err)
	}
	for _, v := range result.Vehicles {
		if v.Brand != "BMW" {
			t.Errorf("expected brand BMW, got %s for vehicle %s", v.Brand, v.ID)
		}
	}
	if result.Total == 0 {
		t.Error("expected at least 1 BMW result")
	}
}

func TestSearchByMaxPrice(t *testing.T) {
	s := New()
	result, err := s.Search(context.Background(), model.SearchFilters{MaxPrice: 25000})
	if err != nil {
		t.Fatalf("Search: unexpected error: %v", err)
	}
	for _, v := range result.Vehicles {
		if v.Price > 25000 {
			t.Errorf("vehicle %s has price %d, exceeds max 25000", v.ID, v.Price)
		}
	}
}

func TestSearchByFuelType(t *testing.T) {
	s := New()
	result, err := s.Search(context.Background(), model.SearchFilters{FuelType: model.FuelElektro})
	if err != nil {
		t.Fatalf("Search: unexpected error: %v", err)
	}
	for _, v := range result.Vehicles {
		if v.FuelType != model.FuelElektro {
			t.Errorf("vehicle %s has fuel %s, expected Elektro", v.ID, v.FuelType)
		}
	}
	if result.Total < 2 {
		t.Errorf("expected at least 2 electric vehicles, got %d", result.Total)
	}
}

func TestSearchCombinedFilters(t *testing.T) {
	s := New()
	result, err := s.Search(context.Background(), model.SearchFilters{
		FuelType:   model.FuelDiesel,
		MaxPrice:   30000,
		MaxMileage: 100000,
		MinYear:    2020,
	})
	if err != nil {
		t.Fatalf("Search: unexpected error: %v", err)
	}
	for _, v := range result.Vehicles {
		if v.FuelType != model.FuelDiesel {
			t.Errorf("vehicle %s: expected Diesel, got %s", v.ID, v.FuelType)
		}
		if v.Price > 30000 {
			t.Errorf("vehicle %s: price %d exceeds max 30000", v.ID, v.Price)
		}
		if v.Mileage > 100000 {
			t.Errorf("vehicle %s: mileage %d exceeds max 100000", v.ID, v.Mileage)
		}
		if v.Year < 2020 {
			t.Errorf("vehicle %s: year %d below min 2020", v.ID, v.Year)
		}
	}
}

func TestGetByID(t *testing.T) {
	s := New()

	v, err := s.GetByID(context.Background(), "m001")
	if err != nil {
		t.Fatalf("GetByID: unexpected error: %v", err)
	}
	if v.Brand != "BMW" {
		t.Errorf("expected BMW, got %s", v.Brand)
	}

	_, err = s.GetByID(context.Background(), "nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent ID")
	}
}
