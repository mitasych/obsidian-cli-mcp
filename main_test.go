package main

import (
	"os"
	"testing"
	"time"
)

func TestParseTimeoutEnv(t *testing.T) {
	const key = "OBSIDIAN_TIMEOUT_TEST"
	tests := []struct {
		name string
		set  bool
		val  string
		want time.Duration
	}{
		{"unset", false, "", 0},
		{"empty", true, "", 0},
		{"duration seconds", true, "45s", 45 * time.Second},
		{"duration minutes", true, "2m", 2 * time.Minute},
		{"bare seconds", true, "60", 60 * time.Second},
		{"zero duration", true, "0s", 0},
		{"negative duration", true, "-5s", 0},
		{"negative bare", true, "-5", 0},
		{"zero bare", true, "0", 0},
		{"garbage", true, "abc", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.set {
				t.Setenv(key, tt.val)
			} else {
				os.Unsetenv(key)
			}
			if got := parseTimeoutEnv(key); got != tt.want {
				t.Errorf("parseTimeoutEnv(%q=%q) = %v, want %v", key, tt.val, got, tt.want)
			}
		})
	}
}