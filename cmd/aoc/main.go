// AI generated aoc qol stuff
// Command aoc scaffolds Advent of Code solutions and downloads puzzle input.
//
//	go run ./cmd/aoc new   [-year 2026] [-day 1]   # scaffold YEAR/dayDD and fetch input
//	go run ./cmd/aoc input [-year 2026] [-day 1]   # (re)fetch input only
//	go run ./cmd/aoc login                         # copy session cookie from your browser
//
// Year and day default to today's puzzle (US Eastern time) during December.
// Input download needs your adventofcode.com session cookie, read from the
// AOC_SESSION env var or a .aoc-session file in the current directory.
package main

import (
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"text/template"
	"time"
)

//go:embed all:templates
var templates embed.FS

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd, args := os.Args[1], os.Args[2:]

	if cmd == "login" {
		if err := login(); err != nil {
			fatalf("%v", err)
		}
		return
	}

	flags := flag.NewFlagSet(cmd, flag.ExitOnError)
	defYear, defDay := today()
	year := flags.Int("year", defYear, "puzzle year")
	day := flags.Int("day", defDay, "puzzle day (1-25)")
	flags.Parse(args)

	if *day < 1 || *day > 25 {
		fatalf("day must be 1-25 (got %d); pass -day outside December", *day)
	}
	if *year < 2015 {
		fatalf("year must be 2015 or later (got %d)", *year)
	}
	dir := filepath.Join(fmt.Sprint(*year), fmt.Sprintf("day%02d", *day))

	switch cmd {
	case "new":
		if err := scaffold("go", dir, *year, *day); err != nil {
			fatalf("%v", err)
		}
		fallthrough
	case "input":
		if err := fetchInput(dir, *year, *day); err != nil {
			fmt.Fprintf(os.Stderr, "input not downloaded: %v\n", err)
			if cmd == "input" {
				os.Exit(1)
			}
		}
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: aoc <new|input> [-year YYYY] [-day D]\n       aoc login")
	os.Exit(2)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "aoc: "+format+"\n", args...)
	os.Exit(1)
}

// today returns the most recent puzzle's year and day. Puzzles unlock at
// midnight US Eastern; outside December the day defaults to 0 (must be set).
func today() (int, int) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		loc = time.FixedZone("EST", -5*60*60)
	}
	now := time.Now().In(loc)
	if now.Month() == time.December {
		return now.Year(), now.Day()
	}
	return now.Year() - 1, 0
}

// scaffold renders templates/<lang>/**/*.tmpl into dir, skipping files that
// already exist.
func scaffold(lang, dir string, year, day int) error {
	data := struct {
		Year, Day int
		DD        string
	}{year, day, fmt.Sprintf("%02d", day)}

	root := "templates/" + lang
	return fs.WalkDir(templates, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel := strings.TrimSuffix(strings.TrimPrefix(p, root+"/"), ".tmpl")
		dst := filepath.Join(dir, filepath.FromSlash(rel))
		if _, err := os.Stat(dst); err == nil {
			fmt.Printf("skip   %s (exists)\n", dst)
			return nil
		}
		tmpl, err := template.New(path.Base(p)).ParseFS(templates, p)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		f, err := os.Create(dst)
		if err != nil {
			return err
		}
		err = tmpl.Execute(f, data)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
		fmt.Printf("create %s\n", dst)
		return nil
	})
}

func session() (string, error) {
	if s := strings.TrimSpace(os.Getenv("AOC_SESSION")); s != "" {
		return s, nil
	}
	b, err := os.ReadFile(".aoc-session")
	if errors.Is(err, os.ErrNotExist) {
		return "", errors.New("no session cookie: run `make login`, set AOC_SESSION, or create .aoc-session")
	} else if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

func fetchInput(dir string, year, day int) error {
	dst := filepath.Join(dir, "input.txt")
	if _, err := os.Stat(dst); err == nil {
		fmt.Printf("skip   %s (exists)\n", dst)
		return nil
	}
	tok, err := session()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	url := fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", year, day)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.AddCookie(&http.Cookie{Name: "session", Value: tok})
	req.Header.Set("User-Agent", userAgent())

	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s: %s", url, resp.Status, strings.TrimSpace(string(body)))
	}
	if err := os.WriteFile(dst, body, 0o644); err != nil {
		return err
	}
	fmt.Printf("fetch  %s (%d bytes)\n", dst, len(body))
	return nil
}
