// Command deploycheck proves what Cloudflare does with a deployed Doors app, from the outside:
//
//	deploycheck https://app.example.com
//
// The page must answer, and must not come from Cloudflare's cache: it is live and personal. Each script and stylesheet
// the page names must come from the cache the second time it is asked for: Doors gives them addresses with their
// contents' hash in them and a long cache lifetime. It prints one line for each and exits 1 if any is wrong.
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: deploycheck https://<hostname>")
		os.Exit(2)
	}
	if !check(strings.TrimRight(os.Args[1], "/"), os.Stdout) {
		os.Exit(1)
	}
}

// check runs every check against the app at base and reports whether all passed.
func check(base string, out io.Writer) bool {
	ok := true
	report := func(pass bool, format string, args ...any) {
		mark := "ok  "
		if !pass {
			mark, ok = "FAIL", false
		}
		fmt.Fprintf(out, "%s  %s\n", mark, fmt.Sprintf(format, args...))
	}

	status, cache, body, err := get(base + "/")
	if err != nil {
		report(false, "the page: %v", err)
		return false
	}
	report(status == http.StatusOK, "the page answers: HTTP %d", status)
	report(cache != "" && cache != "HIT", "the page is not from Cloudflare's cache: cf-cache-status %s", orNone(cache))

	files := staticFiles(body)
	report(len(files) > 0, "the page names %d scripts and stylesheets", len(files))
	for _, file := range files {
		address := base + file
		if _, _, _, err := get(address); err != nil {
			report(false, "%s: %v", short(file), err)
			continue
		}
		time.Sleep(time.Second)
		_, cache, _, err := get(address)
		if err != nil {
			report(false, "%s: %v", short(file), err)
			continue
		}
		report(cache == "HIT", "%s comes from Cloudflare's cache the second time: cf-cache-status %s", short(file), orNone(cache))
	}
	return ok
}

func get(address string) (status int, cache string, body string, err error) {
	client := http.Client{Timeout: 20 * time.Second}
	res, err := client.Get(address)
	if err != nil {
		return 0, "", "", err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	return res.StatusCode, res.Header.Get("Cf-Cache-Status"), string(raw), err
}

var fileRef = regexp.MustCompile(`(?:src|href)="(/[^"]+\.(?:js|css))"`)

// staticFiles is the scripts and stylesheets a page names on its own host, each once, in the page's order.
func staticFiles(page string) []string {
	var files []string
	seen := map[string]bool{}
	for _, m := range fileRef.FindAllStringSubmatch(page, -1) {
		if u, err := url.Parse(m[1]); err == nil && !seen[u.Path] {
			seen[u.Path] = true
			files = append(files, m[1])
		}
	}
	return files
}

// short is a file's name without the folders before it.
func short(file string) string {
	return file[strings.LastIndex(file, "/")+1:]
}

func orNone(s string) string {
	if s == "" {
		return "missing (not behind Cloudflare?)"
	}
	return s
}
