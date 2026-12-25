package parser

import (
	"testing"
)

func TestParse_CommonUzbekListings(t *testing.T) {
	p := New()

	tests := []struct {
		name      string
		input     string
		wantBrand string
		wantModel string
		wantStore int
		wantCond  Condition
		wantBat   *int
		wantBox   bool
		wantUSD   float64
		wantUZS   float64
	}{
		{
			name:      "iphone 14 pro uzbek slang",
			input:     "iPhone 14 Pro 256gb, batareya 91%, karobka dok bor, ideal, 720$ @seller",
			wantBrand: "Apple",
			wantModel: "iPhone 14 Pro",
			wantStore: 256,
			wantCond:  ConditionUsed,
			wantBat:   intPtr(91),
			wantBox:   true,
			wantUSD:   720,
		},
		{
			name:      "ayfon russian/uzbek mix",
			input:     "Ayfon 13 pro max 256 gb batareyka 87% karobka bor ideal holat 650 dollar",
			wantBrand: "Apple",
			wantModel: "iPhone 13 Pro Max",
			wantStore: 256,
			wantCond:  ConditionUsed,
			wantBat:   intPtr(87),
			wantBox:   true,
			wantUSD:   650,
		},
		{
			name:      "samsung russian",
			input:     "Samsung Galaxy S23 Ultra 12/256 новый запечатанный 1150$",
			wantBrand: "Samsung",
			wantModel: "Galaxy S23 Ultra",
			wantStore: 256,
			wantCond:  ConditionNew,
			wantBox:   false,
			wantUSD:   1150,
		},
		{
			name:      "redmi uzbek price uzs",
			input:     "Redmi Note 12 Pro 8/256 b/u korobka dok bor 2 800 000 so'm",
			wantBrand: "Redmi",
			wantModel: "Redmi Note 12 Pro",
			wantStore: 256,
			wantCond:  ConditionUsed,
			wantBox:   true,
			wantUZS:   2800000,
		},
		{
			name:      "xiaomi note 13 uzs mln",
			input:     "Xiaomi Redmi Note 13 128GB yangi 3.5 mln so'm",
			wantBrand: "Redmi",
			wantModel: "Redmi Note 13",
			wantStore: 128,
			wantCond:  ConditionNew,
			wantUZS:   3500000,
		},
		{
			name:      "iphone 11 used no box",
			input:     "iPhone 11 64gb batareya 79% holati yaxshi 280$",
			wantBrand: "Apple",
			wantModel: "iPhone 11",
			wantStore: 64,
			wantCond:  ConditionUsed,
			wantBat:   intPtr(79),
			wantUSD:   280,
		},
		{
			name:      "samsung a54",
			input:     "Samsung A54 8/256 Yangi 420$ korobka dokument",
			wantBrand: "Samsung",
			wantModel: "Galaxy A54",
			wantStore: 256,
			wantCond:  ConditionNew,
			wantBox:   true,
			wantUSD:   420,
		},
		{
			name:      "pixel english",
			input:     "Google Pixel 8 Pro 256GB used battery 95% box included $700",
			wantBrand: "Google",
			wantModel: "Pixel 8 Pro",
			wantStore: 256,
			wantCond:  ConditionUsed,
			wantBat:   intPtr(95),
			wantBox:   true,
			wantUSD:   700,
		},
		{
			name:      "poco uzbek",
			input:     "Poco X6 Pro 12/512 yangi karobka dok 4 200 000 so'm",
			wantBrand: "POCO",
			wantModel: "POCO X6 Pro",
			wantStore: 512,
			wantCond:  ConditionNew,
			wantBox:   true,
			wantUZS:   4200000,
		},
		{
			name:      "iphone xr short",
			input:     "XR 64 ideal 210$",
			wantBrand: "Apple",
			wantModel: "iPhone XR",
			wantStore: 64,
			wantCond:  ConditionUsed,
			wantUSD:   210,
		},
		{
			name:      "se2022",
			input:     "iPhone SE 2022 128gb yangi 350$",
			wantBrand: "Apple",
			wantModel: "iPhone SE 2022",
			wantStore: 128,
			wantCond:  ConditionNew,
			wantUSD:   350,
		},
		{
			name:      "uzs bare number",
			input:     "Redmi 13C 8/256 yangi 1850000",
			wantBrand: "Redmi",
			wantModel: "Redmi 13C",
			wantStore: 256,
			wantCond:  ConditionNew,
			wantUZS:   1850000,
		},
		{
			name:      "russian bu",
			input:     "Айфон 12 128гб б/у акб 86% коробка 350$",
			wantBrand: "Apple",
			wantModel: "iPhone 12",
			wantStore: 128,
			wantCond:  ConditionUsed,
			wantBat:   intPtr(86),
			wantBox:   true,
			wantUSD:   350,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := p.Parse(tt.input)
			if got.Brand != tt.wantBrand {
				t.Fatalf("brand: got %q want %q (result=%+v)", got.Brand, tt.wantBrand, got)
			}
			if got.Model != tt.wantModel {
				t.Fatalf("model: got %q want %q (result=%+v)", got.Model, tt.wantModel, got)
			}
			if tt.wantStore != 0 && got.StorageGB != tt.wantStore {
				t.Fatalf("storage: got %d want %d (result=%+v)", got.StorageGB, tt.wantStore, got)
			}
			if got.Condition != tt.wantCond {
				t.Fatalf("condition: got %q want %q (result=%+v)", got.Condition, tt.wantCond, got)
			}
			if tt.wantBat != nil {
				if got.BatteryHealth == nil || *got.BatteryHealth != *tt.wantBat {
					t.Fatalf("battery: got %v want %v (result=%+v)", got.BatteryHealth, *tt.wantBat, got)
				}
			}
			if got.HasBoxDocs != tt.wantBox {
				t.Fatalf("box: got %v want %v (result=%+v)", got.HasBoxDocs, tt.wantBox, got)
			}
			if tt.wantUSD != 0 && got.PriceUSD != tt.wantUSD {
				t.Fatalf("usd: got %v want %v (result=%+v)", got.PriceUSD, tt.wantUSD, got)
			}
			if tt.wantUZS != 0 && got.PriceUZS != tt.wantUZS {
				t.Fatalf("uzs: got %v want %v (result=%+v)", got.PriceUZS, tt.wantUZS, got)
			}
			if got.ModelCanonical == "" {
				t.Fatalf("canonical should not be empty")
			}
		})
	}
}

func TestParse_BatteryAndIMEI(t *testing.T) {
	p := New()
	got := p.Parse("iPhone 14 128gb 88% batareya imei o'tgan 500$")
	if got.BatteryHealth == nil || *got.BatteryHealth != 88 {
		t.Fatalf("battery got %v", got.BatteryHealth)
	}
	if got.IMEIRegistered == nil || !*got.IMEIRegistered {
		t.Fatalf("imei should be true, got %v", got.IMEIRegistered)
	}

	got2 := p.Parse("iPhone 13 128gb imei yo'q 300$")
	if got2.IMEIRegistered == nil || *got2.IMEIRegistered {
		t.Fatalf("imei should be false, got %v", got2.IMEIRegistered)
	}
}

func TestParse_DoesNotConfuseRAMStorage(t *testing.T) {
	p := New()
	got := p.Parse("Samsung A54 8/256 yangi 420$")
	if got.StorageGB != 256 {
		t.Fatalf("storage got %d", got.StorageGB)
	}
	if got.RAMGB != 8 {
		t.Fatalf("ram got %d", got.RAMGB)
	}
}

func TestParse_ConfidenceAndWarnings(t *testing.T) {
	p := New()
	got := p.Parse("hello world")
	if got.Confidence != 0 {
		t.Fatalf("expected 0 confidence, got %v", got.Confidence)
	}
	if len(got.Warnings) == 0 {
		t.Fatalf("expected warnings")
	}
}

func TestNormalizeModelName(t *testing.T) {
	got := NormalizeModelName("Ayfon 14 Pro")
	if got != "iphone 14 pro" {
		t.Fatalf("got %q", got)
	}
}

func intPtr(v int) *int { return &v }
