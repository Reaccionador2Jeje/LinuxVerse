package lde

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

var (
	githubRepoPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	contributionIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

// GitHubExportResult describes a review-only GitHub pull request.
type GitHubExportResult struct {
	Branch string `json:"branch"`
	Path string `json:"path"`
	PullRequestURL string `json:"pull_request_url"`
	PullRequestNumber int `json:"pull_request_number"`
}

// ExportAcceptedContribution publishes an accepted artifact as Markdown and opens a PR.
// It never applies a submitted patch, executes code, merges a PR, or deploys anything.
func ExportAcceptedContribution(ctx context.Context, token, repository, baseBranch string, item Contribution) (GitHubExportResult, error) {
	token = strings.TrimSpace(token)
	repository = strings.TrimSpace(repository)
	baseBranch = strings.TrimSpace(baseBranch)
	if token == "" { return GitHubExportResult{}, errors.New("GitHub token is required (set GITHUB_TOKEN)") }
	if !githubRepoPattern.MatchString(repository) { return GitHubExportResult{}, errors.New("repository must use owner/name format") }
	if baseBranch == "" || strings.ContainsAny(baseBranch, " \t\r\n") || strings.HasPrefix(baseBranch, "-") {
		return GitHubExportResult{}, errors.New("a valid base branch is required")
	}
	if item.Status != "accepted" { return GitHubExportResult{}, fmt.Errorf("only accepted contributions can be exported (status: %s)", item.Status) }
	if !contributionIDPattern.MatchString(item.ID) { return GitHubExportResult{}, errors.New("contribution ID contains unsupported characters") }
	if strings.TrimSpace(item.Title) == "" || strings.TrimSpace(item.Body) == "" { return GitHubExportResult{}, errors.New("contribution title and body are required") }

	branch := "lde/contribution-" + item.ID
	path := "docs/lde/exports/" + item.ID + ".md"
	body := renderContributionArtifact(item)
	client := &githubClient{token: token, http: &http.Client{Timeout: 20 * time.Second}, baseURL: "https://api.github.com"}

	var ref struct { Object struct { SHA string `json:"sha"` } `json:"object"` }
	if err := client.do(ctx, http.MethodGet, "/repos/"+repository+"/git/ref/heads/"+url.PathEscape(baseBranch), nil, &ref); err != nil {
		return GitHubExportResult{}, fmt.Errorf("read base branch: %w", err)
	}
	if ref.Object.SHA == "" { return GitHubExportResult{}, errors.New("GitHub returned an empty base commit") }

	if err := client.do(ctx, http.MethodPost, "/repos/"+repository+"/git/refs", map[string]string{
		"ref":"refs/heads/"+branch, "sha":ref.Object.SHA,
	}, nil); err != nil {
		return GitHubExportResult{}, fmt.Errorf("create review branch: %w", err)
	}

	content := base64.StdEncoding.EncodeToString([]byte(body))
	if err := client.do(ctx, http.MethodPut, "/repos/"+repository+"/contents/"+path, map[string]string{
		"message":"docs(lde): export accepted contribution "+item.ID,
		"content":content,
		"branch":branch,
	}, nil); err != nil {
		return GitHubExportResult{}, fmt.Errorf("publish contribution artifact: %w", err)
	}

	prBody := fmt.Sprintf("## LDE contribution\n\n- **Contribution:** %s\n- **Project:** %s\n- **Task:** %s\n- **Author entity:** %s\n- **Kind:** %s\n- **Reviewed by:** %s\n\nThis PR exports an accepted LDE artifact as Markdown for human review. It does not apply submitted patches, execute code, merge changes, or deploy services.\n\nArtifact: `%s`\n\nReview note: %s",
		item.ID, item.ProjectID, item.TaskID, item.Author, item.Kind, item.Reviewer, path, item.ReviewComment)
	var pr struct { Number int `json:"number"`; HTMLURL string `json:"html_url"` }
	if err := client.do(ctx, http.MethodPost, "/repos/"+repository+"/pulls", map[string]string{
		"title":"LDE: "+item.Title, "head":branch, "base":baseBranch, "body":prBody,
	}, &pr); err != nil {
		return GitHubExportResult{}, fmt.Errorf("open pull request: %w", err)
	}
	if pr.Number < 1 || pr.HTMLURL == "" { return GitHubExportResult{}, errors.New("GitHub created an incomplete pull request response") }
	return GitHubExportResult{Branch:branch, Path:path, PullRequestURL:pr.HTMLURL, PullRequestNumber:pr.Number}, nil
}

func renderContributionArtifact(item Contribution) string {
	return fmt.Sprintf("# %s\n\n- **Contribution ID:** %s\n- **Project:** %s\n- **Task:** %s\n- **Author entity:** %s\n- **Kind:** %s\n- **Status:** %s\n- **Created:** %s\n- **Reviewed by:** %s\n- **Review comment:** %s\n\n## Submitted artifact\n\n%s\n",
		item.Title, item.ID, item.ProjectID, item.TaskID, item.Author, item.Kind, item.Status,
		item.CreatedAt.UTC().Format(time.RFC3339), item.Reviewer, item.ReviewComment, item.Body)
}

type githubClient struct { token string; http *http.Client; baseURL string }

func (c *githubClient) do(ctx context.Context, method, path string, input any, output any) error {
	var payload io.Reader
	if input != nil {
		raw, err := json.Marshal(input); if err != nil { return err }
		payload = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.baseURL, "/")+path, payload)
	if err != nil { return err }
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if input != nil { req.Header.Set("Content-Type", "application/json") }
	resp, err := c.http.Do(req)
	if err != nil { return err }
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("GitHub API returned %s: %s", resp.Status, strings.TrimSpace(string(detail)))
	}
	if output == nil { _, _ = io.Copy(io.Discard, resp.Body); return nil }
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(output); err != nil { return fmt.Errorf("decode GitHub response: %w", err) }
	return nil
}

// GitHubTokenFromEnvironment reads the token without persisting it.
func GitHubTokenFromEnvironment() string { return os.Getenv("GITHUB_TOKEN") }
