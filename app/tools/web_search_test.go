//go:build windows || darwin

package tools

import (
	"encoding/json"
	"testing"
)

func TestSearchResultLimit(t *testing.T) {
	var args map[string]any
	if err := json.Unmarshal([]byte(`{"topn":2,"max_results":3}`), &args); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		value any
		want  int
	}{
		{args["topn"], 2},
		{args["max_results"], 3},
		{4, 4},
		{nil, 5},
		{0, 5},
		{-1.0, 5},
		{1.5, 5},
		{"2", 5},
	} {
		if got := searchResultLimit(tt.value); got != tt.want {
			t.Errorf("searchResultLimit(%T(%v)) = %d, want %d", tt.value, tt.value, got, tt.want)
		}
	}
}
