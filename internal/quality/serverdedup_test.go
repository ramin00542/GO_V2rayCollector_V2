package quality

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ramin00542/GO_V2rayCollector_V2/internal/domain"
)

// Curated tiers list one server account once; working/all keeps every
// distinct link.
func TestCuratedTiersListEachServerOnce(t *testing.T) {
	const id = "b831381d-6324-4d53-ad4f-8cda48b30811"
	items := []Ranked{
		rankedFor(t, "vless://"+id+"@203.0.113.10:443?security=reality&sni=a1.example.click&pbk=K1&fp=chrome#a", "203.0.113.10"),
		rankedFor(t, "vless://"+id+"@203.0.113.10:443?security=reality&sni=b2.example.click&pbk=K2&fp=firefox#b", "203.0.113.10"),
		rankedFor(t, "trojan://secret@198.51.100.8:443?security=tls&sni=t.example.com#c", "198.51.100.8"),
	}
	for i := range items {
		items[i].Score = 0.9 - float64(i)*0.1
		items[i].Latency = 100 + i
		items[i].Country = "DE"
		items[i].Key = items[i].Value
	}
	out := t.TempDir()
	settings := domain.QualitySettings{BestSizes: []int{50}, LowPingSize: 10}.WithDefaults()
	if _, err := WriteOutputs(out, items, settings, nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	lines := func(rel string) []string {
		t.Helper()
		content, err := os.ReadFile(filepath.Join(out, rel))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Fields(string(content))
	}
	for _, rel := range []string{"best/best_50.txt", "best/low_ping.txt", "best/light.txt"} {
		got := lines(rel)
		if len(got) != 2 {
			t.Errorf("%s: %d lines, want 2 (one per server): %v", rel, len(got), got)
		}
		for _, line := range got {
			if strings.Contains(line, "b2.example.click") {
				t.Errorf("%s kept the lower-ranked repost: %s", rel, line)
			}
		}
	}
	if got := lines("working/all.txt"); len(got) != 3 {
		t.Errorf("working/all.txt: %d lines, want all 3 distinct links", len(got))
	}
}

func TestChunks(t *testing.T) {
	values := []string{"a", "b", "c", "d", "e"}
	got := Chunks(values, 2)
	if len(got) != 3 || strings.Join(got[0], ",") != "a,b" || strings.Join(got[2], ",") != "e" {
		t.Errorf("Chunks = %v", got)
	}
	if Chunks(nil, 500) != nil || Chunks(values, 0) != nil {
		t.Error("empty input or size must give no chunks")
	}
}

func TestWorkingChunksCoverAllInOrder(t *testing.T) {
	items := make([]Ranked, 0, ChunkSize+3)
	for i := 0; i < ChunkSize+3; i++ {
		item := rankedFor(t, fmt.Sprintf("trojan://p%d@10.0.%d.%d:443?security=tls&sni=x.example.com#n", i, i/250, i%250), "10.0.0.1")
		item.Score = 1 - float64(i)/10000
		item.Key = item.Value
		items = append(items, item)
	}
	out := t.TempDir()
	settings := domain.QualitySettings{BestSizes: []int{50}, LowPingSize: 10}.WithDefaults()
	stats, err := WriteOutputs(out, items, settings, nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(stats.Chunks) != 2 || stats.Chunks[1] != "output/working/chunks/sub2_base64.txt" {
		t.Fatalf("chunks = %v", stats.Chunks)
	}
	read := func(rel string) []string {
		content, err := os.ReadFile(filepath.Join(out, rel))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Fields(string(content))
	}
	first, second, all := read("working/chunks/sub1.txt"), read("working/chunks/sub2.txt"), read("working/all.txt")
	if len(first) != ChunkSize || len(second) != 3 {
		t.Fatalf("chunk sizes %d and %d", len(first), len(second))
	}
	if strings.Join(append(first, second...), "\n") != strings.Join(all, "\n") {
		t.Error("chunks are not working/all.txt split in order")
	}
	index, _ := os.ReadFile(filepath.Join(out, "index.json"))
	if !strings.Contains(string(index), `"output/working/chunks/sub1_base64.txt"`) {
		t.Errorf("index.json lacks the chunks: %s", index)
	}
}

// A clean IP whose ISP is a known VPS network is reported as hosting even
// when ip-api's hosting flag is false.
func TestCleanIPKindUsesDatacenterKeywords(t *testing.T) {
	item := rankedFor(t, "trojan://secret@198.51.100.8:443?security=tls&sni=t.example.com#c", "198.51.100.8")
	item.Clean, item.Score, item.Latency, item.Country = true, 0.9, 80, "IE"
	item.IPInfo = &IPInfo{GeoOK: true, ISP: "Datacamp Limited", Hosting: false}
	out := t.TempDir()
	settings := domain.QualitySettings{BestSizes: []int{50}, LowPingSize: 10}.WithDefaults()
	if _, err := WriteOutputs(out, []Ranked{item}, settings, nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(out, "clean_ip", "clean_ips.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "hosting/datacenter") || strings.Contains(string(content), "residential/business") {
		t.Errorf("clean_ips.txt = %q", content)
	}
}

// The clean-IP list must name the address that was judged (the exit IP),
// not the server address behind it.
func TestCleanIPListsReputationIP(t *testing.T) {
	item := rankedFor(t, "trojan://secret@198.51.100.8:443?security=tls&sni=t.example.com#c", "198.51.100.8")
	item.Clean, item.Score, item.Latency, item.Country = true, 0.9, 80, "IE"
	item.ExitIP, item.ReputationIP = "203.0.113.9", "203.0.113.9"
	item.IPInfo = &IPInfo{GeoOK: true, ISP: "Example ISP"}
	out := t.TempDir()
	settings := domain.QualitySettings{BestSizes: []int{50}, LowPingSize: 10}.WithDefaults()
	if _, err := WriteOutputs(out, []Ranked{item}, settings, nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(out, "clean_ip", "clean_ips.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(content), "203.0.113.9 | ") {
		t.Errorf("clean_ips.txt = %q, want the exit IP first", content)
	}
}
