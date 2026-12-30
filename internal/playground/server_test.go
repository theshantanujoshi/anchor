package playground

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestPlaygroundBridge(t *testing.T) {
	handler, e := NewHandler()
	if e != nil {
		t.Fatal(e)
	}
	page := httptest.NewRecorder()
	handler.ServeHTTP(page, httptest.NewRequest("GET", "http://127.0.0.1/", nil))
	if page.Code != 200 || !strings.Contains(page.Body.String(), "aria-live") {
		t.Fatal(page.Code)
	}
	token := regexp.MustCompile(`name="csrf-token" content="([a-f0-9]+)"`).FindStringSubmatch(page.Body.String())
	if len(token) != 2 {
		t.Fatal("missing token")
	}
	for _, tc := range []struct {
		body string
		want string
	}{{`{"pattern":"(?<word>\\p{L}+)","input":"é界 hello","dialect":"project-v1","trace":true}`, `"backend":"nfa"`}, {`{"pattern":"a(?=b)","input":"ab","dialect":"project-v1"}`, `"error":`}, {`{"pattern":"(","input":"","dialect":"project-v1"}`, `unexpected_token`}} {
		request := httptest.NewRequest("POST", "http://127.0.0.1/api/run", strings.NewReader(tc.body))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("X-Anchor-Token", token[1])
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, request)
		if out.Code != 200 || !json.Valid(out.Body.Bytes()) || !strings.Contains(out.Body.String(), tc.want) {
			t.Fatalf("%d %s", out.Code, out.Body.String())
		}
	}
	forbidden := httptest.NewRecorder()
	handler.ServeHTTP(forbidden, httptest.NewRequest("GET", "http://evil.test/", nil))
	if forbidden.Code != http.StatusForbidden {
		t.Fatal(forbidden.Code)
	}
	request := httptest.NewRequest("POST", "http://127.0.0.1/api/run", strings.NewReader(`{}`))
	request.Header.Set("Content-Type", "application/json")
	out := httptest.NewRecorder()
	handler.ServeHTTP(out, request)
	if out.Code != 403 {
		t.Fatal(out.Code)
	}
}
