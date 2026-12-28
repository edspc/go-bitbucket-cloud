package bitbucket

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Source reads are pinned before pagination, so a moving branch cannot mix file versions.
func (c *Client) ResolveRevision(ctx context.Context, repo, revision string) (string, error) {
	if hash, err := fullSHA(revision); err == nil {
		return hash, nil
	}
	var commit Commit
	if err := c.call(ctx, http.MethodGet, c.repoPath(repo, "commit", revision), nil, &commit); err != nil {
		return "", err
	}
	return fullSHA(commit.Hash)
}

type SourceEntry struct {
	Type       string   `json:"type"`
	Path       string   `json:"path"`
	Size       int64    `json:"size"`
	Attributes []string `json:"attributes,omitempty"`
}

// sourcePath keeps file path separators, while escaping every segment separately.
func (c *Client) sourcePath(repo, commit, path string) string {
	base := c.repoPath(repo, "src", commit) + "/"
	if path == "" {
		return base
	}
	parts := strings.Split(path, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return base + strings.Join(parts, "/")
}

func (c *Client) sourceMetadata(ctx context.Context, repo, commit, path string) (SourceEntry, error) {
	var entry SourceEntry
	path = c.sourcePath(repo, commit, path) + "?format=meta"
	resp, err := c.get(ctx, APIURL+path, c.basicAuth, nil)
	if err != nil {
		return entry, fmt.Errorf("reading Bitbucket source metadata: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return entry, errors.New("source requires a redirect (including Git LFS); external file downloads are not supported")
	}
	if resp.StatusCode != http.StatusOK {
		return entry, c.newAPIError(http.MethodGet, path, resp)
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, maxPageBytes)).Decode(&entry); err != nil {
		return SourceEntry{}, fmt.Errorf("reading bounded source metadata: %w", err)
	}
	return entry, nil
}

type SourceFileContent struct {
	Data []byte
	ETag string
}

// SourceFile revalidates cached bytes on the authorized raw source endpoint.
// Without a usable validator, it checks metadata and bounds the full download.
func (c *Client) SourceFile(ctx context.Context, repo, commit, path string, maxBytes int, cached SourceFileContent) (SourceFileContent, error) {
	checkMetadata := func() error {
		entry, err := c.sourceMetadata(ctx, repo, commit, path)
		if err != nil {
			return err
		}
		if entry.Type != "commit_file" {
			return errors.New("path is not a file; use list_directory for directories")
		}
		if entry.Size < 0 || entry.Size > int64(maxBytes) {
			return fmt.Errorf("file exceeds the %d byte download limit", maxBytes)
		}
		return nil
	}
	var headers http.Header
	if cached.ETag != "" {
		headers = http.Header{"If-None-Match": {cached.ETag}}
	} else if err := checkMetadata(); err != nil {
		return SourceFileContent{}, err
	}
	sourcePath := c.sourcePath(repo, commit, path)
	resp, err := c.get(ctx, APIURL+sourcePath, c.basicAuth, headers)
	if err != nil {
		return SourceFileContent{}, fmt.Errorf("reading Bitbucket file: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	etag := resp.Header.Get("ETag")
	if cached.ETag != "" && (resp.StatusCode == http.StatusNotModified && (etag == "" || etag == cached.ETag) ||
		resp.StatusCode == http.StatusOK && etag == cached.ETag) {
		return cached, nil
	}
	if resp.StatusCode == http.StatusNotModified {
		return SourceFileContent{}, errors.New("bitbucket returned an unexpected conditional file response")
	}
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return SourceFileContent{}, errors.New("file requires a redirect (including Git LFS); external file downloads are not supported")
	}
	if resp.StatusCode != http.StatusOK {
		return SourceFileContent{}, c.newAPIError(http.MethodGet, sourcePath, resp)
	}
	if cached.ETag != "" {
		if err := checkMetadata(); err != nil {
			return SourceFileContent{}, err
		}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, int64(maxBytes)+1))
	if err != nil {
		return SourceFileContent{}, fmt.Errorf("reading bounded Bitbucket file: %w", err)
	}
	if len(data) > maxBytes {
		return SourceFileContent{}, fmt.Errorf("file exceeds the %d byte download limit", maxBytes)
	}
	// Only strong validators can establish that the previously validated bytes still match.
	if len(etag) < 2 || len(etag) > 256 || etag[0] != '"' || etag[len(etag)-1] != '"' ||
		strings.ContainsFunc(etag[1:len(etag)-1], func(r rune) bool { return r <= ' ' || r == '"' || r == 0x7f }) {
		etag = ""
	}
	return SourceFileContent{Data: data, ETag: etag}, nil
}

// DirectoryPage contains one directory listing and its opaque continuation.
type DirectoryPage struct {
	Values     []SourceEntry
	Total      *int
	NextCursor string
}

// ListDirectoryPage reads one page. Start with an empty cursor and pass the
// returned NextCursor unchanged with the same repository, commit, path and limit.
func (c *Client) ListDirectoryPage(ctx context.Context, repo, commit, path, cursor string, limit int) (DirectoryPage, error) {
	return c.listDirectoryPage(ctx, repo, commit, path, cursor, limit, nil)
}

func (c *Client) listDirectoryPage(ctx context.Context, repo, commit, path, cursor string, limit int, seen map[string]bool) (DirectoryPage, error) {
	target, err := url.Parse(APIURL + c.sourcePath(repo, commit, path))
	if err != nil {
		return DirectoryPage{}, err
	}
	q := url.Values{"pagelen": {strconv.Itoa(limit)}}
	if cursor != "" {
		page, err := directoryCursorPage(cursor, target, limit)
		if err != nil {
			return DirectoryPage{}, err
		}
		q.Set("page", page)
	}
	entry, err := c.sourceMetadata(ctx, repo, commit, path)
	if err != nil {
		return DirectoryPage{}, err
	}
	if entry.Type != "commit_directory" {
		return DirectoryPage{}, errors.New("path is not a directory; use get_file for files")
	}
	p, err := readPage[SourceEntry](ctx, c, target.String()+"?"+q.Encode(), limit)
	if err != nil {
		return DirectoryPage{}, err
	}
	if p.Next != "" {
		page, err := directoryCursorPage(p.Next, target, limit)
		if err != nil {
			return DirectoryPage{}, err
		}
		if page == q.Get("page") || seen[page] {
			return DirectoryPage{}, errors.New("bitbucket repeated the directory cursor")
		}
		if seen != nil {
			seen[page] = true
		}
	}
	return DirectoryPage{Values: p.Values, Total: p.Size, NextCursor: p.Next}, nil
}

// Only the page token is copied into the request. Never follow a supplied URL.
func directoryCursorPage(cursor string, target *url.URL, limit int) (string, error) {
	if len(cursor) > maxPaginationCursorBytes {
		return "", errors.New("directory cursor exceeds 16 KiB")
	}
	next, err := url.Parse(cursor)
	if err != nil || !samePageCollection(cursor, next, target) {
		return "", errors.New("directory cursor must match the requested Bitbucket repository, commit and path")
	}
	q, err := url.ParseQuery(next.RawQuery)
	if err != nil || len(q) != 2 || len(q["page"]) != 1 || q.Get("page") == "" || len(q["pagelen"]) != 1 || q.Get("pagelen") != strconv.Itoa(limit) {
		return "", errors.New("directory cursor must contain a page token and the same limit")
	}
	return q.Get("page"), nil
}

// ListDirectory supports numbered callers by walking up to 20 pages.
// Prefer ListDirectoryPage to avoid replaying earlier pages.
func (c *Client) ListDirectory(ctx context.Context, repo, commit, path string, page, limit int) (Page[SourceEntry], error) {
	if page < 1 || page > maxCollectionPages {
		return Page[SourceEntry]{}, fmt.Errorf("directory page must be between 1 and %d; use ListDirectoryPage for cursor pagination", maxCollectionPages)
	}
	seen := make(map[string]bool)
	cursor := ""
	for i := 1; ; i++ {
		p, err := c.listDirectoryPage(ctx, repo, commit, path, cursor, limit, seen)
		if err != nil {
			return Page[SourceEntry]{}, err
		}
		if i == page {
			return Page[SourceEntry]{Values: p.Values, Total: p.Total, More: p.NextCursor != ""}, nil
		}
		if p.NextCursor == "" {
			return Page[SourceEntry]{Total: p.Total}, nil
		}
		cursor = p.NextCursor
	}
}
