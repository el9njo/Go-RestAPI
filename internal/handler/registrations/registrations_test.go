package registrations

import (
	"reflect"
	"testing"
	"time"
)

func TestMergeConfigurations(t *testing.T) {
	oldConfig := map[string]interface{}{
		"Id":         int64(2),
		"Country":    "Sweden",
		"IsoCode":    "SE",
		"LastChange": time.Date(2024, time.April, 5, 15, 15, 29, 764086, time.Local),
		"Feature": map[string]interface{}{
			"Temperature":      true,
			"Precipitation":    false,
			"Capital":          true,
			"Coordinates":      true,
			"Population":       true,
			"Area":             true,
			"TargetCurrencies": []interface{}{"EUR", "NOK", "USD"},
		},
	}

	mergeConfig := map[string]interface{}{
		"country": "Norway",
		"isoCode": "NO",
		"feature": map[string]interface{}{
			"precipitation":    true,
			"targetCurrencies": []interface{}{"EUR", "USD"},
		},
	}

	expected := map[string]interface{}{
		"Id":         int64(2),
		"Country":    "Norway",
		"IsoCode":    "NO",
		"LastChange": time.Date(2024, time.April, 5, 15, 15, 29, 764086, time.Local),
		"Feature": map[string]interface{}{
			"Temperature":      true,
			"Precipitation":    true,
			"Capital":          true,
			"Coordinates":      true,
			"Population":       true,
			"Area":             true,
			"TargetCurrencies": []interface{}{"EUR", "USD"},
		},
	}

	got := mergeConfigurations(oldConfig, mergeConfig)
	if !reflect.DeepEqual(expected, got) {
		t.Errorf("got:\n%v\n, but expected:\n%v\n", got, expected)
	}

}
