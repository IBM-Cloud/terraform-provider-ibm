// Copyright IBM Corp. 2026 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package registry

import "testing"

func TestBytesToMegabytes(t *testing.T) {
	cases := map[int64]int64{-1: -1, 0: 0, 524288000: 500, 5368709120: 5120}
	for in, want := range cases {
		if got := bytesToMegabytes(in); got != want {
			t.Errorf("bytesToMegabytes(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestNormalizeCrEndpoint(t *testing.T) {
	cases := map[string]string{
		"us.icr.io":                 "https://us.icr.io",
		"//us.icr.io":               "https://us.icr.io",
		"https://us.icr.io/":        "https://us.icr.io",
		"https://private.de.icr.io": "https://private.de.icr.io",
		"http://localhost:8080":     "http://localhost:8080",
	}
	for in, want := range cases {
		if got := normalizeCrEndpoint(in); got != want {
			t.Errorf("normalizeCrEndpoint(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseCrQuotaImportID(t *testing.T) {
	cases := []struct {
		id               string
		endpoint         string
		storage, traffic bool
	}{
		{"us.icr.io", "https://us.icr.io", true, true},
		{"https://de.icr.io,storage", "https://de.icr.io", true, false},
		{"jp.icr.io, Traffic", "https://jp.icr.io", false, true},
	}
	for _, c := range cases {
		e, s, tr, err := parseCrQuotaImportID(c.id)
		if err != nil || e != c.endpoint || s != c.storage || tr != c.traffic {
			t.Errorf("parseCrQuotaImportID(%q) = %q %v %v %v", c.id, e, s, tr, err)
		}
	}
	for _, bad := range []string{"", ",storage", "us.icr.io,plan", "us.icr.io,storage,traffic"} {
		if _, _, _, err := parseCrQuotaImportID(bad); err == nil {
			t.Errorf("parseCrQuotaImportID(%q): expected an error", bad)
		}
	}
}

func TestValidateCrEndpoint(t *testing.T) {
	valid := []string{
		"icr.io",
		"us.icr.io",
		"jp2.icr.io",
		"private.de.icr.io",
		"private.icr.io",
		"https://us.icr.io",
		"https://us.icr.io/",
		"US.ICR.IO",
	}
	for _, e := range valid {
		if err := validateCrEndpoint(e); err != nil {
			t.Errorf("validateCrEndpoint(%q) = %v, want nil", e, err)
		}
	}
	invalid := []string{
		"http://us.icr.io",
		"https://collector.example.com",
		"us.icr.io.example.com",
		"example.com/us.icr.io",
		"https://us.icr.io:8443",
		"https://user@us.icr.io",
		"https://us.icr.io/api",
		"https://us.icr.io?x=1",
		"https://evilicr.io",
		"https://us.icr.io#frag",
	}
	for _, e := range invalid {
		if err := validateCrEndpoint(e); err == nil {
			t.Errorf("validateCrEndpoint(%q) = nil, want an error", e)
		}
	}
}
