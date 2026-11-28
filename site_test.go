package site_test

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func buildSite(t *testing.T, source string) string {
	t.Helper()
	output := t.TempDir()
	cmd := exec.Command("hugo", "--source", source, "--destination", output, "--cacheDir", t.TempDir(), "--minify", "--panicOnWarning", "--noBuildLock")
	if log, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("hugo build failed: %v\n%s", err, log)
	}
	return output
}

func readPage(t *testing.T, output, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(output, path))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestPublicSite(t *testing.T) {
	output := buildSite(t, ".")

	t.Run("existing post URLs", func(t *testing.T) {
		archive := readPage(t, output, "blog/index.html")
		for _, slug := range []string{
			"agent-aware-snapshots-with-daytona", "dwarkesh-blog-prize", "grpo-simple-explanation",
			"hello-world", "hidden-infrastructure-tax-in-coding-agent-rl", "japan-darius",
			"kubernetes-is-the-wrong-primitive-for-diverse-workloads", "micron", "old-ideas-new-machines",
			"ppo-explain-for-beginners", "quantum-sandbox", "rl-journey",
		} {
			t.Run(slug, func(t *testing.T) {
				path := "blog/" + slug + "/"
				readPage(t, output, path+"index.html")
				if !strings.Contains(archive, "/"+path) {
					t.Errorf("blog archive missing link to /%s", path)
				}
			})
		}
	})

	t.Run("archive date order", func(t *testing.T) {
		archive := readPage(t, output, "blog/index.html")
		dates := regexp.MustCompile(`datetime=["']?(\d{4}-\d{2}-\d{2})`).FindAllStringSubmatch(archive, -1)
		if len(dates) < 12 {
			t.Fatalf("got %d publication dates, want at least 12", len(dates))
		}
		for i := 1; i < len(dates); i++ {
			if dates[i-1][1] < dates[i][1] {
				t.Errorf("archive lists %s before newer post %s", dates[i-1][1], dates[i][1])
			}
		}
	})

	t.Run("public page surface", func(t *testing.T) {
		want := map[string]bool{"index.html": true, "404.html": true, "blog/index.html": true}
		err := filepath.WalkDir(output, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || filepath.Ext(path) != ".html" {
				return nil
			}
			rel, err := filepath.Rel(output, path)
			if err != nil {
				return err
			}
			if !want[rel] && !regexp.MustCompile(`^blog/[^/]+/index\.html$`).MatchString(rel) {
				t.Errorf("unexpected public HTML route: %s", rel)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		home := readPage(t, output, "index.html")
		for _, fragment := range []string{"Research Engineer at Daytona", "Recent posts", "/blog/index.xml"} {
			if !strings.Contains(home, fragment) {
				t.Errorf("home page missing %q", fragment)
			}
		}
	})

	t.Run("technical posts", func(t *testing.T) {
		post := readPage(t, output, "blog/ppo-explain-for-beginners/index.html")
		if !strings.Contains(post, "<math") {
			t.Error("PPO post has no native math markup")
		}
		post = readPage(t, output, "blog/grpo-simple-explanation/index.html")
		image := "/blog/grpo/group-relative-baseline.png"
		if !strings.Contains(post, image) {
			t.Errorf("GRPO post missing image %s", image)
		}
		if _, err := os.Stat(filepath.Join(output, image)); err != nil {
			t.Errorf("GRPO image unavailable: %v", err)
		}
	})

	t.Run("public feed", func(t *testing.T) {
		feed := readPage(t, output, "blog/index.xml")
		if !strings.Contains(feed, "https://graviet.io/blog/hello-world/") {
			t.Error("RSS feed missing the canonical Hello World URL")
		}
	})
}

func TestPublishingDraft(t *testing.T) {
	root := t.TempDir()
	source := root
	for _, dir := range []string{"assets", "layouts"} {
		if err := os.CopyFS(filepath.Join(source, dir), os.DirFS(dir)); err != nil {
			t.Fatal(err)
		}
	}
	config, err := os.ReadFile("hugo.toml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "hugo.toml"), config, 0600); err != nil {
		t.Fatal(err)
	}

	posts := filepath.Join(source, "content", "blog")
	if err := os.MkdirAll(posts, 0755); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"content/_index.md", "content/blog/_index.md"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(source, path), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	post := filepath.Join(posts, "from-a-phone.md")
	const title = "A Post From a Phone"
	const archivePath = "blog/index.html"
	const feedPath = "blog/index.xml"
	const postPath = "blog/from-a-phone/index.html"

	writePost := func(draft string) {
		t.Helper()
		content := "---\ntitle: " + title + "\npublishedAt: '2026-04-30'\ndraft: " + draft + "\n---\n\nA short post.\n\n![Field notes](/images/posts/field-notes.jpg)\n"
		if err := os.WriteFile(post, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}

	writePost("true")
	output := buildSite(t, source)
	if _, err := os.Stat(filepath.Join(output, postPath)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("draft page should be absent, stat error = %v", err)
	}
	for _, path := range []string{"index.html", archivePath, feedPath, "sitemap.xml"} {
		body := readPage(t, output, path)
		if strings.Contains(body, title) || strings.Contains(body, "/blog/from-a-phone/") {
			t.Errorf("draft visible in %s", path)
		}
	}

	mediaDir := filepath.Join(source, "static", "images", "posts")
	if err := os.MkdirAll(mediaDir, 0755); err != nil {
		t.Fatal(err)
	}
	image, err := os.ReadFile("static/images/boat.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mediaDir, "field-notes.jpg"), image, 0600); err != nil {
		t.Fatal(err)
	}

	writePost("false")
	output = buildSite(t, source)
	for _, path := range []string{"index.html", archivePath, feedPath, postPath} {
		if !strings.Contains(readPage(t, output, path), title) {
			t.Errorf("published title missing from %s", path)
		}
	}
	const mediaPath = "images/posts/field-notes.jpg"
	if !strings.Contains(readPage(t, output, postPath), "/"+mediaPath) {
		t.Errorf("published post missing image link /%s", mediaPath)
	}
	if _, err := os.Stat(filepath.Join(output, mediaPath)); err != nil {
		t.Errorf("uploaded image unavailable: %v", err)
	}
}
