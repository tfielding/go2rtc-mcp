package main

import (
	"bytes"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRunCheck(t *testing.T) {
	t.Setenv("GO2RTC_URL", "")
	var out bytes.Buffer
	if code := runCheck(&out); code != 1 || !strings.Contains(out.String(), "✗ config: GO2RTC_URL is required") {
		t.Fatalf("missing GO2RTC_URL: exit %d, out %q", code, out.String())
	}

	fake := &fakeGo2rtc{offline: map[string]int{}}
	g := httptest.NewServer(fake)
	t.Cleanup(g.Close)
	t.Setenv("GO2RTC_URL", g.URL)
	t.Setenv("GO2RTC_USERNAME", "admin")
	t.Setenv("GO2RTC_PASSWORD", "secret")
	t.Setenv("CAMERAS", "")
	t.Setenv("EXCLUDE_CAMERAS", "")

	out.Reset()
	if code := runCheck(&out); code != 0 {
		t.Fatalf("healthy: exit %d, out %q", code, out.String())
	}
	for _, want := range []string{
		"✓ config: listening on :8090, /mcp auth off",
		"✓ go2rtc at " + g.URL + ": 3 cameras: Back_Yard, driveway, garage",
		"All good.",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("out missing %q:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "CAMPASS") {
		t.Errorf("credential leaked into the report:\n%s", out.String())
	}

	t.Setenv("CAMERAS", "driveway, attic")
	t.Setenv("EXCLUDE_CAMERAS", "doorbell_*")
	out.Reset()
	if code := runCheck(&out); code != 0 {
		t.Fatalf("warnings: exit %d, out %q", code, out.String())
	}
	for _, want := range []string{
		"! CAMERAS names attic, which go2rtc doesn't have",
		`! EXCLUDE_CAMERAS pattern "doorbell_*" matches no camera`,
		"The server would start, with 2 warning(s) above.",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("out missing %q:\n%s", want, out.String())
		}
	}

	// go2rtc down is a warning, not a failure: the server copes while it runs.
	t.Setenv("GO2RTC_URL", "http://127.0.0.1:1")
	out.Reset()
	if code := runCheck(&out); code != 0 || !strings.Contains(out.String(), "! go2rtc at http://127.0.0.1:1: ") {
		t.Fatalf("go2rtc down: exit %d, out %q", code, out.String())
	}
}
