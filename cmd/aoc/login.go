// AI generated aoc qol stuff
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/browserutils/kooky"
	_ "github.com/browserutils/kooky/browser/all" // register every browser's cookie store
)

// login finds adventofcode.com session cookies in local browser cookie stores,
// keeps the newest one the site accepts, and saves it to .aoc-session. If none
// works and stdin is a terminal, it asks for the cookie to be pasted instead.
func login() error {
	ctx := context.Background()
	cookies := kooky.TraverseCookies(ctx,
		kooky.Valid,
		kooky.DomainHasSuffix("adventofcode.com"),
		kooky.Name("session"),
	).Collect(ctx)

	// Newest first, one entry per distinct value.
	slices.SortFunc(cookies, func(a, b *kooky.Cookie) int { return b.Creation.Compare(a.Creation) })
	seen := map[string]bool{}
	for _, c := range cookies {
		if seen[c.Value] {
			continue
		}
		seen[c.Value] = true

		from := describe(c)
		ok, err := loggedIn(c.Value)
		if err != nil {
			return fmt.Errorf("checking cookie from %s: %w", from, err)
		}
		if !ok {
			fmt.Printf("reject session cookie from %s (no longer logged in)\n", from)
			continue
		}
		return saveSession(c.Value, from)
	}

	if len(seen) > 0 {
		fmt.Fprintf(os.Stderr, "found %d session cookie(s) but adventofcode.com rejected all of them\n", len(seen))
	} else {
		fmt.Fprintln(os.Stderr, "no adventofcode.com session cookie found in any readable browser")
		diagnose(ctx)
		if blocked := blockedBrowsers(); len(blocked) > 0 {
			fmt.Fprintf(os.Stderr, "\nmacOS blocked access to %s.\n"+
				"To let `make login` read them, give your terminal app Full Disk Access:\n"+
				"  System Settings → Privacy & Security → Full Disk Access → add your terminal, then restart it.\n",
				strings.Join(blocked, ", "))
		}
	}
	return promptSession()
}

// promptSession asks for the cookie on stdin, verifies it, and saves it.
func promptSession() error {
	if fi, err := os.Stdin.Stat(); err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return errors.New("no working session cookie; log in at https://adventofcode.com and retry, or set AOC_SESSION")
	}
	fmt.Fprint(os.Stderr, "\nOr paste it manually: in your browser's dev tools on adventofcode.com, open\n"+
		"Application (Chrome) / Storage (Firefox, Safari) → Cookies, and copy the value of `session`.\n"+
		"session cookie: ")
	var tok string
	if _, err := fmt.Fscanln(os.Stdin, &tok); err != nil || tok == "" {
		return errors.New("no session cookie entered")
	}
	tok = strings.TrimSpace(strings.TrimPrefix(tok, "session="))
	ok, err := loggedIn(tok)
	if err != nil {
		return fmt.Errorf("checking pasted cookie: %w", err)
	}
	if !ok {
		return errors.New("adventofcode.com did not accept that cookie; copy it again from a logged-in browser")
	}
	return saveSession(tok, "pasted value")
}

func saveSession(tok, from string) error {
	if err := os.WriteFile(".aoc-session", []byte(tok+"\n"), 0o600); err != nil {
		return err
	}
	fmt.Printf("saved  .aoc-session (session cookie from %s)\n", from)
	return nil
}

// blockedBrowsers lists installed browsers whose data directories macOS
// refuses to let this process read (TCC "operation not permitted").
func blockedBrowsers() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	dirs := []struct{ name, path string }{
		{"Safari", "Library/Containers/com.apple.Safari/Data/Library/Cookies"},
		{"Chrome", "Library/Application Support/Google/Chrome"},
		{"Firefox", "Library/Application Support/Firefox"},
		{"Edge", "Library/Application Support/Microsoft Edge"},
		{"Brave", "Library/Application Support/BraveSoftware"},
		{"Arc", "Library/Application Support/Arc"},
	}
	var blocked []string
	for _, d := range dirs {
		if _, err := os.ReadDir(home + "/" + d.path); errors.Is(err, fs.ErrPermission) {
			blocked = append(blocked, d.name)
		}
	}
	return blocked
}

// diagnose prints, per cookie store, what was found for adventofcode.com
// (cookie names and expiry only, never values) and any read errors, which
// kooky otherwise swallows. Browsers that simply aren't installed are omitted.
func diagnose(ctx context.Context) {
	fmt.Fprintln(os.Stderr, "cookie stores searched:")
	n := 0
	for store, err := range kooky.TraverseCookieStores(ctx) {
		if err != nil {
			if !absent(err) {
				fmt.Fprintf(os.Stderr, "  ! %v\n", err)
			}
			continue
		}
		var found []string
		var errs []error
		for c, err := range store.TraverseCookies(kooky.DomainHasSuffix("adventofcode.com")) {
			if err != nil {
				errs = append(errs, err)
				continue
			}
			state := "valid"
			if !kooky.Valid.Filter(c) {
				state = "expired/invalid, expires " + c.Expires.Format(time.DateOnly)
			}
			found = append(found, fmt.Sprintf("%s (%s)", c.Name, state))
		}
		store.Close()
		if len(found) == 0 && len(errs) > 0 && !slices.ContainsFunc(errs, func(e error) bool { return !absent(e) }) {
			continue // store file doesn't exist
		}
		n++
		fmt.Fprintf(os.Stderr, "  %s [%s] %s\n", store.Browser(), store.Profile(), store.FilePath())
		for i, err := range errs {
			if i == 3 {
				fmt.Fprintf(os.Stderr, "      ! ... %d more errors\n", len(errs)-3)
				break
			}
			fmt.Fprintf(os.Stderr, "      ! %v\n", err)
		}
		if len(found) == 0 {
			fmt.Fprintln(os.Stderr, "      no adventofcode.com cookies")
		} else {
			fmt.Fprintf(os.Stderr, "      adventofcode.com cookies: %s\n", strings.Join(found, ", "))
		}
	}
	if n == 0 {
		fmt.Fprintln(os.Stderr, "  (no readable cookie stores)")
	}
}

// absent reports whether err just means a browser or file isn't present.
func absent(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || err.Error() == "not implemented"
}

func describe(c *kooky.Cookie) string {
	if c.Browser == nil {
		return "unknown browser"
	}
	name := c.Browser.Browser()
	if p := c.Browser.Profile(); p != "" && !c.Browser.IsDefaultProfile() {
		name += " (" + p + ")"
	}
	return cmp.Or(name, "unknown browser")
}

// loggedIn reports whether adventofcode.com treats the session as logged in,
// judged by the presence of the "[Log Out]" link on the home page.
func loggedIn(session string) (bool, error) {
	req, err := http.NewRequest(http.MethodGet, "https://adventofcode.com/", nil)
	if err != nil {
		return false, err
	}
	req.AddCookie(&http.Cookie{Name: "session", Value: session})
	req.Header.Set("User-Agent", userAgent())
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, err
	}
	return resp.StatusCode == http.StatusOK && strings.Contains(string(body), "/auth/logout"), nil
}

// userAgent identifies this tool to AoC, which asks automated clients to do
// so. Set AOC_USER_AGENT to include your own contact details if you want to.
func userAgent() string {
	return cmp.Or(os.Getenv("AOC_USER_AGENT"), "advent-of-code input fetcher (Go net/http)")
}
