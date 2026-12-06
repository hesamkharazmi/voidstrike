package storage

import "testing"

func TestAddScoreSortsAndCaps(t *testing.T) {
	s := &Store{data: Data{Settings: DefaultSettings()}}
	for i := 0; i < 14; i++ {
		s.AddScore(ScoreEntry{Name: "ACE", Score: int64(100 + i*50), Wave: i + 1})
	}
	if len(s.data.Scores) != maxScores {
		t.Fatalf("scores = %d, want %d", len(s.data.Scores), maxScores)
	}
	if s.data.Scores[0].Score != 750 {
		t.Fatalf("top score = %d, want 750", s.data.Scores[0].Score)
	}
	if s.Best() != 750 {
		t.Fatalf("best = %d, want 750", s.Best())
	}
	if s.Qualifies(10) {
		t.Fatal("low score should not qualify")
	}
	if !s.Qualifies(9999) {
		t.Fatal("high score should qualify")
	}
}

func TestAddScoreReturnsRank(t *testing.T) {
	s := &Store{data: Data{Settings: DefaultSettings()}}
	s.AddScore(ScoreEntry{Name: "AAA", Score: 500})
	rank := s.AddScore(ScoreEntry{Name: "BBB", Score: 900})
	if rank != 1 {
		t.Fatalf("rank = %d, want 1", rank)
	}
	rank = s.AddScore(ScoreEntry{Name: "CCC", Score: 100})
	if rank != 3 {
		t.Fatalf("rank = %d, want 3", rank)
	}
	if s.Qualifies(0) {
		t.Fatal("zero score should never qualify")
	}
}

func TestSanitizeClampsAndSorts(t *testing.T) {
	d := sanitize(Data{
		Settings: Settings{Music: 4, SFX: -2},
		Scores: []ScoreEntry{
			{Name: "TOOLONG", Score: 10},
			{Name: "", Score: 99},
		},
	})
	if d.Settings.Music != 1 || d.Settings.SFX != 0 {
		t.Fatalf("settings not clamped: %+v", d.Settings)
	}
	if d.Scores[0].Score != 99 {
		t.Fatal("scores not sorted")
	}
	if len(d.Scores[0].Name) > 3 {
		t.Fatalf("name not truncated: %q", d.Scores[0].Name)
	}
}

func TestDefaultSettings(t *testing.T) {
	s := DefaultSettings()
	if s.Music <= 0 || s.Music > 1 || s.SFX <= 0 || s.SFX > 1 {
		t.Fatalf("invalid defaults: %+v", s)
	}
	if !s.Shake {
		t.Fatal("screen shake should default on")
	}
}
