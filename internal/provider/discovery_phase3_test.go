package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

func TestSubscriptionCandidate(t *testing.T) {
	cases := map[string]string{
		"https://github.com/user/repo/blob/main/sub/mix.txt":            "https://raw.githubusercontent.com/user/repo/main/sub/mix.txt",
		"https://github.com/user/repo/raw/main/all":                     "https://raw.githubusercontent.com/user/repo/main/all",
		"https://gist.github.com/someone/abc123":                        "https://gist.githubusercontent.com/someone/abc123/raw",
		"https://pastebin.com/AbCdEf12":                                 "https://pastebin.com/raw/AbCdEf12",
		"https://raw.githubusercontent.com/a/b/main/anything":           "https://raw.githubusercontent.com/a/b/main/anything",
		"https://cdn.jsdelivr.net/gh/a/b@main/x":                        "https://cdn.jsdelivr.net/gh/a/b@main/x",
		"https://panel.example.com:8443/sub/abcdef":                     "https://panel.example.com:8443/sub/abcdef",
		"https://worker.example.workers.dev/vless_configs":              "https://worker.example.workers.dev/vless_configs",
		"https://example.com/files/list.txt":                            "https://example.com/files/list.txt",
		"https://www.youtube.com/watch?v=x":                             "",
		"https://github.com/user/repo":                                  "",
		"https://example.com/":                                          "",
		"https://example.com/sub/logo.png":                              "",
		"https://example.com/about-us":                                  "",
		"http://insecure.example.com/sub":                               "",
		"https://instagram.com/v2ray":                                   "",
	}
	for input, want := range cases {
		got, ok := SubscriptionCandidate(input)
		if want == "" {
			if ok {
				t.Fatalf("%s must be rejected, got %s", input, got)
			}
			continue
		}
		if !ok || got != want {
			t.Fatalf("%s: got %q (%t), want %q", input, got, ok, want)
		}
	}
}

func TestDiscoverMentionsOnlyInPosts(t *testing.T) {
	page := `<style>@media (max-width: 10px){} @import url(x);</style>
<div class="tgme_widget_message_forwarded_from"><a class="tgme_widget_message_forwarded_from_name" href="https://t.me/ForwardSource/12">Src</a></div>
<div class="tgme_widget_message_text js-message_text" dir="auto">Join @Fresh_Configs and @HelperBot, mail me at me@example.com, see @abc</div>`
	mentions := DiscoverMentions(page)
	if len(mentions) != 1 || mentions[0].Value != "fresh_configs" || mentions[0].Kind != domain.DiscoveryChannel {
		t.Fatalf("unexpected mentions %+v", mentions)
	}
	links := DiscoverPublicLinks(page)
	found := false
	for _, link := range links {
		if link.Kind == domain.DiscoveryChannel && link.Value == "forwardsource" {
			found = true
		}
	}
	if !found {
		t.Fatalf("forwarded-from channel must be discovered: %+v", links)
	}
}

func TestCodeSearcher(t *testing.T) {
	var auth string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		if !strings.Contains(r.URL.RawQuery, "per_page=5") {
			t.Errorf("limit not passed: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"items":[
			{"path":"sub/all.txt","repository":{"full_name":"a/b"}},
			{"path":"sub/all.txt","repository":{"full_name":"a/b"}},
			{"path":"x.txt","repository":{"full_name":"c/d","private":true}}]}`))
	}))
	defer server.Close()
	searcher := &CodeSearcher{HTTP: server.Client(), APIBase: server.URL, Token: "T"}
	links, err := searcher.Search(context.Background(), "vless extension:txt", 5)
	if err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer T" || len(links) != 1 || links[0].Value != "https://raw.githubusercontent.com/a/b/HEAD/sub/all.txt" {
		t.Fatalf("unexpected %q %+v", auth, links)
	}
	if _, err := (&CodeSearcher{}).Search(context.Background(), "q", 5); err == nil {
		t.Fatal("search without a token must be refused")
	}
	failing := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	defer failing.Close()
	if _, err := (&CodeSearcher{HTTP: failing.Client(), APIBase: failing.URL, Token: "T"}).Search(context.Background(), "q", 5); err == nil {
		t.Fatal("HTTP 403 must be an error")
	}
}

func TestPickQueryRotates(t *testing.T) {
	queries := []string{"a", "b", "c"}
	start := time.Unix(1200*30, 0)
	if PickQuery(queries, start) != "a" || PickQuery(queries, start.Add(20*time.Minute)) != "b" || PickQuery(nil, start) != "" {
		t.Fatal("rotation broken")
	}
}
