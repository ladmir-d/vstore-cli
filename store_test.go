package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPutGetDelete(t *testing.T) {
	store := NewStore("unused.json")
	if err := store.Put("rpc-a", []float64{1, 0, 0}); err != nil {
		t.Fatal(err)
	}
	got, ok := store.Get("rpc-a")
	if !ok {
		t.Fatal("expected id to exist")
	}
	if !reflect.DeepEqual(got, []float64{1, 0, 0}) {
		t.Fatalf("got %v", got)
	}
	got[0] = 99
	again, _ := store.Get("rpc-a")
	if again[0] != 1 {
		t.Fatal("Get should return a copy")
	}
	if !store.Delete("rpc-a") {
		t.Fatal("expected delete to report true")
	}
	if store.Delete("rpc-a") {
		t.Fatal("expected second delete to report false")
	}
}

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "vectors.json")
	store := NewStore(path)
	if err := store.Put("rpc-b", []float64{0, 1}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put("rpc-a", []float64{1, 0}); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	got := loaded.List()
	want := []string{"rpc-a", "rpc-b"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	vec, ok := loaded.Get("rpc-b")
	if !ok || !reflect.DeepEqual(vec, []float64{0, 1}) {
		t.Fatalf("unexpected vector %v", vec)
	}
}

func TestSearchOrdersByCosine(t *testing.T) {
	store := NewStore("unused.json")
	if err := store.Put("same", []float64{1, 0}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put("near", []float64{0.9, 0.1}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put("far", []float64{0, 1}); err != nil {
		t.Fatal(err)
	}
	matches, err := store.Search([]float64{1, 0}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 2 {
		t.Fatalf("got %d matches", len(matches))
	}
	if matches[0].ID != "same" || matches[1].ID != "near" {
		t.Fatalf("unexpected order: %+v", matches)
	}
	if matches[0].Score < matches[1].Score {
		t.Fatalf("scores not sorted: %+v", matches)
	}
}

func TestSearchRejectsBadInput(t *testing.T) {
	store := NewStore("unused.json")
	if _, err := store.Search([]float64{}, 3); err == nil {
		t.Fatal("expected empty query error")
	}
	if _, err := store.Search([]float64{1}, 0); err == nil {
		t.Fatal("expected k error")
	}
}

func TestReadVectorFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vec.json")
	if err := os.WriteFile(path, []byte("[0.25, 0.5, 0.75]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	vec, err := ReadVectorFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(vec, []float64{0.25, 0.5, 0.75}) {
		t.Fatalf("got %v", vec)
	}
}
