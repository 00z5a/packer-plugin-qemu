// Copyright IBM Corp. 2013, 2025
// SPDX-License-Identifier: MPL-2.0

package qemu

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/net"
	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
)

// This step set iso_patch to available url
type stepSetISO struct {
	ResultKey string
	Url       []string
}

func (s *stepSetISO) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get("ui").(packersdk.Ui)

	iso_path := ""

	for _, isoURL := range s.Url {
		if path, ok := localISOPath(isoURL); ok {
			iso_path = path
			continue
		}

		req, err := http.NewRequest("HEAD", isoURL, nil)
		if err != nil {
			continue
		}

		req.Header.Set("User-Agent", "Packer")

		httpClient := net.HttpClientWithEnvironmentProxy()

		res, err := httpClient.Do(req)
		if err == nil && (res.StatusCode >= 200 && res.StatusCode < 300) {
			if res.Header.Get("Accept-Ranges") == "bytes" {
				iso_path = isoURL
			}
		}
	}

	if iso_path == "" {
		err := fmt.Errorf("No byte serving support. The HTTP server must support Accept-Ranges=bytes")
		state.Put("error", err)
		ui.Error(err.Error())
		return multistep.ActionHalt
	}

	state.Put(s.ResultKey, iso_path)

	return multistep.ActionContinue
}

// localISOPath returns the absolute path of isoURL if it names an existing local
// file, either as a plain path or as a file:// URL. QEMU opens such a file
// directly, so it needs no HTTP byte serving.
func localISOPath(isoURL string) (string, bool) {
	path := isoURL
	if strings.HasPrefix(strings.ToLower(isoURL), "file://") {
		u, err := url.Parse(isoURL)
		if err != nil {
			return "", false
		}
		path = u.Path
		// file:///C:/image.iso has the path /C:/image.iso
		if filepath.VolumeName(strings.TrimPrefix(path, "/")) != "" {
			path = strings.TrimPrefix(path, "/")
		}
	}

	if info, err := os.Stat(path); err != nil || info.IsDir() {
		return "", false
	}

	// The path may be recorded as a backing file, which QEMU resolves relative
	// to the output disk rather than the working directory.
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", false
	}
	return abs, true
}

func (s *stepSetISO) Cleanup(state multistep.StateBag) {}
