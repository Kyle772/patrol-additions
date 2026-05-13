package history

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func TestPerGroupMaxEntries(t *testing.T) {
	dbFile := "./history-test-per-group.db"
	os.Remove(dbFile)

	h, err := New(NewOptions{
		File:       dbFile,
		MaxEntries: 100,
		MaxEntriesByGroup: map[string]int{
			"narrow": 5,
		},
		MaxConcurrentWrites: 10,
		Groups: map[string]map[string]bool{
			"narrow": {"m": true},
			"wide":   {"w": true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()

	for i := 0; i < 20; i++ {
		if _, err := h.Append(Item{
			Group:      "narrow",
			Name:       "m",
			Type:       "metric",
			Metric:     float64(i),
			MetricUnit: "x",
			CreatedAt:  time.Now().Add(time.Duration(i) * time.Millisecond),
		}); err != nil {
			t.Fatal(err)
		}
	}
	narrowItems := h.GetGroupItems("narrow", "m")
	if len(narrowItems) != 5 {
		t.Fatalf("narrow group: want 5 items, got %d: %#v", len(narrowItems), narrowItems)
	}

	for i := 0; i < 20; i++ {
		if _, err := h.Append(Item{
			Group:      "wide",
			Name:       "w",
			Type:       "metric",
			Metric:     float64(i),
			MetricUnit: "x",
			CreatedAt:  time.Now().Add(time.Duration(100+i) * time.Millisecond),
		}); err != nil {
			t.Fatal(err)
		}
	}
	wideItems := h.GetGroupItems("wide", "w")
	if len(wideItems) != 20 {
		t.Fatalf("wide group: want 20 items, got %d", len(wideItems))
	}

	// Newest metric in narrow should be 19
	if fmt.Sprintf("%.0f", narrowItems[0].Metric) != "19" {
		t.Fatalf("narrow newest metric: want 19, got %v", narrowItems[0].Metric)
	}
}
