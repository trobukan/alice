package content

import (
	"io/fs"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/trobukan/alice/web"
)

func TestSiteContent(t *testing.T) {
	site := SiteContent()

	if site.Meta.Title == "" {
		t.Error("Meta.Title is empty")
	}
	if !regexp.MustCompile(`^#[0-9a-fA-F]{6}$`).MatchString(site.Meta.ThemeColor) {
		t.Errorf("Meta.ThemeColor = %q, want hex color", site.Meta.ThemeColor)
	}

	if len(site.Nav) == 0 {
		t.Fatal("Nav is empty")
	}
	navKeys := make(map[string]bool, len(site.Nav))
	for i, item := range site.Nav {
		if item.Key == "" || item.Label == "" || item.Href == "" {
			t.Errorf("Nav[%d] has empty field: %+v", i, item)
		}
		if navKeys[item.Key] {
			t.Errorf("Nav[%d].Key = %q is duplicated", i, item.Key)
		}
		navKeys[item.Key] = true
		if !strings.HasPrefix(item.Href, "/") {
			t.Errorf("Nav[%d].Href = %q, want path starting with /", i, item.Href)
		}
	}

	if site.Relationship.Since.IsZero() {
		t.Error("Relationship.Since is zero")
	}
	if site.Relationship.Location == nil {
		t.Error("Relationship.Location is nil")
	}

	if site.Letter.Kicker == "" {
		t.Error("Letter.Kicker is empty")
	}
	if site.Letter.AgeLabel == "" {
		t.Error("Letter.AgeLabel is empty")
	}
	if site.Letter.AgeSub == "" {
		t.Error("Letter.AgeSub is empty")
	}
	requireStrings(t, "Letter.Epigraph", site.Letter.Epigraph)
	requireStrings(t, "Letter.Body", site.Letter.Body)

	if site.Profile.Index == "" {
		t.Error("Profile.Index is empty")
	}
	if len(site.Profile.Choices) == 0 {
		t.Fatal("Profile.Choices is empty")
	}
	for i, choice := range site.Profile.Choices {
		if choice.Name == "" {
			t.Errorf("Profile.Choices[%d].Name is empty", i)
		}
		if choice.Flag == "" {
			t.Errorf("Profile.Choices[%d].Flag is empty", i)
		}
		if choice.Avatar == "" {
			t.Errorf("Profile.Choices[%d].Avatar is empty", i)
		}
		if choice.AvatarAlt == "" {
			t.Errorf("Profile.Choices[%d].AvatarAlt is empty", i)
		}
		if len(choice.Likes) == 0 {
			t.Errorf("Profile.Choices[%d].Likes is empty", i)
		}
		for j, like := range choice.Likes {
			if like.Label == "" || like.Value == "" {
				t.Errorf("Profile.Choices[%d].Likes[%d] has empty field: %+v", i, j, like)
			}
		}
	}

	if site.DailyMessages.Kicker == "" {
		t.Error("DailyMessages.Kicker is empty")
	}
	if site.DailyMessages.Start.IsZero() {
		t.Error("DailyMessages.Start is zero")
	}
	if len(site.DailyMessages.Items) != 0 {
		t.Errorf("DailyMessages.Items = %d items, want empty (messages come from the sheet)", len(site.DailyMessages.Items))
	}

	if site.Songs.Kicker == "" {
		t.Error("Songs.Kicker is empty")
	}
	if site.Songs.Help == "" {
		t.Error("Songs.Help is empty")
	}
	if len(site.Songs.Items) == 0 {
		t.Fatal("Songs.Items is empty")
	}
	for i, song := range site.Songs.Items {
		if song.Title == "" {
			t.Errorf("Songs.Items[%d].Title is empty", i)
		}
		if song.Cover == "" {
			t.Errorf("Songs.Items[%d].Cover is empty", i)
		}
		if song.CoverAlt == "" {
			t.Errorf("Songs.Items[%d].CoverAlt is empty", i)
		}
		if song.IFrameTitle == "" {
			t.Errorf("Songs.Items[%d].IFrameTitle is empty", i)
		}

		u, err := url.Parse(song.EmbedURL)
		if err != nil {
			t.Errorf("Songs.Items[%d].EmbedURL is invalid: %v", i, err)
			continue
		}
		if u.Scheme != "https" || u.Host != "open.spotify.com" {
			t.Errorf("Songs.Items[%d].EmbedURL = %q, want https://open.spotify.com/...", i, song.EmbedURL)
		}
	}
}

func TestDailyMessagesRotation(t *testing.T) {
	start := time.Date(2026, time.December, 26, 0, 0, 0, 0, loveLocation)
	messages := DailyMessages{
		Start: start,
		Items: []string{"primero", "segundo", "tercero"},
	}

	cases := []struct {
		name string
		at   time.Time
		want int
	}{
		{"start of day", time.Date(2026, time.December, 26, 0, 0, 0, 0, loveLocation), 0},
		{"same day late", time.Date(2026, time.December, 26, 23, 59, 59, 0, loveLocation), 0},
		{"next day", time.Date(2026, time.December, 27, 0, 0, 0, 0, loveLocation), 1},
		{"third day", time.Date(2026, time.December, 28, 12, 0, 0, 0, loveLocation), 2},
		{"cycles", time.Date(2026, time.December, 29, 12, 0, 0, 0, loveLocation), 0},
		{"before start", time.Date(2026, time.December, 25, 12, 0, 0, 0, loveLocation), 2},
		{"utc midnight still same santiago day", time.Date(2026, time.December, 27, 2, 0, 0, 0, time.UTC), 0},
		{"after santiago midnight", time.Date(2026, time.December, 27, 3, 0, 0, 0, time.UTC), 1},
	}
	for _, tc := range cases {
		if got := messages.IndexAt(tc.at); got != tc.want {
			t.Errorf("%s: IndexAt(%s) = %d, want %d", tc.name, tc.at.Format(time.RFC3339), got, tc.want)
		}
	}

	if got := (DailyMessages{Start: start}).IndexAt(start); got != 0 {
		t.Errorf("empty messages: IndexAt = %d, want 0", got)
	}
}

func TestContentAssetsExist(t *testing.T) {
	site := SiteContent()
	var paths []string
	for _, choice := range site.Profile.Choices {
		paths = append(paths, choice.Flag, choice.Avatar)
	}
	for _, song := range site.Songs.Items {
		paths = append(paths, song.Cover)
	}
	for _, path := range paths {
		name, ok := strings.CutPrefix(path, "/assets/")
		if !ok {
			t.Errorf("asset path %q does not start with /assets/", path)
			continue
		}
		if _, err := fs.Stat(web.Files, "assets/"+name); err != nil {
			t.Errorf("asset %q not found in embedded files: %v", path, err)
		}
	}
}

func requireStrings(t *testing.T, name string, values []string) {
	t.Helper()
	if len(values) == 0 {
		t.Errorf("%s is empty", name)
		return
	}
	for i, v := range values {
		if strings.TrimSpace(v) == "" {
			t.Errorf("%s[%d] is empty", name, i)
		}
	}
}
