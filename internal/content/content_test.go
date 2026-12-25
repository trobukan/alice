package content

import (
	"io/fs"
	"net/url"
	"regexp"
	"strings"
	"testing"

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
	if site.Profile.Name == "" {
		t.Error("Profile.Name is empty")
	}
	if site.Profile.Avatar == "" {
		t.Error("Profile.Avatar is empty")
	}
	if site.Profile.AvatarAlt == "" {
		t.Error("Profile.AvatarAlt is empty")
	}
	if len(site.Profile.Likes) == 0 {
		t.Error("Profile.Likes is empty")
	}
	for i, like := range site.Profile.Likes {
		if like.Label == "" || like.Value == "" {
			t.Errorf("Profile.Likes[%d] has empty field: %+v", i, like)
		}
	}

	if site.Song.Kicker == "" {
		t.Error("Song.Kicker is empty")
	}
	if site.Song.Title == "" {
		t.Error("Song.Title is empty")
	}
	if site.Song.Help == "" {
		t.Error("Song.Help is empty")
	}
	if site.Song.Cover == "" {
		t.Error("Song.Cover is empty")
	}
	if site.Song.CoverAlt == "" {
		t.Error("Song.CoverAlt is empty")
	}
	if site.Song.IFrameTitle == "" {
		t.Error("Song.IFrameTitle is empty")
	}

	u, err := url.Parse(site.Song.EmbedURL)
	if err != nil {
		t.Errorf("Song.EmbedURL is invalid: %v", err)
	}
	if u.Scheme != "https" || u.Host != "open.spotify.com" {
		t.Errorf("Song.EmbedURL = %q, want https://open.spotify.com/...", site.Song.EmbedURL)
	}
}

func TestContentAssetsExist(t *testing.T) {
	site := SiteContent()
	for _, path := range []string{site.Profile.Avatar, site.Song.Cover} {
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
