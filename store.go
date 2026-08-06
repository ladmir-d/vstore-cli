package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
)

type Record struct {
	ID     string    `json:"id"`
	Vector []float64 `json:"vector"`
}

type Store struct {
	path    string
	records map[string][]float64
}

func NewStore(path string) *Store {
	return &Store{path: path, records: make(map[string][]float64)}
}

func LoadStore(path string) (*Store, error) {
	s := NewStore(path)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var payload struct {
		Records []Record `json:"records"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("read store: %w", err)
	}
	for _, rec := range payload.Records {
		if rec.ID == "" {
			return nil, errors.New("store contains empty id")
		}
		if err := validateVector(rec.Vector); err != nil {
			return nil, fmt.Errorf("record %q: %w", rec.ID, err)
		}
		s.records[rec.ID] = append([]float64(nil), rec.Vector...)
	}
	return s, nil
}

func (s *Store) Save() error {
	payload := struct {
		Records []Record `json:"records"`
	}{Records: make([]Record, 0, len(s.records))}
	for id, vec := range s.records {
		payload.Records = append(payload.Records, Record{ID: id, Vector: vec})
	}
	sort.Slice(payload.Records, func(i, j int) bool {
		return payload.Records[i].ID < payload.Records[j].ID
	})
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	dir := filepath.Dir(s.path)
	if dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) Put(id string, vec []float64) error {
	if id == "" {
		return errors.New("id must not be empty")
	}
	if err := validateVector(vec); err != nil {
		return err
	}
	s.records[id] = append([]float64(nil), vec...)
	return nil
}

func (s *Store) Get(id string) ([]float64, bool) {
	vec, ok := s.records[id]
	if !ok {
		return nil, false
	}
	return append([]float64(nil), vec...), true
}

func (s *Store) Delete(id string) bool {
	if _, ok := s.records[id]; !ok {
		return false
	}
	delete(s.records, id)
	return true
}

func (s *Store) List() []string {
	ids := make([]string, 0, len(s.records))
	for id := range s.records {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

type Match struct {
	ID    string  `json:"id"`
	Score float64 `json:"score"`
}

func (s *Store) Search(query []float64, k int) ([]Match, error) {
	if err := validateVector(query); err != nil {
		return nil, err
	}
	if k <= 0 {
		return nil, errors.New("k must be greater than zero")
	}
	matches := make([]Match, 0, len(s.records))
	for id, vec := range s.records {
		if len(vec) != len(query) {
			continue
		}
		matches = append(matches, Match{ID: id, Score: cosine(query, vec)})
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Score == matches[j].Score {
			return matches[i].ID < matches[j].ID
		}
		return matches[i].Score > matches[j].Score
	})
	if k < len(matches) {
		matches = matches[:k]
	}
	return matches, nil
}

func ReadVectorFile(path string) ([]float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var vec []float64
	if err := json.Unmarshal(data, &vec); err != nil {
		return nil, fmt.Errorf("parse vector file: %w", err)
	}
	if err := validateVector(vec); err != nil {
		return nil, err
	}
	return vec, nil
}

func validateVector(vec []float64) error {
	if len(vec) == 0 {
		return errors.New("vector must have at least one dimension")
	}
	for i, value := range vec {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("dimension %d is not finite", i)
		}
	}
	return nil
}

func cosine(a, b []float64) float64 {
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}
