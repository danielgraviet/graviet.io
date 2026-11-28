# graviet.io Hugo preview

This builds the intro, a chronological blog, article pages, and RSS. It uses the existing `content/posts` and `public/blog` as sources. Run Hugo from the checkout so those mounts are available. The existing deployment still uses the Next.js site.

## Run locally

Use Hugo 0.154.5 and Go 1.25 or later. Go is only needed for the tests.

```sh
hugo server --source site
go -C site test -count=1 ./...
```

To preview local drafts, add `--buildDrafts` to the server command.

## Cutover and browser publishing

Configure a Hugo preview deployment from the repository root with the pinned Hugo version. The build command is `hugo --source site --minify --panicOnWarning` and the output directory is `site/public`. Verify the legacy blog URLs on the host, including requests without a trailing slash, and confirm retired tool and demo paths return 404. Promote the preview once the content and publishing flow are verified.

To test publishing, copy `site/pages-cms.yml` to `.pages.yml` at the repository root on the Hugo preview branch and connect that branch in the hosted Pages CMS app. Enable the editor on the production branch after the Hugo cutover. The legacy Next.js site does not recognize Hugo's draft flag.

In Pages CMS, open **Blog posts** and create a post. New posts start with **Draft** enabled. Save to continue editing from another device. To publish, set the publication date, turn off **Draft**, and save. The Git-connected host rebuilds the site. Avoid sharing sensitive draft content in a public repository because drafts are stored in Git.

Confirm setup by saving a test draft on one device, opening it on another, and publishing from the editor to a preview deployment.
