package export

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/vibrantgio/theme/tokens"
)

func lowerCamel(name string) string {
	return strings.ToLower(name[:1]) + name[1:]
}

// Both emitters spell their fields out by hand on purpose: the order and the
// prose per field are the sheet's, not reflection's. This walk makes sure the
// hand cannot forget one.
func TestEveryDensityFieldReachesTheSheetAndTheFile(t *testing.T) {
	cssNames := map[string]func(tokens.Density) float32{}
	for _, m := range densityMetrics {
		cssNames[m.name] = m.pick
	}

	// Read back off the emitted file rather than off the struct, so a field
	// that carries no json tag is caught too.
	raw, err := json.Marshal(densityMetricsOf(tokens.Comfortable))
	if err != nil {
		t.Fatalf("marshal DensityMetrics: %v", err)
	}
	var emitted map[string]float64
	if err := json.Unmarshal(raw, &emitted); err != nil {
		t.Fatalf("unmarshal DensityMetrics: %v", err)
	}

	rt := reflect.TypeOf(tokens.Density{})
	for i := 0; i < rt.NumField(); i++ {
		field := rt.Field(i)
		if field.Type.Kind() != reflect.Float32 {
			t.Fatalf("tokens.Density.%s is a %s; this walk reads the metrics as dp lengths",
				field.Name, field.Type)
		}
		name := kebab(field.Name)
		pick, ok := cssNames[name]
		if !ok {
			t.Errorf("tokens.Density.%s has no --density-%s in the sheet: a metric the token set carries and styles.css drops is a length no rule can reference",
				field.Name, name)
			continue
		}
		// Both settings, because the .compact block is generated from the
		// same entry and a pick reading the wrong field would show up in
		// exactly one of them.
		for _, d := range []struct {
			label string
			d     tokens.Density
		}{{"comfortable", tokens.Comfortable}, {"compact", tokens.Compact}} {
			want := reflect.ValueOf(d.d).Field(i).Interface().(float32)
			if got := pick(d.d); got != want {
				t.Errorf("--density-%s reads %v at %s, want tokens.Density.%s's %v",
					name, got, d.label, field.Name, want)
			}
		}

		key := lowerCamel(field.Name)
		got, ok := emitted[key]
		if !ok {
			t.Errorf("tokens.Density.%s has no %q in theme.json: a metric the file drops is a number the file cannot reproduce",
				field.Name, key)
			continue
		}
		if want := float64(reflect.ValueOf(tokens.Comfortable).Field(i).Interface().(float32)); got != want {
			t.Errorf("theme.json %s = %v, want tokens.Comfortable's %v", key, got, want)
		}
	}

	// The one entry with no field behind it: the chip height is a method, so
	// that its relation to the control height is stated once.
	if _, ok := cssNames["chip-height"]; !ok {
		t.Error("the sheet drops --density-chip-height, which tokens.Density states as a method rather than a field")
	}
}
