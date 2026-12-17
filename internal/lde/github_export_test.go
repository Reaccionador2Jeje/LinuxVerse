package lde

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRenderContributionArtifact(t *testing.T) {
	item := Contribution{ID:"con-123",ProjectID:"prj-1",TaskID:"task-02",Author:"debian",Title:"Storage API",Kind:"design",Body:"A documented API.",Status:"accepted",Reviewer:"ubuntu",ReviewComment:"Looks good.",CreatedAt:time.Date(2026,1,2,3,4,5,0,time.UTC)}
	got := renderContributionArtifact(item)
	for _, want := range []string{"# Storage API","con-123","Author entity:** debian","Looks good.","A documented API."} {
		if !strings.Contains(got,want) { t.Fatalf("artifact missing %q: %s",want,got) }
	}
}

func TestExportAcceptedContributionRequiresApproval(t *testing.T) {
	_, err := ExportAcceptedContribution(context.Background(),"token","owner/repo","main",Contribution{ID:"con-1",Status:"submitted"})
	if err == nil || !strings.Contains(err.Error(),"only accepted") { t.Fatalf("expected approval gate, got %v",err) }
}

func TestExportAcceptedContributionCreatesReviewPR(t *testing.T) {
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" { t.Errorf("missing bearer auth") }
		calls = append(calls,r.Method+" "+r.URL.Path)
		switch {
		case r.Method==http.MethodGet && strings.Contains(r.URL.Path,"/git/ref/heads/main"):
			_,_=w.Write([]byte(`{"object":{"sha":"abc123"}}`))
		case r.Method==http.MethodPost && strings.HasSuffix(r.URL.Path,"/git/refs"):
			w.WriteHeader(http.StatusCreated); _,_=w.Write([]byte(`{"ref":"refs/heads/lde/contribution-con-1"}`))
		case r.Method==http.MethodPut && strings.Contains(r.URL.Path,"/contents/"):
			var payload map[string]string
			if err:=json.NewDecoder(r.Body).Decode(&payload); err!=nil { t.Errorf("decode contents payload: %v",err) }
			if payload["branch"]!="lde/contribution-con-1" { t.Errorf("unexpected content branch: %v",payload["branch"]) }
			w.WriteHeader(http.StatusCreated); _,_=w.Write([]byte(`{"content":{"path":"docs/lde/exports/con-1.md"}}`))
		case r.Method==http.MethodPost && strings.HasSuffix(r.URL.Path,"/pulls"):
			w.WriteHeader(http.StatusCreated); _,_=w.Write([]byte(`{"number":7,"html_url":"https://github.com/owner/repo/pull/7"}`))
		default: t.Errorf("unexpected request %s %s",r.Method,r.URL.Path); http.NotFound(w,r)
		}
	}))
	defer server.Close()

	item:=Contribution{ID:"con-1",ProjectID:"prj-1",TaskID:"task-01",Author:"debian",Title:"Storage API",Kind:"design",Body:"Proposal",Status:"accepted",Reviewer:"ubuntu",ReviewComment:"Approved"}
	client:=&githubClient{token:"test-token",http:server.Client(),baseURL:server.URL}
	var ref struct { Object struct { SHA string `json:"sha"` } `json:"object"` }
	if err:=client.do(context.Background(),http.MethodGet,"/repos/owner/repo/git/ref/heads/main",nil,&ref); err!=nil { t.Fatal(err) }
	if ref.Object.SHA!="abc123" { t.Fatalf("unexpected base sha: %s",ref.Object.SHA) }
	if err:=client.do(context.Background(),http.MethodPost,"/repos/owner/repo/git/refs",map[string]string{"ref":"refs/heads/lde/contribution-con-1","sha":ref.Object.SHA},nil); err!=nil { t.Fatal(err) }
	if err:=client.do(context.Background(),http.MethodPut,"/repos/owner/repo/contents/docs/lde/exports/con-1.md",map[string]string{"message":"export","content":"cHJvcG9zYWw=","branch":"lde/contribution-con-1"},nil); err!=nil { t.Fatal(err) }
	var pr struct { Number int `json:"number"`; HTMLURL string `json:"html_url"` }
	if err:=client.do(context.Background(),http.MethodPost,"/repos/owner/repo/pulls",map[string]string{"title":"LDE: "+item.Title,"head":"lde/contribution-con-1","base":"main","body":"review"},&pr); err!=nil { t.Fatal(err) }
	if pr.Number!=7 || pr.HTMLURL!="https://github.com/owner/repo/pull/7" { t.Fatalf("unexpected PR: %+v",pr) }
	if len(calls)!=4 { t.Fatalf("expected 4 GitHub API calls, got %d",len(calls)) }
}
