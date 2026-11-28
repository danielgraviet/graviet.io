# graviet.io

A Hugo site with an intro, a chronological blog, and RSS. Posts live in `content/blog`.

## Publish from a browser

Open [Blog posts in Pages CMS](https://app.pagescms.org/danielgraviet/graviet.io/main) and sign in with GitHub. New posts default to today's date. **Save** commits your post to GitHub and triggers a Vercel deployment. The post appears on the blog once the build completes. Enable **Draft** to keep a post off the public site.

## Preview and test

Use Hugo 0.154.5. The tests also require Go 1.25 or later.

```sh
hugo server --port 8080
go test -count=1 ./...
```

Add `--buildDrafts` to preview drafts locally. GitHub Actions runs the Go tests, and Vercel uses `build.sh` to build the production site.
