package iplist

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestParseListRegex(t *testing.T) {
	content := `<span>5.45.192.0/18</span><span>2a02:6b8::/29</span><span>not-an-ip</span>`
	path := createTempFile(t, content)
	defer os.Remove(path)

	regexStr := `[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}/[0-9]{1,2}|[0-9a-fA-F:]+:[0-9a-fA-F:]+/[0-9]{1,3}`
	got, err := parseListRegex(path, regexStr)
	if err != nil {
		t.Fatalf("parseListRegex: %v", err)
	}
	want := []string{"5.45.192.0/18", "2a02:6b8::/29"}
	if len(got) != len(want) {
		t.Fatalf("parseListRegex got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("parseListRegex got[%d]=%q, want %q", i, got[i], want[i])
		}
	}
}

func TestParseListRegexUrlJson(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/page" {
			fmt.Fprintln(w, `<a href="/data.json">download</a>`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"prefixes":[{"ipv4Prefix":"1.2.3.0/24"},{"ipv6Prefix":"2001:db8::/32"}]}`)
	}))
	defer server.Close()

	page := fmt.Sprintf(`<a href="%s/data.json">download</a>`, server.URL)
	path := createTempFile(t, page)
	defer os.Remove(path)

	regexStr := `https?://[^"]+\.json`
	got, err := parseListRegexUrlJson(path, regexStr, `$.prefixes.*['ipv4Prefix','ipv6Prefix']`)
	if err != nil {
		t.Fatalf("parseListRegexUrlJson: %v", err)
	}
	want := []string{"1.2.3.0/24", "2001:db8::/32"}
	for _, w := range want {
		found := false
		for _, g := range got {
			if g == w {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("parseListRegexUrlJson missing %q in %v", w, got)
		}
	}
}
