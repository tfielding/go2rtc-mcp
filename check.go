package main

// -check: load the configuration and try go2rtc without starting the server, so a
// mistake shows up before a restart instead of as a server that quietly does the wrong thing.

import (
	"context"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/tfielding/go2rtc-mcp/internal/go2rtc"
)

// checkTimeout bounds the whole check, for a go2rtc that doesn't answer.
const checkTimeout = 30 * time.Second

// runCheck prints a report to out and returns the exit code: 1 if the config is invalid,
// 0 otherwise. A go2rtc that doesn't answer is a warning: the server copes with it while
// it runs, failing only the calls that need it.
func runCheck(out io.Writer) int {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintf(out, "✗ config: %v\n", err)
		return 1
	}
	auth := "off"
	if cfg.token != "" {
		auth = "on"
	}
	fmt.Fprintf(out, "✓ config: listening on %s, /mcp auth %s\n", cfg.listen, auth)

	ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
	defer cancel()
	warnings := 0
	warn := func(format string, args ...any) {
		warnings++
		fmt.Fprintf(out, "! "+format+"\n", args...)
	}

	// go2rtc: reachable, and the cameras the settings name actually exist.
	src := go2rtc.New(cfg.go2rtcURL, cfg.go2rtcUser, cfg.go2rtcPass, cfg.timeout)
	streams, err := src.Streams(ctx)
	if err != nil {
		warn("go2rtc at %s: %s", cfg.go2rtcURL, oneLine(err))
	} else {
		fmt.Fprintf(out, "✓ go2rtc at %s: %d cameras: %s\n", cfg.go2rtcURL, len(streams), cmp(strings.Join(streams, ", "), "none"))
		have := make(map[string]bool, len(streams))
		for _, s := range streams {
			have[strings.ToLower(s)] = true
		}
		var missing []string
		for name := range cfg.opt.Allowed {
			if !have[name] {
				missing = append(missing, name)
			}
		}
		if len(missing) > 0 {
			slices.Sort(missing)
			warn("CAMERAS names %s, which go2rtc doesn't have", strings.Join(missing, ", "))
		}
		for _, pat := range cfg.opt.Exclude {
			matched := false
			for name := range have {
				if ok, _ := path.Match(pat, name); ok {
					matched = true
					break
				}
			}
			if !matched {
				warn("EXCLUDE_CAMERAS pattern %q matches no camera", pat)
			}
		}
	}

	switch {
	case warnings > 0:
		fmt.Fprintf(out, "\nThe server would start, with %d warning(s) above.\n", warnings)
	default:
		fmt.Fprintln(out, "\nAll good.")
	}
	return 0
}

func cmp(v, otherwise string) string {
	if v == "" {
		return otherwise
	}
	return v
}

func oneLine(err error) string {
	return strings.Join(strings.Fields(err.Error()), " ")
}
