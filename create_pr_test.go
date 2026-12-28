package bitbucket

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestCreatePullRequestDefaults(t *testing.T) {
	c := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = fmt.Fprintf(w, `{"slug":"repo-a","uuid":%q}`, testRepoUUID)
			return
		}
		if r.Method != http.MethodPost || r.URL.Path != "/2.0/repositories/ws/"+testRepoUUID+"/pullrequests" {
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
		if user, token, ok := r.BasicAuth(); !ok || user != testEmail || token != testToken {
			t.Error("missing shared auth")
		}
		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body) != 5 || string(body["destination"]) != `{"branch":{"name":"main"}}` || string(body["title"]) != `"Test"` || string(body["source"]) != `{"branch":{"name":"feature"}}` || string(body["draft"]) != "false" || string(body["close_source_branch"]) != "false" {
			t.Errorf("unexpected body %s, %v", body, err)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = fmt.Fprint(w, `{"id":42}`)
	})
	body := PullRequestCreate{Title: "Test"}
	body.Source.Branch.Name = "feature"
	body.Destination.Branch.Name = "main"
	id, err := c.CreatePullRequest(t.Context(), "repo-a", Repository{UUID: testRepoUUID}, body)
	if err != nil || id != 42 {
		t.Fatalf("id=%d err=%v", id, err)
	}
}

func TestUpdatePullRequest(t *testing.T) {
	for _, tc := range []struct {
		name string
		body PullRequestUpdate
		want string
	}{
		{"title", PullRequestUpdate{Title: new("Renamed")}, `{"title":"Renamed"}`},
		{"clear", PullRequestUpdate{Description: new(""), Reviewers: []PullRequestReviewer{}, Draft: new(false), CloseSourceBranch: new(false)}, `{"description":"","reviewers":[],"draft":false,"close_source_branch":false}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writes := 0
			c := newTestClient(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet {
					_, _ = fmt.Fprintf(w, `{"slug":"repo-a","uuid":%q}`, testRepoUUID)
					return
				}
				writes++
				if r.Method != http.MethodPut || r.URL.Path != "/2.0/repositories/ws/"+testRepoUUID+"/pullrequests/7" {
					t.Errorf("unexpected %s %s", r.Method, r.URL)
				}
				if _, token, ok := r.BasicAuth(); !ok || token != testToken {
					t.Error("missing auth")
				}
				var body json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || string(body) != tc.want {
					t.Errorf("body=%s err=%v", body, err)
				}
				_, _ = fmt.Fprint(w, `{"id":7}`)
			})
			id, err := c.UpdatePullRequest(t.Context(), "repo-a", Repository{UUID: testRepoUUID}, 7, tc.body)
			if err != nil || id != 7 || writes != 1 {
				t.Fatalf("id=%d writes=%d err=%v", id, writes, err)
			}
		})
	}
}

func TestUpdatePullRequestGuards(t *testing.T) {
	var requests, writes int
	c := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method == http.MethodGet {
			_, _ = fmt.Fprintf(w, `{"slug":"repo-a","uuid":%q}`, testRepoUUID)
			return
		}
		writes++
		_, _ = fmt.Fprint(w, `{"id":8}`)
	})
	before := Repository{UUID: testRepoUUID}
	body := PullRequestUpdate{Draft: new(true)}
	if _, err := c.UpdatePullRequest(t.Context(), "repo-a", before, 0, body); err == nil {
		t.Fatal("accepted zero ID")
	}
	if _, err := c.UpdatePullRequest(t.Context(), "repo-a", before, 7, PullRequestUpdate{}); err == nil || requests != 0 {
		t.Fatal("invalid update sent a request")
	}
	if _, err := c.UpdatePullRequest(t.Context(), "repo-a", Repository{UUID: "{changed}"}, 7, body); err == nil || writes != 0 {
		t.Fatal("repository change was ignored")
	}
	if _, err := c.UpdatePullRequest(t.Context(), "repo-a", before, 7, body); err == nil || writes != 1 {
		t.Fatal("wrong response ID was accepted or retried")
	}
}
