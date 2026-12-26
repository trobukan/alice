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

func TestContentAssetsExist(t *testing.T) {
	site := SiteContent()
	paths := []string{site.Profile.Avatar}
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
