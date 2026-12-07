![Laravel Go Webflow](banners/laravel-go-webflow.png)

# Laravel Go Webflow

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-webflow?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-webflow/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-webflow/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-webflow/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-webflow?style=flat-square)](LICENSE.md)

[Webflow Data API v2](https://developers.webflow.com/data/reference) client for [Laravel for Go](https://go.laravel.com): sites and publishing, CMS collections and items, forms and submissions.

Go port of [jeffersongoncalves/laravel-webflow](https://github.com/jeffersongoncalves/laravel-webflow).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-webflow
```

```go
import webflow "github.com/jeffersongoncalves/laravel-go-webflow"

laravel.Options{
	Packages: []laravel.Package{webflow.New()},
}
```

| Env | Default | |
|---|---|---|
| `WEBFLOW_API_TOKEN` | | Site or workspace API token |
| `WEBFLOW_BASE_URL` | `https://api.webflow.com/v2` | |

## Usage

```go
wf := webflow.From(ctx)

sites, err := wf.Sites(ctx)
wf.Site(ctx, "site1")
wf.PublishSite(ctx, "site1", []string{"dom1"}, true) // custom domains, webflow.io subdomain

wf.Collections(ctx, "site1")
wf.CollectionItems(ctx, "col1", 20, 0) // limit, offset (0 = not sent)
wf.CollectionItem(ctx, "col1", "it1")
wf.CreateCollectionItem(ctx, "col1", map[string]any{"name": "Hello", "slug": "hello"}, true, false) // draft, archived
wf.UpdateCollectionItem(ctx, "col1", "it1", map[string]any{"name": "Hi"})
wf.PublishCollectionItems(ctx, "col1", "it1", "it2")

wf.Forms(ctx, "site1")
wf.FormSubmissions(ctx, "form1", 50, 0)
```

Results are the decoded JSON (`map[string]any`). Errors come back as `error`: `*APIError` (`Webflow API error (HTTP <status>): <message>`, status and body), or the HTTP error. `webflow.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
