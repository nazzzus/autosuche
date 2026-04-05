package mock

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nazzzus/autosuche/internal/model"
)

// Source provides realistic mock vehicle data for development and testing.
type Source struct {
	vehicles []model.Vehicle
}

// New creates a new mock source with pre-populated realistic vehicle data.
func New() *Source {
	return &Source{
		vehicles: generateVehicles(),
	}
}

func (s *Source) Name() string { return "mock" }

func (s *Source) HealthCheck(_ context.Context) error { return nil }

func (s *Source) GetByID(_ context.Context, id string) (*model.Vehicle, error) {
	for _, v := range s.vehicles {
		if v.ID == id {
			return &v, nil
		}
	}
	return nil, fmt.Errorf("fahrzeug mit ID %q nicht gefunden", id)
}

func (s *Source) Search(_ context.Context, filters model.SearchFilters) (*model.SearchResult, error) {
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
		Source:     s.Name(),
		SearchedAt: time.Now(),
	}, nil
}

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
	if f.MinMileage > 0 && v.Mileage < f.MinMileage {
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
	if f.MaxHP > 0 && v.HorsePower > f.MaxHP {
		return false
	}
	if f.Location != "" && !strings.Contains(strings.ToLower(v.Location), strings.ToLower(f.Location)) {
		return false
	}
	return true
}

func generateVehicles() []model.Vehicle {
	return []model.Vehicle{
		{
			ID: "m001", Title: "BMW 320d xDrive Touring M Sport", Brand: "BMW", Model: "320d",
			Price: 28900, Mileage: 67000, Year: 2021, FuelType: model.FuelDiesel,
			Transmission: model.TransAutomatic, HorsePower: 190, Location: "Hamburg",
			Color: "Mineralgrau", Doors: 5, DealerName: "Autohaus Wichert",
			CreatedAt: time.Now().Add(-2 * 24 * time.Hour),
		},
		{
			ID: "m002", Title: "Mercedes-Benz Sprinter 314 CDI Kasten", Brand: "Mercedes-Benz", Model: "Sprinter",
			Price: 24500, Mileage: 112000, Year: 2020, FuelType: model.FuelDiesel,
			Transmission: model.TransManual, HorsePower: 143, Location: "Bremen",
			Color: "Weiß", Doors: 4, DealerName: "Stern Auto Bremen",
			CreatedAt: time.Now().Add(-1 * 24 * time.Hour),
		},
		{
			ID: "m003", Title: "VW Transporter T6.1 2.0 TDI Kombi", Brand: "VW", Model: "Transporter",
			Price: 31900, Mileage: 45000, Year: 2022, FuelType: model.FuelDiesel,
			Transmission: model.TransAutomatic, HorsePower: 150, Location: "Hamburg",
			Color: "Candy-Weiß", Doors: 5, DealerName: "Das WeltAuto Hamburg",
			CreatedAt: time.Now().Add(-3 * 24 * time.Hour),
		},
		{
			ID: "m004", Title: "Audi A4 Avant 40 TFSI S line", Brand: "Audi", Model: "A4",
			Price: 34500, Mileage: 38000, Year: 2022, FuelType: model.FuelBenzin,
			Transmission: model.TransAutomatic, HorsePower: 204, Location: "München",
			Color: "Navarrablau", Doors: 5, DealerName: "Audi Zentrum München",
			CreatedAt: time.Now().Add(-5 * 24 * time.Hour),
		},
		{
			ID: "m005", Title: "Tesla Model 3 Long Range", Brand: "Tesla", Model: "Model 3",
			Price: 29900, Mileage: 52000, Year: 2021, FuelType: model.FuelElektro,
			Transmission: model.TransAutomatic, HorsePower: 351, Location: "Berlin",
			Color: "Pearl White", Doors: 4, DealerName: "Tesla Berlin",
			CreatedAt: time.Now().Add(-1 * 24 * time.Hour),
		},
		{
			ID: "m006", Title: "Ford Transit Custom 2.0 EcoBlue Trend", Brand: "Ford", Model: "Transit",
			Price: 19800, Mileage: 87000, Year: 2019, FuelType: model.FuelDiesel,
			Transmission: model.TransManual, HorsePower: 130, Location: "Köln",
			Color: "Frost-Weiß", Doors: 4, DealerName: "Auto Becker Köln",
			CreatedAt: time.Now().Add(-7 * 24 * time.Hour),
		},
		{
			ID: "m007", Title: "Mercedes-Benz C 220 d AMG Line", Brand: "Mercedes-Benz", Model: "C-Klasse",
			Price: 39900, Mileage: 23000, Year: 2023, FuelType: model.FuelDiesel,
			Transmission: model.TransAutomatic, HorsePower: 200, Location: "Stuttgart",
			Color: "Obsidianschwarz", Doors: 4, DealerName: "Mercedes Center Stuttgart",
			CreatedAt: time.Now().Add(-2 * 24 * time.Hour),
		},
		{
			ID: "m008", Title: "VW Golf 8 GTI 2.0 TSI DSG", Brand: "VW", Model: "Golf",
			Price: 32500, Mileage: 18000, Year: 2023, FuelType: model.FuelBenzin,
			Transmission: model.TransAutomatic, HorsePower: 245, Location: "Wolfsburg",
			Color: "Tornado Rot", Doors: 5, DealerName: "Autostadt Wolfsburg",
			CreatedAt: time.Now().Add(-4 * 24 * time.Hour),
		},
		{
			ID: "m009", Title: "MAN TGE 3.180 Kastenwagen", Brand: "MAN", Model: "TGE",
			Price: 35900, Mileage: 34000, Year: 2022, FuelType: model.FuelDiesel,
			Transmission: model.TransAutomatic, HorsePower: 177, Location: "Hannover",
			Color: "Weiß", Doors: 4, DealerName: "MAN Truck & Bus Hannover",
			CreatedAt: time.Now().Add(-6 * 24 * time.Hour),
		},
		{
			ID: "m010", Title: "Opel Corsa-e Elegance", Brand: "Opel", Model: "Corsa-e",
			Price: 18900, Mileage: 29000, Year: 2021, FuelType: model.FuelElektro,
			Transmission: model.TransAutomatic, HorsePower: 136, Location: "Frankfurt",
			Color: "Voltaic Blau", Doors: 5, DealerName: "Opel Zentrum Frankfurt",
			CreatedAt: time.Now().Add(-3 * 24 * time.Hour),
		},
		{
			ID: "m011", Title: "BMW X3 xDrive30d M Sport", Brand: "BMW", Model: "X3",
			Price: 45900, Mileage: 41000, Year: 2022, FuelType: model.FuelDiesel,
			Transmission: model.TransAutomatic, HorsePower: 286, Location: "Hamburg",
			Color: "Phytonicblau", Doors: 5, DealerName: "BMW Niederlassung Hamburg",
			CreatedAt: time.Now().Add(-1 * 24 * time.Hour),
		},
		{
			ID: "m012", Title: "Hyundai IONIQ 5 Uniq 77.4 kWh", Brand: "Hyundai", Model: "IONIQ 5",
			Price: 36500, Mileage: 15000, Year: 2023, FuelType: model.FuelElektro,
			Transmission: model.TransAutomatic, HorsePower: 325, Location: "Düsseldorf",
			Color: "Digital Teal", Doors: 5, DealerName: "Autohaus Kirsch Düsseldorf",
			CreatedAt: time.Now().Add(-2 * 24 * time.Hour),
		},
		{
			ID: "m013", Title: "IVECO Daily 35S16 Kastenwagen", Brand: "IVECO", Model: "Daily",
			Price: 22500, Mileage: 78000, Year: 2020, FuelType: model.FuelDiesel,
			Transmission: model.TransManual, HorsePower: 160, Location: "Hamburg",
			Color: "Weiß", Doors: 4, DealerName: "IVECO Hamburg Nord",
			CreatedAt: time.Now().Add(-8 * 24 * time.Hour),
		},
		{
			ID: "m014", Title: "Porsche Taycan 4S Performance", Brand: "Porsche", Model: "Taycan",
			Price: 72900, Mileage: 22000, Year: 2022, FuelType: model.FuelElektro,
			Transmission: model.TransAutomatic, HorsePower: 490, Location: "Stuttgart",
			Color: "Eisgrau-Metallic", Doors: 4, DealerName: "Porsche Zentrum Stuttgart",
			CreatedAt: time.Now().Add(-5 * 24 * time.Hour),
		},
		{
			ID: "m015", Title: "Skoda Octavia Combi 2.0 TDI Style", Brand: "Skoda", Model: "Octavia",
			Price: 24900, Mileage: 55000, Year: 2021, FuelType: model.FuelDiesel,
			Transmission: model.TransAutomatic, HorsePower: 150, Location: "Leipzig",
			Color: "Lava Blau", Doors: 5, DealerName: "Autohaus Liebe Leipzig",
			CreatedAt: time.Now().Add(-4 * 24 * time.Hour),
		},
		{
			ID: "m016", Title: "Renault Kangoo E-Tech Electric", Brand: "Renault", Model: "Kangoo",
			Price: 27500, Mileage: 12000, Year: 2023, FuelType: model.FuelElektro,
			Transmission: model.TransAutomatic, HorsePower: 122, Location: "Köln",
			Color: "Weiß", Doors: 5, DealerName: "Renault Retail Group Köln",
			CreatedAt: time.Now().Add(-2 * 24 * time.Hour),
		},
		{
			ID: "m017", Title: "Toyota RAV4 Hybrid AWD-i", Brand: "Toyota", Model: "RAV4",
			Price: 33900, Mileage: 31000, Year: 2022, FuelType: model.FuelHybrid,
			Transmission: model.TransAutomatic, HorsePower: 222, Location: "Nürnberg",
			Color: "Emotional Red", Doors: 5, DealerName: "Toyota Schmidt Nürnberg",
			CreatedAt: time.Now().Add(-6 * 24 * time.Hour),
		},
		{
			ID: "m018", Title: "Mercedes-Benz Vito 114 CDI Tourer Pro", Brand: "Mercedes-Benz", Model: "Vito",
			Price: 28900, Mileage: 62000, Year: 2021, FuelType: model.FuelDiesel,
			Transmission: model.TransAutomatic, HorsePower: 136, Location: "Hamburg",
			Color: "Cavansitblau", Doors: 5, DealerName: "Mercedes-Benz Hamburg Süd",
			CreatedAt: time.Now().Add(-3 * 24 * time.Hour),
		},
		{
			ID: "m019", Title: "Seat Leon FR 1.5 eTSI DSG", Brand: "Seat", Model: "Leon",
			Price: 22900, Mileage: 42000, Year: 2021, FuelType: model.FuelBenzin,
			Transmission: model.TransAutomatic, HorsePower: 150, Location: "Berlin",
			Color: "Magnetic Tech", Doors: 5, DealerName: "Seat Berlin Mitte",
			CreatedAt: time.Now().Add(-5 * 24 * time.Hour),
		},
		{
			ID: "m020", Title: "Peugeot Boxer L3H2 2.2 BlueHDi", Brand: "Peugeot", Model: "Boxer",
			Price: 26900, Mileage: 48000, Year: 2021, FuelType: model.FuelDiesel,
			Transmission: model.TransManual, HorsePower: 165, Location: "Dortmund",
			Color: "Weiß", Doors: 4, DealerName: "Peugeot Professional Center Dortmund",
			CreatedAt: time.Now().Add(-7 * 24 * time.Hour),
		},
	}
}
