// Copyright IBM Corp. 2013, 2025
// SPDX-License-Identifier: MPL-2.0

package qemu

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
)

func TestStepSetISO(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	// TempDir may sit behind a symlink (macOS), so compare against Getwd.
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(wd, "my image.qcow2")
	if err := os.WriteFile(local, []byte("disk"), 0o600); err != nil {
		t.Fatal(err)
	}
	slashed := filepath.ToSlash(local)
	if slashed[0] != '/' {
		slashed = "/" + slashed
	}
	fileURL := (&url.URL{Scheme: "file", Path: slashed}).String()

	ranges := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Accept-Ranges", "bytes")
	}))
	defer ranges.Close()

	for name, tc := range map[string]struct {
		urls []string
		want string
	}{
		"absolute path":             {[]string{local}, local},
		"relative path":             {[]string{"my image.qcow2"}, local},
		"file URL":                  {[]string{fileURL}, local},
		"HTTP with byte serving":    {[]string{ranges.URL}, ranges.URL},
		"missing file, then HTTP":   {[]string{"absent.qcow2", ranges.URL}, ranges.URL},
		"missing file":              {[]string{"absent.qcow2"}, ""},
		"directory is not an image": {[]string{wd}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			state := testState(t)
			step := &stepSetISO{ResultKey: "iso_path", Url: tc.urls}
			action := step.Run(context.Background(), state)

			if tc.want == "" {
				if action != multistep.ActionHalt {
					t.Fatalf("expected halt, got %#v with %v", action, state.Get("iso_path"))
				}
				return
			}
			if action != multistep.ActionContinue {
				t.Fatalf("expected continue, got %#v: %v", action, state.Get("error"))
			}
			if got := state.Get("iso_path"); got != tc.want {
				t.Fatalf("iso_path = %q, want %q", got, tc.want)
			}
		})
	}
}
