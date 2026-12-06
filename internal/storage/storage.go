package storage

import (
	"encoding/json"
	"sort"
	"time"
)

// Settings are persisted across sessions.
type Settings struct {
	Music    float64 `json:"music"`
	SFX      float64 `json:"sfx"`
	Shake    bool    `json:"shake"`
	AutoFire bool    `json:"autoFire"`
}

// DefaultSettings returns the out-of-the-box configuration.
func DefaultSettings() Settings {
	return Settings{Music: 0.34, SFX: 0.72, Shake: true, AutoFire: false}
}

// ScoreEntry is one high-score table row.
type ScoreEntry struct {
	Name  string `json:"name"`
	Score int64  `json:"score"`
	Wave  int    `json:"wave"`
	Date  string `json:"date"`
}

// Data is the complete save document.
type Data struct {
	Settings Settings     `json:"settings"`
	Scores   []ScoreEntry `json:"scores"`
	LastRun  int64        `json:"lastRun"`
}

// Store loads and saves data through a small platform backend.
type Store struct {
	data Data
}

const maxScores = 10

// New loads the save file, falling back to defaults on missing/corrupt data.
func New() *Store {
	s := &Store{data: Data{Settings: DefaultSettings()}}
	if raw := readSave(); len(raw) > 0 {
		var loaded Data
		if err := json.Unmarshal(raw, &loaded); err == nil {
			s.data = sanitize(loaded)
		}
	}
	return s
}

// Data returns the live save document.
func (s *Store) Data() *Data { return &s.data }

// Save persists the current document.
func (s *Store) Save() error {
	s.data = sanitize(s.data)
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	return writeSave(raw)
}

// Qualifies reports whether score would enter the top ten.
func (s *Store) Qualifies(score int64) bool {
	if score <= 0 {
		return false
	}
	if len(s.data.Scores) < maxScores {
		return true
	}
	return score > s.data.Scores[len(s.data.Scores)-1].Score
}

// AddScore inserts an entry, sorts the table and returns its 1-based rank
// (0 when it did not qualify).
func (s *Store) AddScore(entry ScoreEntry) int {
	if entry.Date == "" {
		entry.Date = time.Now().Format("2006-01-02")
	}
	if len(entry.Name) > 3 {
		entry.Name = entry.Name[:3]
	}
	if entry.Name == "" {
		entry.Name = "ACE"
	}
	if !s.Qualifies(entry.Score) {
		return 0
	}
	s.data.Scores = append(s.data.Scores, entry)
	sort.SliceStable(s.data.Scores, func(i, j int) bool {
		return s.data.Scores[i].Score > s.data.Scores[j].Score
	})
	rank := 0
	for i := range s.data.Scores {
		if s.data.Scores[i] == entry {
			rank = i + 1
			break
		}
	}
	if len(s.data.Scores) > maxScores {
		s.data.Scores = s.data.Scores[:maxScores]
	}
	return rank
}

// Best returns the highest recorded score.
func (s *Store) Best() int64 {
	if len(s.data.Scores) == 0 {
		return 0
	}
	return s.data.Scores[0].Score
}

// RecordRun stores the most recent run seed for debugging/replays.
func (s *Store) RecordRun(seed int64) {
	s.data.LastRun = seed
}

func sanitize(d Data) Data {
	d.Settings.Music = clamp01(d.Settings.Music)
	d.Settings.SFX = clamp01(d.Settings.SFX)
	if d.Settings.Music == 0 && d.Settings.SFX == 0 {
		// A zero-value document likely came from an old/partial save.
		d.Settings = DefaultSettings()
	}
	sort.SliceStable(d.Scores, func(i, j int) bool {
		return d.Scores[i].Score > d.Scores[j].Score
	})
	if len(d.Scores) > maxScores {
		d.Scores = d.Scores[:maxScores]
	}
	for i := range d.Scores {
		if len(d.Scores[i].Name) > 3 {
			d.Scores[i].Name = d.Scores[i].Name[:3]
		}
	}
	return d
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
