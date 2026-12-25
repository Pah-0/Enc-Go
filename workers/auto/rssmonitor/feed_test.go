package rssmonitor

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mmcdole/gofeed"
	ext "github.com/mmcdole/gofeed/extensions"

	"enc/internal/bot/types"
	"enc/internal/logger"
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "rssmonitor-test")
	if err != nil {
		panic(err)
	}
	if err := logger.Init(filepath.Join(dir, "log.txt"), false); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func item(title, link string) *gofeed.Item {
	return &gofeed.Item{Title: title, Link: link}
}

func TestItemLink(t *testing.T) {
	const (
		page     = "https://acg.rip/t/370555"
		torrent  = "https://acg.rip/t/370555.torrent"
		magnet   = "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef0123"
		directMK = "https://example.com/file.mkv"
	)
	enc := func(url, typ string) *gofeed.Enclosure { return &gofeed.Enclosure{URL: url, Type: typ} }

	tests := []struct {
		name string
		item *gofeed.Item
		want string
	}{
		{"nil item", nil, ""},
		{"empty item", &gofeed.Item{}, ""},
		{"single link", &gofeed.Item{Link: "page", Links: []string{"page"}}, "page"},
		{"second link kept when not a torrent", &gofeed.Item{Link: "page", Links: []string{"page", "second"}}, "second"},
		{"second link is a torrent url", &gofeed.Item{Link: page, Links: []string{page, torrent}}, torrent},
		{"second link is a magnet", &gofeed.Item{Link: page, Links: []string{page, magnet}}, magnet},

		// ACG.RIP style: page in <link>, torrent only in the enclosure.
		{"torrent enclosure", &gofeed.Item{
			Link: page, Links: []string{page},
			Enclosures: []*gofeed.Enclosure{enc(torrent, "application/x-bittorrent")},
		}, torrent},
		{"image enclosure skipped before torrent", &gofeed.Item{
			Link: page, Links: []string{page},
			Enclosures: []*gofeed.Enclosure{enc("https://example.com/p.jpg", "image/jpeg"), enc(torrent, "application/x-bittorrent")},
		}, torrent},
		{"torrent enclosure by type, url without suffix", &gofeed.Item{
			Link: page, Links: []string{page},
			Enclosures: []*gofeed.Enclosure{enc("https://nyaa.si/download/1752639", "application/x-bittorrent")},
		}, "https://nyaa.si/download/1752639"},
		{"torrent enclosure with query string", &gofeed.Item{
			Link: page, Links: []string{page},
			Enclosures: []*gofeed.Enclosure{enc(torrent+"?passkey=abc", "")},
		}, torrent + "?passkey=abc"},
		{"torrent enclosure uppercase suffix", &gofeed.Item{
			Link: page, Links: []string{page},
			Enclosures: []*gofeed.Enclosure{enc("https://example.com/F.TORRENT", "")},
		}, "https://example.com/F.TORRENT"},
		{"magnet enclosure", &gofeed.Item{
			Link: page, Links: []string{page},
			Enclosures: []*gofeed.Enclosure{enc(magnet, "application/x-bittorrent")},
		}, magnet},
		{"nil and empty enclosures skipped", &gofeed.Item{
			Link: page, Links: []string{page},
			Enclosures: []*gofeed.Enclosure{nil, enc("", ""), enc(torrent, "")},
		}, torrent},
		{"torrent enclosure beats a non-torrent second link", &gofeed.Item{
			Link: page, Links: []string{page, "https://acg.rip/t/370555#comments"},
			Enclosures: []*gofeed.Enclosure{enc(torrent, "application/x-bittorrent")},
		}, torrent},
		{"media:content torrent extension", &gofeed.Item{
			Link: page, Links: []string{page},
			Extensions: ext.Extensions{"media": {"content": {
				{Name: "content", Attrs: map[string]string{"url": torrent, "fileSize": "615453696"}},
			}}},
		}, torrent},

		// Feeds that work today must keep returning the same link.
		{"torrent second link beats torrent enclosure", &gofeed.Item{
			Link: page, Links: []string{page, magnet},
			Enclosures: []*gofeed.Enclosure{enc(torrent, "application/x-bittorrent")},
		}, magnet},
		{"non-torrent enclosure ignored", &gofeed.Item{
			Link: page, Links: []string{page},
			Enclosures: []*gofeed.Enclosure{enc("https://example.com/ep1.mp3", "audio/mpeg")},
		}, page},
		{"non-torrent enclosure ignored with second link", &gofeed.Item{
			Link: page, Links: []string{page, directMK},
			Enclosures: []*gofeed.Enclosure{enc("https://example.com/thumb.jpg", "image/jpeg")},
		}, directMK},
		{"media:content image ignored", &gofeed.Item{
			Link: page, Links: []string{page},
			Extensions: ext.Extensions{"media": {"content": {
				{Name: "content", Attrs: map[string]string{"url": "https://example.com/p.jpg", "type": "image/jpeg"}},
			}}},
		}, page},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ItemLink(tt.item); got != tt.want {
				t.Errorf("ItemLink() = %q, want %q", got, tt.want)
			}
		})
	}
}

// The sample ACG.RIP feed shape: <link> is the torrent page, the download
// is in <enclosure> (duplicated in <media:content>).
func TestItemLinkACGFeed(t *testing.T) {
	const sample = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:torrent="http://xmlns.com/foaf/0.1/" xmlns:media="http://search.yahoo.com/mrss/">
<channel>
<title>ACG.RIP</title>
<link>https://acg.rip/.xml?term=B-Global+Donghua</link>
<ttl>30</ttl>
<item>
<title>[x] Tales of Herding Gods - 114 (B-Global Donghua 1920x1080 HEVC AAC MKV)</title>
<description>poster</description>
<pubDate>Mon, 21 Dec 2026 19:33:41 -0800</pubDate>
<link>https://acg.rip/t/370555</link>
<guid>https://acg.rip/t/370555</guid>
<enclosure url="https://acg.rip/t/370555.torrent" type="application/x-bittorrent"/>
<torrent:contentLength>615453696</torrent:contentLength>
<media:content url="https://acg.rip/t/370555.torrent" fileSize="615453696"/>
</item>
<item>
<title>[x] A Record Of Mortal's Journey To Immortality - 205 (B-Global Donghua 1920x1080 HEVC AAC MKV)</title>
<description>poster</description>
<pubDate>Sun, 20 Dec 2026 22:19:29 -0800</pubDate>
<link>https://acg.rip/t/370500</link>
<guid>https://acg.rip/t/370500</guid>
<enclosure url="https://acg.rip/t/370500.torrent" type="application/x-bittorrent"/>
<torrent:contentLength>761934848</torrent:contentLength>
<media:content url="https://acg.rip/t/370500.torrent" fileSize="761934848"/>
</item>
</channel>
</rss>`
	feed, err := gofeed.NewParser().Parse(strings.NewReader(sample))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(feed.Items) != 2 {
		t.Fatalf("got %d items, want 2", len(feed.Items))
	}
	if feed.Items[0].Link != "https://acg.rip/t/370555" {
		t.Fatalf("sanity: item Link = %q, want the page url", feed.Items[0].Link)
	}
	want := []string{"https://acg.rip/t/370555.torrent", "https://acg.rip/t/370500.torrent"}
	for i, item := range feed.Items {
		if got := ItemLink(item); got != want[i] {
			t.Errorf("item %d: ItemLink() = %q, want %q", i, got, want[i])
		}
	}
}

func TestCollectFeedTasksUsesTorrentEnclosure(t *testing.T) {
	data := &types.FeedData{Command: "qbleech", LastFeed: "old", LastTitle: "old"}
	acg := &gofeed.Item{
		Title:      "Show 114",
		Link:       "https://acg.rip/t/370555",
		Links:      []string{"https://acg.rip/t/370555"},
		Enclosures: []*gofeed.Enclosure{{URL: "https://acg.rip/t/370555.torrent", Type: "application/x-bittorrent"}},
	}
	tasks := collectFeedTasks("test", data, []*gofeed.Item{acg})
	if len(tasks) != 1 {
		t.Fatalf("got %d tasks, want 1", len(tasks))
	}
	if want := "/qbleech https://acg.rip/t/370555.torrent"; tasks[0].msg != want {
		t.Errorf("msg = %q, want %q", tasks[0].msg, want)
	}
	if want := "https://acg.rip/t/370555.torrent"; tasks[0].url != want {
		t.Errorf("url = %q, want %q", tasks[0].url, want)
	}
}

func TestItemSeen(t *testing.T) {
	tests := []struct {
		name        string
		data        types.FeedData
		link, title string
		want        bool
	}{
		{"either: both match", types.FeedData{LastFeed: "l", LastTitle: "t"}, "l", "t", true},
		{"either: only title matches", types.FeedData{LastFeed: "l", LastTitle: "t"}, "l2", "t", true},
		{"either: only link matches", types.FeedData{LastFeed: "l", LastTitle: "t"}, "l", "t2", true},
		{"either: nothing matches", types.FeedData{LastFeed: "l", LastTitle: "t"}, "l2", "t2", false},

		{"both: both match", types.FeedData{MatchBoth: true, LastFeed: "l", LastTitle: "t"}, "l", "t", true},
		{"both: re-release with same title", types.FeedData{MatchBoth: true, LastFeed: "l", LastTitle: "t"}, "l2", "t", false},
		{"both: only link matches", types.FeedData{MatchBoth: true, LastFeed: "l", LastTitle: "t"}, "l", "t2", false},
		{"both: after rollback title decides", types.FeedData{MatchBoth: true, LastTitle: "t"}, "any", "t", true},
		{"both: after rollback other title", types.FeedData{MatchBoth: true, LastTitle: "t"}, "any", "t2", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := itemSeen(&tt.data, tt.link, tt.title); got != tt.want {
				t.Errorf("itemSeen(%+v, %q, %q) = %v, want %v", tt.data, tt.link, tt.title, got, tt.want)
			}
		})
	}
}

func taskURLs(tasks []feedTask) []string {
	urls := make([]string, len(tasks))
	for i, task := range tasks {
		urls[i] = task.url
	}
	return urls
}

func TestCollectFeedTasks(t *testing.T) {
	tests := []struct {
		name  string
		data  types.FeedData
		items []*gofeed.Item
		want  []string // task urls, newest first
	}{
		{
			name:  "stops at the last seen item",
			data:  types.FeedData{Command: "/leech", LastFeed: "l2", LastTitle: "t2"},
			items: []*gofeed.Item{item("t4", "l4"), item("t3", "l3"), item("t2", "l2"), item("t1", "l1")},
			want:  []string{"l4", "l3"},
		},
		{
			name:  "single new item in a one-item feed is sent",
			data:  types.FeedData{Command: "/leech", LastFeed: "old", LastTitle: "old"},
			items: []*gofeed.Item{item("new", "new")},
			want:  []string{"new"},
		},
		{
			name:  "all new without spam allowed is reset",
			data:  types.FeedData{Command: "/leech", LastFeed: "old", LastTitle: "old"},
			items: []*gofeed.Item{item("t2", "l2"), item("t1", "l1")},
			want:  []string{},
		},
		{
			name:  "all new with spam allowed includes the last item",
			data:  types.FeedData{Command: "/leech", LastFeed: "old", LastTitle: "old", AllowSpam: true},
			items: []*gofeed.Item{item("t2", "l2"), item("t1", "l1")},
			want:  []string{"l2", "l1"},
		},
		{
			name:  "match-both sends a re-release with the same title",
			data:  types.FeedData{Command: "/leech", MatchBoth: true, LastFeed: "l1", LastTitle: "Show 01"},
			items: []*gofeed.Item{item("Show 01", "l1-v2"), item("Show 01", "l1")},
			want:  []string{"l1-v2"},
		},
		{
			name:  "match-either skips a re-release with the same title",
			data:  types.FeedData{Command: "/leech", LastFeed: "l1", LastTitle: "Show 01"},
			items: []*gofeed.Item{item("Show 01", "l1-v2"), item("Show 01", "l1")},
			want:  []string{},
		},
		{
			name:  "rollback with match-both stops at the title",
			data:  types.FeedData{Command: "/leech", MatchBoth: true, LastTitle: "t2", AllowSpam: true},
			items: []*gofeed.Item{item("t3", "l3"), item("t2", "l2"), item("t1", "l1")},
			want:  []string{"l3"},
		},
		{
			name: "include and exclude filters apply",
			data: types.FeedData{
				Command: "/leech", LastFeed: "l0", LastTitle: "t0",
				Inf: [][]string{{"1080p"}},
				Exf: [][]string{{"hevc"}},
			},
			items: []*gofeed.Item{
				item("Show 1080p HEVC", "a"), item("Show 1080p", "b"), item("Show 720p", "c"), item("t0", "l0"),
			},
			want: []string{"b"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := taskURLs(collectFeedTasks("test", &tt.data, tt.items))
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCollectFeedTasksMessage(t *testing.T) {
	data := &types.FeedData{Command: "qbleech -s 1", LastFeed: "old", LastTitle: "old"}
	tasks := collectFeedTasks("test", data, []*gofeed.Item{item("new", "magnet:x")})
	if len(tasks) != 1 {
		t.Fatalf("got %d tasks, want 1", len(tasks))
	}
	if want := "/qbleech magnet:x -s 1"; tasks[0].msg != want {
		t.Errorf("msg = %q, want %q", tasks[0].msg, want)
	}

	data = &types.FeedData{LastFeed: "old", LastTitle: "old"}
	tasks = collectFeedTasks("test", data, []*gofeed.Item{item("new", "link")})
	if want := "Title: new\nLink: link"; len(tasks) != 1 || tasks[0].msg != want || tasks[0].url != "" {
		t.Errorf("no command: got %+v, want msg %q and no url", tasks, want)
	}
}
