package farazsms

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDefaultBaseURLUnchanged(t *testing.T) {
	if DefaultBaseURL != "https://api.iranpayamak.com" {
		t.Fatalf("DefaultBaseURL = %q", DefaultBaseURL)
	}
	c := New("test-key")
	if c.BaseURL != DefaultBaseURL {
		t.Fatalf("client BaseURL = %q", c.BaseURL)
	}
	if c.Key != "test-key" {
		t.Fatalf("client Key = %q", c.Key)
	}
}

func TestRequestSendsApiKeyAndDecodesEnvelope(t *testing.T) {
	var gotMethod, gotPath, gotKey, gotAccept, gotType string
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotKey = r.Header.Get("Api-Key")
		gotAccept = r.Header.Get("Accept")
		gotType = r.Header.Get("Content-Type")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":{"ok":true},"message":""}`))
	}))
	defer srv.Close()

	c := New("secret-key")
	c.BaseURL = srv.URL
	c.HTTP = srv.Client()

	env, err := c.Request(http.MethodPost, "/ws/v1/sms/simple", map[string]any{"text": "hello"})
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost || gotPath != "/ws/v1/sms/simple" {
		t.Fatalf("request = %s %s", gotMethod, gotPath)
	}
	if gotKey != "secret-key" || gotAccept != "application/json" || gotType != "application/json" {
		t.Fatalf("headers key=%q accept=%q type=%q", gotKey, gotAccept, gotType)
	}
	if gotBody["text"] != "hello" {
		t.Fatalf("body = %#v", gotBody)
	}
	if env["status"] != "success" {
		t.Fatalf("envelope = %#v", env)
	}
}

func TestRequestReturnsAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"status":"error","message":"Api-Key not valid","data":null}`))
	}))
	defer srv.Close()

	c := New("bad-key")
	c.BaseURL = srv.URL
	c.HTTP = srv.Client()

	env, err := c.Balance()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "Api-Key not valid") {
		t.Fatalf("error = %v", err)
	}
	if env["status"] != "error" {
		t.Fatalf("envelope = %#v", env)
	}
}

func TestSendHelpersUseDefaultLine(t *testing.T) {
	var bodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		bodies = append(bodies, body)
		_, _ = w.Write([]byte(`{"status":"success","data":{},"message":""}`))
	}))
	defer srv.Close()

	c := New("secret-key")
	c.BaseURL = srv.URL
	c.HTTP = srv.Client()

	if _, err := c.SendPattern("pattern-code", "09120000000", map[string]string{"code": "12345"}, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SendSimple("hello", []string{"09120000000"}, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SendVariable("hello {name}", []map[string]string{{"recipient": "09120000000", "name": "Ali"}}, ""); err != nil {
		t.Fatal(err)
	}

	if len(bodies) != 3 {
		t.Fatalf("got %d bodies", len(bodies))
	}
	for i, body := range bodies {
		if body["line_number"] != DefaultLine {
			t.Fatalf("body %d line_number = %#v", i, body["line_number"])
		}
		if body["number_format"] != "english" {
			t.Fatalf("body %d number_format = %#v", i, body["number_format"])
		}
	}
}

func TestSendOtpGeneratesToken(t *testing.T) {
	var gotAttr string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		attrs, _ := body["attributes"].(map[string]any)
		gotAttr, _ = attrs["code"].(string)
		_, _ = w.Write([]byte(`{"status":"success","data":{},"message":""}`))
	}))
	defer srv.Close()

	c := New("secret-key")
	c.BaseURL = srv.URL
	c.HTTP = srv.Client()

	token, err := c.SendOtp("09120000000", "pattern-code", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(token) != 5 {
		t.Fatalf("token = %q", token)
	}
	if gotAttr != token {
		t.Fatalf("attribute %q != token %q", gotAttr, token)
	}
}

func TestReadHelpersHitExpectedPaths(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.RequestURI())
		_, _ = w.Write([]byte(`{"status":"success","data":[],"message":""}`))
	}))
	defer srv.Close()

	c := New("secret-key")
	c.BaseURL = srv.URL
	c.HTTP = srv.Client()

	calls := []func() (map[string]any, error){
		c.Balance,
		c.Profile,
		c.Lines,
		c.Patterns,
		func() (map[string]any, error) { return c.Inbox(2, 10) },
		c.SendRequests,
		c.Phonebooks,
		c.Provinces,
		c.NumberBanks,
	}
	for _, call := range calls {
		if _, err := call(); err != nil {
			t.Fatal(err)
		}
	}

	want := []string{
		"/ws/v1/account/balance",
		"/ws/v1/account/profile",
		"/ws/v1/lines/accessible",
		"/ws/v1/patterns",
		"/ws/v1/inbox?page=2&limit=10",
		"/ws/v1/send_request",
		"/ws/v1/phone_book",
		"/provinces",
		"/ws/v1/number_bank",
	}
	if len(paths) != len(want) {
		t.Fatalf("paths = %#v", paths)
	}
	for i := range want {
		if paths[i] != want[i] {
			t.Fatalf("path %d = %q, want %q", i, paths[i], want[i])
		}
	}
}
