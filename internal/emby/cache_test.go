package emby

import (
	"testing"
	"time"
)

func TestDiskCacheJSONAndBytes(t *testing.T) {
	dc := &DiskCache{dir: t.TempDir()}

	type sample struct {
		Name string `json:"name"`
		Num  int    `json:"num"`
	}
	in := sample{Name: "kage", Num: 42}
	dc.SetJSON("views", "all", time.Minute, in)

	var out sample
	if !dc.GetJSON("views", "all", &out) {
		t.Fatal("expected cache hit for views/all")
	}
	if out != in {
		t.Fatalf("got %+v, want %+v", out, in)
	}

	// Expired entry should miss
	dc.SetJSON("views", "expired", time.Nanosecond, in)
	time.Sleep(5 * time.Millisecond)
	if dc.GetJSON("views", "expired", &out) {
		t.Fatal("expected expired entry to miss")
	}

	// Bytes cache (posters)
	dc.SetBytes("poster", "item1", []byte{1, 2, 3, 4})
	gotBytes, ok := dc.GetBytes("poster", "item1", time.Minute)
	if !ok || len(gotBytes) != 4 {
		t.Fatalf("expected 4 cached poster bytes, got ok=%v len=%d", ok, len(gotBytes))
	}

	// ClearNamespace("") removes JSON but keeps posters
	dc.ClearNamespace("")
	if dc.GetJSON("views", "all", &out) {
		t.Fatal("expected views JSON cleared")
	}
	if _, ok := dc.GetBytes("poster", "item1", time.Minute); !ok {
		t.Fatal("expected poster bytes preserved on ClearNamespace(\"\")")
	}
}
