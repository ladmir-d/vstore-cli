package main

import "testing"

func TestEmptyVectorRejected(t *testing.T) {
	store := NewStore("unused.json")
	if err := store.Put("empty", []float64{}); err == nil {
		t.Fatal("expected empty vector error")
	}
}
