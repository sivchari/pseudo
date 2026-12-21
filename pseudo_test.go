package main

import (
	"bytes"
	"errors"
	"testing"

	"github.com/spf13/pflag"
)

func TestParseArgs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		args    []string
		want    config
		wantErr error
	}{
		{
			name: "old form with subcommand name",
			args: []string{"pseudo", "--owner", "o", "--repo", "r"},
			want: config{owner: "o", repo: "r"},
		},
		{
			name: "new form",
			args: []string{"--owner", "o", "--repo", "r", "--sha", "abc"},
			want: config{owner: "o", repo: "r", sha: "abc"},
		},
		{
			name:    "missing repo",
			args:    []string{"--owner", "o"},
			wantErr: ErrMissingFlags,
		},
		{
			name:    "missing owner",
			args:    []string{"--repo", "r"},
			wantErr: ErrMissingFlags,
		},
		{
			name:    "no args",
			wantErr: ErrMissingFlags,
		},
		{
			name:    "legacy help",
			args:    []string{"help", "pseudo"},
			wantErr: ErrMissingFlags,
		},
		{
			name:    "help flag",
			args:    []string{"--help"},
			wantErr: pflag.ErrHelp,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer
			got, err := parseArgs(tt.args, &out)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if out.Len() == 0 {
					t.Error("expected usage output")
				}
				return
			}
			if *got != tt.want {
				t.Errorf("got %+v, want %+v", *got, tt.want)
			}
		})
	}
}
