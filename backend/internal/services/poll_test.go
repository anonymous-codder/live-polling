package services

import "testing"

func TestCleanPoll(t *testing.T) {
	tests := []struct {
		name     string
		question string
		options  []string
		wantErr  bool
	}{
		{"valid poll", "Best language?", []string{"Go", "Python"}, false},
		{"spaces are trimmed", "  Best language?  ", []string{" Go ", "Python "}, false},
		{"question too short", "Hi", []string{"A", "B"}, true},
		{"only one option", "Best language?", []string{"Go"}, true},
		{"duplicate options ignoring case", "Best language?", []string{"Go", "go"}, true},
		{"blank option", "Best language?", []string{"Go", "   "}, true},
		{"too many options", "Best language?", []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := cleanPoll(tt.question, tt.options)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestCleanPollTrimsInput(t *testing.T) {
	q, opts, err := cleanPoll("  Best language?  ", []string{" Go ", "Python "})
	if err != nil {
		t.Fatal(err)
	}
	if q != "Best language?" || opts[0] != "Go" || opts[1] != "Python" {
		t.Fatalf("input was not trimmed: %q %v", q, opts)
	}
}