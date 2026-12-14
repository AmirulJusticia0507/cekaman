package normalizer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type fixture struct {
	Input    string  `json:"input"`
	Provider string  `json:"provider"`
	Expected *Entity `json:"expected"`
}

func TestSharedFixtures(t *testing.T) {
	path := filepath.Join("..", "..", "..", "shared", "normalizer", "fixtures.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []fixture
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	for _, test := range fixtures {
		t.Run(test.Input+"/"+test.Provider, func(t *testing.T) {
			got := NormalizeEntity(test.Input, test.Provider)
			gotJSON, _ := json.Marshal(got)
			wantJSON, _ := json.Marshal(test.Expected)
			if string(gotJSON) != string(wantJSON) {
				t.Fatalf("NormalizeEntity(%q, %q) = %s; want %s", test.Input, test.Provider, gotJSON, wantJSON)
			}
		})
	}
}

func TestNormalizationIsIdempotent(t *testing.T) {
	first := NormalizeEntity("0812 3456 7890", "")
	if first == nil {
		t.Fatal("expected phone to normalize")
	}
	second := NormalizeEntity(first.NormalizedValue, "")
	if second == nil || *first != *second {
		t.Fatalf("normalization is not idempotent: first=%+v second=%+v", first, second)
	}
}
