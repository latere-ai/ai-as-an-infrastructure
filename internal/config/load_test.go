// SPDX-FileCopyrightText: 2026 Latere AI
// SPDX-License-Identifier: MIT

package config

import (
	"errors"
	"testing"
)

// TestLoadReadsTheEnvironment pins the variable names the Secret and the
// deployment manifests set, and that an unset variable stays empty so the
// server can tell "no database" from a configured one.
func TestLoadReadsTheEnvironment(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  map[string]string
		want Config
	}{
		{
			name: "everything set",
			env: map[string]string{
				"DATABASE_URL":      "postgres://direct/aaai",
				"DATABASE_POOL_URL": "postgres://pooled/aaai",
				"LISTEN_ADDR":       "127.0.0.1:9000",
			},
			want: Config{
				DatabaseURL:     "postgres://direct/aaai",
				DatabasePoolURL: "postgres://pooled/aaai",
				ListenAddr:      "127.0.0.1:9000",
			},
		},
		{
			name: "nothing set",
			env:  map[string]string{},
			want: Config{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Clear first so a value in the developer's shell cannot leak in,
			// then set what the case names.
			for _, k := range []string{"DATABASE_URL", "DATABASE_POOL_URL", "LISTEN_ADDR"} {
				t.Setenv(k, "")
			}
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			got, err := Load()
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if *got != tc.want {
				t.Fatalf("Load() = %+v, want %+v", *got, tc.want)
			}
		})
	}
}

// TestLoadReturnsTheParseError proves a failure to parse the environment is
// returned and yields no half-filled Config, so the server refuses to start
// rather than running on defaults it did not choose.
func TestLoadReturnsTheParseError(t *testing.T) {
	boom := errors.New("bad environment")
	prev := parseEnv
	t.Cleanup(func() { parseEnv = prev })
	parseEnv = func(any) error { return boom }

	cfg, err := Load()
	if !errors.Is(err, boom) {
		t.Fatalf("Load() error = %v, want %v", err, boom)
	}
	if cfg != nil {
		t.Fatalf("Load() = %+v, want nil on error", cfg)
	}
}
