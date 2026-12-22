package site_test

import (
	"encoding/json"
	"errors"
	"html"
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

	t.Run("social link sharing", func(t *testing.T) {
		metaVal := func(page, attr, key string) string {
			tagRe := regexp.MustCompile(`<meta\s[^>]*` + attr + `=(?:"` + regexp.QuoteMeta(key) + `"|'` + regexp.QuoteMeta(key) + `'|` + regexp.QuoteMeta(key) + `(?:\s|>))[^>]*>`)
			tag := tagRe.FindString(page)
			if tag == "" {
				return ""
			}
			for _, re := range []*regexp.Regexp{
				regexp.MustCompile(`content="([^"]*)"`),
				regexp.MustCompile(`content='([^']*)'`),
				regexp.MustCompile(`content=([^\s>]+)`),
			} {
				if m := re.FindStringSubmatch(tag); len(m) == 2 {
					return html.UnescapeString(m[1])
				}
			}
			return ""
		}
		checkImageExists := func(t *testing.T, imgURL string) {
			t.Helper()
			if !strings.HasPrefix(imgURL, "https://graviet.io/") {
				t.Errorf("share image URL %q should be absolute on https://graviet.io/", imgURL)
				return
			}
			rel := strings.TrimPrefix(imgURL, "https://graviet.io/")
			if _, err := os.Stat(filepath.Join(output, rel)); err != nil {
				t.Errorf("share image %s missing from output: %v", rel, err)
			}
			ext := strings.ToLower(filepath.Ext(rel))
			if ext == ".avif" || ext == ".svg" {
				t.Errorf("share image %s uses unsupported social card format %s", rel, ext)
			}
		}
		ldRe := regexp.MustCompile(`<script[^>]+type=["']?application/ld\+json["']?[^>]*>([^<]+)</script>`)
		checkJSONLD := func(t *testing.T, page, wantType string) {
			t.Helper()
			m := ldRe.FindStringSubmatch(page)
			if len(m) < 2 {
				t.Errorf("missing JSON-LD script block")
				return
			}
			var doc map[string]any
			if err := json.Unmarshal([]byte(m[1]), &doc); err != nil {
				t.Errorf("invalid JSON-LD: %v\n%s", err, m[1])
				return
			}
			if got, _ := doc["@type"].(string); got != wantType {
				t.Errorf("JSON-LD @type = %q, want %q", got, wantType)
			}
		}

		// Home page
		home := readPage(t, output, "index.html")
		if got := metaVal(home, "name", "twitter:card"); got != "summary_large_image" {
			t.Errorf("home twitter:card = %q, want summary_large_image", got)
		}
		if got := metaVal(home, "property", "og:type"); got != "website" {
			t.Errorf("home og:type = %q, want website", got)
		}
		checkImageExists(t, metaVal(home, "property", "og:image"))
		checkImageExists(t, metaVal(home, "name", "twitter:image"))
		checkJSONLD(t, home, "WebSite")

		// Blog index
		blog := readPage(t, output, "blog/index.html")
		if got := metaVal(blog, "name", "twitter:card"); got != "summary_large_image" {
			t.Errorf("blog twitter:card = %q, want summary_large_image", got)
		}
		checkImageExists(t, metaVal(blog, "property", "og:image"))

		// Every published blog post must have a valid, non-AVIF/SVG share image and article tags
		entries, err := os.ReadDir(filepath.Join(output, "blog"))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			slug := entry.Name()
			if _, err := os.Stat(filepath.Join(output, "blog", slug, "index.html")); errors.Is(err, fs.ErrNotExist) {
				// Skip static media subdirectories such as /blog/grpo/
				continue
			}
			t.Run(slug, func(t *testing.T) {
				page := readPage(t, output, "blog/"+slug+"/index.html")
				if got := metaVal(page, "property", "og:type"); got != "article" {
					t.Errorf("og:type = %q, want article", got)
				}
				if got := metaVal(page, "name", "twitter:card"); got != "summary_large_image" {
					t.Errorf("twitter:card = %q, want summary_large_image", got)
				}
				if metaVal(page, "property", "og:title") == "" {
					t.Error("missing og:title")
				}
				if metaVal(page, "property", "og:description") == "" {
					t.Error("missing og:description")
				}
				if metaVal(page, "property", "article:published_time") == "" {
					t.Error("missing article:published_time")
				}
				ogImg := metaVal(page, "property", "og:image")
				twImg := metaVal(page, "name", "twitter:image")
				checkImageExists(t, ogImg)
				if ogImg != twImg {
					t.Errorf("og:image (%q) != twitter:image (%q)", ogImg, twImg)
				}
				checkJSONLD(t, page, "BlogPosting")
			})
		}

		// Posts whose first markdown image is SVG should skip it for a raster image
		rlPage := readPage(t, output, "blog/rl-journey/index.html")
		if got := metaVal(rlPage, "property", "og:image"); !strings.Contains(got, "/blog/rl-journey/reward-loop.png") {
			t.Errorf("rl-journey og:image = %q, expected reward-loop.png", got)
		}

		// Icons exist
		for _, icon := range []string{"favicon.ico", "favicon-16x16.png", "favicon-32x32.png", "favicon-192x192.png", "apple-touch-icon.png"} {
			if _, err := os.Stat(filepath.Join(output, icon)); err != nil {
				t.Errorf("missing icon %s: %v", icon, err)
			}
		}

		// 404 is marked noindex
		notFound := readPage(t, output, "404.html")
		if got := metaVal(notFound, "name", "robots"); got != "noindex" {
			t.Errorf("404 robots = %q, want noindex", got)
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
	published := readPage(t, output, postPath)
	if !strings.Contains(published, "https://graviet.io/"+mediaPath) {
		t.Errorf("published post missing absolute share image URL for /%s", mediaPath)
	}
	if !strings.Contains(published, "summary_large_image") {
		t.Error("published post missing twitter:card summary_large_image")
	}
}
