// Package update checks GitHub Releases for a newer PC Closer version and
// installs it. It only contacts the network when the user asks for a check
// or keeps automatic checks turned on in Settings.
package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// LatestReleaseURL is the public GitHub API endpoint for the newest release.
	LatestReleaseURL = "https://api.github.com/repos/berksemerci/pc-closer/releases/latest"
	// ReleasesPage is where users download new versions. It redirects to the
	// newest release's page.
	ReleasesPage = "https://github.com/berksemerci/pc-closer/releases/latest"
	// DownloadBase is where release files are published, one folder per tag.
	DownloadBase = "https://github.com/berksemerci/pc-closer/releases/download/"

	releaseLinkPrefix = "https://github.com/berksemerci/pc-closer/releases/"
	releaseTagPrefix  = releaseLinkPrefix + "tag/"
	maxResponseBytes  = 1 << 20
)

// Release describes the newest published version.
type Release struct {
	Version string // without a leading "v", such as "1.0.1"
	URL     string // release page on github.com
}

// Checker asks GitHub for the latest release.
type Checker struct {
	Client *http.Client
	// Endpoint is the GitHub API address, asked when the releases page does
	// not name a version.
	Endpoint string
	// Page is the "latest release" page whose redirect names the newest tag.
	// It is not limited by the API's hourly quota. Empty skips it.
	Page string
}

func NewChecker() *Checker {
	return &Checker{Client: &http.Client{Timeout: 15 * time.Second}, Endpoint: LatestReleaseURL, Page: ReleasesPage}
}

// Latest returns the newest published release. It reads the redirect of the
// releases page first and asks the API only when that does not work.
func (c *Checker) Latest(ctx context.Context) (Release, error) {
	if c.Page != "" {
		if release, err := c.latestFromPage(ctx); err == nil {
			return release, nil
		}
	}
	return c.latestFromAPI(ctx)
}

func (c *Checker) latestFromPage(ctx context.Context) (Release, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodHead, c.Page, nil)
	if err != nil {
		return Release{}, err
	}
	request.Header.Set("User-Agent", userAgent)
	client := *c.client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	response, err := client.Do(request)
	if err != nil {
		return Release{}, err
	}
	response.Body.Close()
	link := response.Header.Get("Location")
	if !strings.HasPrefix(link, releaseTagPrefix) {
		return Release{}, fmt.Errorf("the releases page answered %s without a release", response.Status)
	}
	version := strings.TrimPrefix(strings.TrimPrefix(link, releaseTagPrefix), "v")
	if _, ok := parse(version); !ok {
		return Release{}, errors.New("the latest release has no valid version")
	}
	return Release{Version: version, URL: link}, nil
}

func (c *Checker) latestFromAPI(ctx context.Context) (Release, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Endpoint, nil)
	if err != nil {
		return Release{}, err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", userAgent)
	response, err := c.client().Do(request)
	if err != nil {
		return Release{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("GitHub returned %s", response.Status)
	}
	var payload struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseBytes)).Decode(&payload); err != nil {
		return Release{}, fmt.Errorf("read release: %w", err)
	}
	version := strings.TrimPrefix(strings.TrimSpace(payload.TagName), "v")
	if _, ok := parse(version); !ok {
		return Release{}, errors.New("the latest release has no valid version")
	}
	link := payload.HTMLURL
	if !strings.HasPrefix(link, releaseLinkPrefix) {
		link = ReleasesPage
	}
	return Release{Version: version, URL: link}, nil
}

const userAgent = "pc-closer-update-check"

func (c *Checker) client() *http.Client {
	if c.Client != nil {
		return c.Client
	}
	return http.DefaultClient
}

// Newer reports whether latest is a higher version than current. Both use
// the MAJOR.MINOR.PATCH form, with or without a leading "v".
func Newer(latest, current string) bool {
	a, okA := parse(strings.TrimPrefix(latest, "v"))
	b, okB := parse(strings.TrimPrefix(current, "v"))
	if !okA || !okB {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

func parse(version string) ([3]int, bool) {
	var parts [3]int
	fields := strings.Split(version, ".")
	if len(fields) != 3 {
		return parts, false
	}
	for i, field := range fields {
		value, err := strconv.Atoi(field)
		if err != nil || value < 0 {
			return parts, false
		}
		parts[i] = value
	}
	return parts, true
}
