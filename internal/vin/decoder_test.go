package vin

import (
	"testing"
)

func TestValidateVIN(t *testing.T) {
	tests := []struct {
		name    string
		vin     string
		wantErr bool
	}{
		{"valid VIN", "WBAPH5C55BA123456", false},
		{"valid VIN lowercase", "wbaph5c55ba123456", false},
		{"too short", "WBAPH5C55BA1234", true},
		{"too long", "WBAPH5C55BA12345678", true},
		{"contains I", "WBAIH5C55BA123456", true},
		{"contains O", "WBAOH5C55BA123456", true},
		{"contains Q", "WBAQH5C55BA123456", true},
		{"empty", "", true},
		{"special chars", "WBAPH5C55BA12345!", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateVIN(tc.vin)
			if (err != nil) != tc.wantErr {
				t.Errorf("ValidateVIN(%q): got err=%v, wantErr=%v", tc.vin, err, tc.wantErr)
			}
		})
	}
}
