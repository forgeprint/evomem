package connect

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/forgeprint/evomem/shared/database"
	"github.com/forgeprint/evomem/shared/models"
)

// What GitHub documents, read 2026-12-12 (ADR-0047):
//
//   - GET /repos/{owner}/{repo}/issues takes state (open, closed, all),
//     sort (created, updated, comments), direction (asc, desc), since
//     ("Only show results that were last updated after the given time",
//     YYYY-MM-DDTHH:MM:SSZ) and per_page (max 100). It returns pull
//     requests too, told apart by the pull_request key; body may be null.
//     https://docs.github.com/en/rest/issues/issues#list-repository-issues
//   - Pages are linked from the `link` header; follow rel="next" until it
//     is absent.
//     https://docs.github.com/en/rest/using-the-rest-api/using-pagination-in-the-rest-api
//   - Accept: application/vnd.github+json; Authorization: Bearer.
//     https://docs.github.com/en/rest/authentication/authenticating-to-the-rest-api
//   - X-GitHub-Api-Version 2026-03-10 is supported, with no end scheduled.
//     https://docs.github.com/en/rest/about-the-rest-api/api-versions
//   - An exhausted limit is a 403 or 429 with x-ratelimit-remaining 0;
//     x-ratelimit-reset is in UTC epoch seconds.
//     https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api
//
// Whether since is inclusive is not documented, so the item at the cursor
// may arrive twice; storePulled makes that harmless.
const (
	githubAPIVersion  = "2026-03-10"
	githubPageSize    = 100
	githubMaxPages    = 20
	githubTimeout     = 30 * time.Second
	githubMaxBodySize = 16 << 20
)

// GitHubDefaultURL is GitHub's own API, for a connection that names no
// Enterprise host.
const GitHubDefaultURL = "https://api.github.com"

// SourceGitHub is what a pulled GitHub issue or pull request is filed as.
const SourceGitHub = string(models.SourceGitHub)

// githubRepo is owner/repo: GitHub's own name rules are narrower, and this
// only has to keep a query from becoming some other path.
var githubRepo = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

// GitHubPuller reads the issues and pull requests of one repository.
type GitHubPuller struct {
	client *http.Client
}

// NewGitHubPuller prepares a puller.
func NewGitHubPuller() *GitHubPuller {
	return &GitHubPuller{client: &http.Client{Timeout: githubTimeout}}
}

// githubItem is the part of an issue this reads.
type githubItem struct {
	Number    int     `json:"number"`
	Title     string  `json:"title"`
	Body      *string `json:"body"`
	HTMLURL   string  `json:"html_url"`
	State     string  `json:"state"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
	User      *struct {
		Login string `json:"login"`
	} `json:"user"`
	Labels      []json.RawMessage `json:"labels"`
	PullRequest json.RawMessage   `json:"pull_request"`
}

// Pull reads every issue and pull request updated since the cursor.
func (p *GitHubPuller) Pull(
	ctx context.Context,
	conn *database.Connection,
	secret string,
) ([]*models.Note, string, error) {
	repo := strings.TrimSpace(conn.Query)
	if !githubRepo.MatchString(repo) {
		return nil, conn.Cursor, fmt.Errorf("github: the query has to be owner/repo, not %q", conn.Query)
	}
	base := strings.TrimRight(conn.BaseURL, "/")
	if base == "" {
		base = GitHubDefaultURL
	}
	baseURL, err := url.Parse(base)
	if err != nil {
		return nil, conn.Cursor, fmt.Errorf("github: the base address: %w", err)
	}

	params := url.Values{}
	params.Set("state", "all")
	params.Set("sort", "updated")
	params.Set("direction", "asc")
	params.Set("per_page", strconv.Itoa(githubPageSize))
	if conn.Cursor != "" {
		params.Set("since", conn.Cursor)
	}
	next := base + "/repos/" + repo + "/issues?" + params.Encode()

	var notes []*models.Note
	cursor := conn.Cursor
	for page := 0; page < githubMaxPages && next != ""; page++ {
		items, link, err := p.fetch(ctx, baseURL, next, secret)
		if err != nil {
			return nil, conn.Cursor, err
		}
		for _, item := range items {
			notes = append(notes, noteFromGitHub(repo, item))
			// RFC 3339 in UTC compares as text, and the page is in
			// update order anyway.
			if item.UpdatedAt > cursor {
				cursor = item.UpdatedAt
			}
		}
		next = link
	}
	return notes, cursor, nil
}

// fetch reads one page and the address of the next, if there is one.
func (p *GitHubPuller) fetch(ctx context.Context, base *url.URL, address, secret string) ([]githubItem, string, error) {
	target, err := url.Parse(address)
	if err != nil {
		return nil, "", fmt.Errorf("github: the page address: %w", err)
	}
	// The token goes only where it was given for, whatever a link says.
	if target.Scheme != base.Scheme || target.Host != base.Host {
		return nil, "", fmt.Errorf("github: refusing to send the token to %s, which is not %s", target.Host, base.Host)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, "", fmt.Errorf("github: building the request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", githubAPIVersion)
	req.Header.Set("Authorization", "Bearer "+secret)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("github: calling %s: %w", base.Host, redactSecret(err, secret))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, githubMaxBodySize))
	if err != nil {
		return nil, "", fmt.Errorf("github: reading the answer: %w", err)
	}
	if (resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests) &&
		resp.Header.Get("X-Ratelimit-Remaining") == "0" {
		reset := resp.Header.Get("X-Ratelimit-Reset")
		if secs, err := strconv.ParseInt(reset, 10, 64); err == nil {
			reset = time.Unix(secs, 0).UTC().Format(time.RFC3339)
		}
		return nil, "", fmt.Errorf("github: rate limit reached; it resets at %s", reset)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("github: answered %s: %s", resp.Status, firstLine(body))
	}

	var items []githubItem
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, "", fmt.Errorf("github: the answer was not the expected JSON: %w", err)
	}
	return items, nextLink(resp.Header.Get("Link")), nil
}

// nextLink finds rel="next" in a link header, or "".
func nextLink(header string) string {
	for _, part := range strings.Split(header, ",") {
		fields := strings.Split(part, ";")
		if len(fields) < 2 {
			continue
		}
		target := strings.TrimSpace(fields[0])
		if !strings.HasPrefix(target, "<") || !strings.HasSuffix(target, ">") {
			continue
		}
		for _, param := range fields[1:] {
			if strings.TrimSpace(param) == `rel="next"` {
				return target[1 : len(target)-1]
			}
		}
	}
	return ""
}

// noteFromGitHub turns an item into a note. The title is the content, as
// Jira's summary is; the body and the rest go in the metadata.
func noteFromGitHub(repo string, item githubItem) *models.Note {
	kind := "issue"
	if len(item.PullRequest) > 0 && string(item.PullRequest) != "null" {
		kind = "pull_request"
	}
	metadata := map[string]any{
		database.MetaSourceRef: item.HTMLURL,
		"github_repo":          repo,
		"github_number":        item.Number,
		"github_kind":          kind,
		"github_state":         item.State,
	}
	if item.User != nil && item.User.Login != "" {
		metadata["github_author"] = item.User.Login
	}
	if item.Body != nil && strings.TrimSpace(*item.Body) != "" {
		metadata["github_body"] = strings.TrimSpace(*item.Body)
	}
	if labels := labelNames(item.Labels); labels != "" {
		metadata["github_labels"] = labels
	}

	content := fmt.Sprintf("#%d", item.Number)
	if title := strings.TrimSpace(item.Title); title != "" {
		content += ": " + title
	}
	created, _ := time.Parse(time.RFC3339, item.CreatedAt)
	return NoteFrom(SourceGitHub, content, metadata, created.UTC())
}

// labelNames reads labels, which the schema allows as strings or objects.
func labelNames(raw []json.RawMessage) string {
	var names []string
	for _, r := range raw {
		var name string
		if json.Unmarshal(r, &name) == nil && name != "" {
			names = append(names, name)
			continue
		}
		var object struct {
			Name string `json:"name"`
		}
		if json.Unmarshal(r, &object) == nil && object.Name != "" {
			names = append(names, object.Name)
		}
	}
	return strings.Join(names, ", ")
}
