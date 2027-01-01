package capture

import (
	"testing"

	"eerouter/internal/domain"
)

func TestDefaultSettingsValid(t *testing.T) {
	s := DefaultSettings()
	s.Normalize()
	if err := s.Validate(); err != nil {
		t.Fatalf("defaults must be valid: %v", err)
	}
	if s.TTLSeconds != 86400 || s.RetentionDays != 30 || s.FlushIntervalSeconds != 30 || s.MaxBodyBytes != 262144 {
		t.Fatalf("unexpected defaults: %+v", s)
	}
}

func TestSettingsValidate(t *testing.T) {
	base := DefaultSettings()
	cases := []func(*Settings){
		func(s *Settings) { s.TTLSeconds = 10 },
		func(s *Settings) { s.RetentionDays = -1 },
		func(s *Settings) { s.FlushIntervalSeconds = 1 },
		func(s *Settings) { s.BatchSize = 5000 },
		func(s *Settings) { s.MaxBodyBytes = 10 },
		func(s *Settings) { s.MinTotalTokens = 50; s.MaxTotalTokens = 10 },
		func(s *Settings) { s.Keyword = string(make([]rune, 201)) },
		func(s *Settings) { s.CaptureRequest = false; s.CaptureResponse = false },
	}
	for i, mutate := range cases {
		s := base
		mutate(&s)
		if err := s.Validate(); !domain.IsValidation(err) {
			t.Errorf("case %d: expected validation error, got %v", i, err)
		}
	}
	// Disabled capture is valid even with both capture flags off.
	s := base
	s.Enabled = false
	s.CaptureRequest, s.CaptureResponse = false, false
	if err := s.Validate(); err != nil {
		t.Errorf("disabled config should validate: %v", err)
	}
	// Retention 0 means keep forever and is valid.
	s = base
	s.RetentionDays = 0
	if err := s.Validate(); err != nil {
		t.Errorf("retention 0 should validate: %v", err)
	}
}

func TestSettingsMatches(t *testing.T) {
	rec := &domain.CacheRecord{
		VirtualAccountID: 3, VirtualModelID: 9, TotalTokens: 50, Success: true,
		RequestBody: `{"messages":[{"content":"Hello World"}]}`, ResponseBody: "some ANSWER",
	}
	yes := DefaultSettings()
	yes.Normalize()
	if !yes.Matches(rec) {
		t.Fatal("default settings should match a successful record")
	}
	cases := []struct {
		mutate func(*Settings)
		want   bool
	}{
		{func(s *Settings) { s.Enabled = false }, false},
		{func(s *Settings) { s.OnlySuccessful = true }, true},
		{func(s *Settings) { s.VirtualAccountIDs = []int64{3} }, true},
		{func(s *Settings) { s.VirtualAccountIDs = []int64{4} }, false},
		{func(s *Settings) { s.VirtualModelIDs = []int64{9, 8} }, true},
		{func(s *Settings) { s.VirtualModelIDs = []int64{8} }, false},
		{func(s *Settings) { s.MinTotalTokens = 50 }, true},
		{func(s *Settings) { s.MinTotalTokens = 51 }, false},
		{func(s *Settings) { s.MaxTotalTokens = 50 }, true},
		{func(s *Settings) { s.MaxTotalTokens = 49 }, false},
		{func(s *Settings) { s.Keyword = "hello" }, true},
		{func(s *Settings) { s.Keyword = "answer" }, true},
		{func(s *Settings) { s.Keyword = "missing" }, false},
	}
	for i, tc := range cases {
		s := yes
		tc.mutate(&s)
		if got := s.Matches(rec); got != tc.want {
			t.Errorf("case %d: Matches = %v, want %v", i, got, tc.want)
		}
	}
	failed := *rec
	failed.Success = false
	s := yes
	s.OnlySuccessful = true
	if s.Matches(&failed) {
		t.Error("only_successful should exclude failed requests")
	}
	s.OnlySuccessful = false
	if !s.Matches(&failed) {
		t.Error("failed requests should match when only_successful is off")
	}
}

func TestNormalizeDedupe(t *testing.T) {
	s := DefaultSettings()
	s.VirtualAccountIDs = []int64{3, 3, 0, -1, 5}
	s.VirtualModelIDs = []int64{2, 2}
	s.Normalize()
	if len(s.VirtualAccountIDs) != 2 || s.VirtualAccountIDs[0] != 3 || s.VirtualAccountIDs[1] != 5 {
		t.Errorf("account ids not deduped: %v", s.VirtualAccountIDs)
	}
	if len(s.VirtualModelIDs) != 1 {
		t.Errorf("model ids not deduped: %v", s.VirtualModelIDs)
	}
}
