package messenger

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dooray-go/dooray-sdk/utils"
)

func TestGetChannelLogs(t *testing.T) {
	body := `{
    "header": {"resultCode": 0, "resultMessage": "", "isSuccessful": true},
    "hasMore": true,
    "result": [{
        "id": "4207000000000000002",
        "seq": 98682,
        "type": "WEBHOOK",
        "flags": "NORMAL",
        "text": "deploy done",
        "sentAt": "2026-11-28T09:27:15+09:00",
        "sender": {"type": "member", "member": {"organizationMemberId": "2138167606271073201"}},
        "customName": "CI",
        "customIconUrl": "https://example.com/ci.png",
        "attachments": [{"title": "build", "text": "passed"}],
        "reactions": [{"id": "r1", "value": ":+1:", "count": 2, "memberIds": ["m1", "m2"]}]
    }, {
        "id": "4207000000000000001",
        "seq": 98681,
        "type": "WEBHOOK",
        "flags": "NORMAL",
        "text": "deploy start",
        "sentAt": "2026-11-28T09:20:00+09:00",
        "sender": {"type": "member", "member": {"organizationMemberId": "2138167606271073201"}},
        "attachments": []
    }]
}`
	cases := []struct {
		name      string
		size      int
		wantQuery string
	}{
		{"with size", 200, "size=200"},
		{"server default", 0, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotQuery string
			mux := http.NewServeMux()
			mux.HandleFunc("GET /messenger/v1/channels/c1/logs", func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "dooray-api key" {
					t.Errorf("auth: %s", r.Header.Get("Authorization"))
				}
				gotQuery = r.URL.RawQuery
				_, _ = w.Write([]byte(body))
			})
			server := httptest.NewServer(mux)
			defer server.Close()

			resp, err := NewMessenger(server.URL).GetChannelLogs("key", "c1", tc.size)
			if err != nil {
				t.Fatal(err)
			}
			if gotQuery != tc.wantQuery {
				t.Errorf("query: %q", gotQuery)
			}
			if !resp.Header.IsSuccessful || !resp.HasMore || len(resp.Result) != 2 {
				t.Fatalf("resp: %#v", resp)
			}
			l := resp.Result[0]
			if l.ID != "4207000000000000002" || l.Seq != 98682 || l.Type != "WEBHOOK" || l.Flags != "NORMAL" || l.Text != "deploy done" || l.SentAt != "2026-11-28T09:27:15+09:00" {
				t.Errorf("log: %#v", l)
			}
			if l.Sender.Type != "member" || l.Sender.Member.OrganizationMemberID != "2138167606271073201" || l.CustomName != "CI" || l.CustomIconURL != "https://example.com/ci.png" {
				t.Errorf("sender/custom: %#v", l)
			}
			if len(l.Attachments) != 1 || l.Attachments[0].Title != "build" || l.Attachments[0].Text != "passed" {
				t.Errorf("attachments: %#v", l.Attachments)
			}
			if len(l.Reactions) != 1 || l.Reactions[0].Value != ":+1:" || l.Reactions[0].Count != 2 || len(l.Reactions[0].MemberIDs) != 2 {
				t.Errorf("reactions: %#v", l.Reactions)
			}
			if len(resp.Result[1].Reactions) != 0 || len(resp.Result[1].Attachments) != 0 {
				t.Errorf("second log: %#v", resp.Result[1])
			}
			if resp.RawJSON != body {
				t.Errorf("raw: %s", resp.RawJSON)
			}
		})
	}
}

func TestGetChannelLogs_RejectsOversize(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	defer server.Close()

	if _, err := NewMessenger(server.URL).GetChannelLogs("key", "c1", MaxChannelLogsSize+1); err == nil {
		t.Fatal("expected error")
	}
	if called {
		t.Error("request sent for oversize")
	}
}

func TestGetChannelLogs_StatusError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	_, err := NewMessenger(server.URL).GetChannelLogs("key", "c1", 10)
	var se utils.StatusCodeError
	if !errors.As(err, &se) || se.Code != http.StatusUnauthorized {
		t.Fatalf("err: %v", err)
	}
}
