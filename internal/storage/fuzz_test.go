package storage

import (
	"encoding/json"
	"testing"
)

func FuzzSaveFileDecoding(f *testing.F) {
	f.Add([]byte(`{"settings":{"music":0.5,"sfx":0.8},"scores":[{"name":"ACE","score":100,"wave":2,"date":"2026-12-08"}]}`))
	f.Add([]byte(`{"settings":`))
	f.Add([]byte(`{"unknown":{"nested":true},"scores":[]}`))

	f.Fuzz(func(t *testing.T, input []byte) {
		var data Data
		if err := json.Unmarshal(input, &data); err != nil {
			return
		}

		clean := sanitize(data)
		if clean.Settings.Music < 0 || clean.Settings.Music > 1 {
			t.Fatalf("sanitized music volume out of range: %v", clean.Settings.Music)
		}
		if clean.Settings.SFX < 0 || clean.Settings.SFX > 1 {
			t.Fatalf("sanitized SFX volume out of range: %v", clean.Settings.SFX)
		}
		if len(clean.Scores) > maxScores {
			t.Fatalf("sanitized score count %d exceeds limit %d", len(clean.Scores), maxScores)
		}
		for i, score := range clean.Scores {
			if len(score.Name) > 3 {
				t.Fatalf("sanitized score %d name exceeds three bytes: %q", i, score.Name)
			}
		}
	})
}
