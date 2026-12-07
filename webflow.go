// Package webflow is a Webflow Data API v2 client for Laravel for Go: sites and publishing, CMS
// collections and items, forms and submissions.
package webflow

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from WEBFLOW_* env vars.
type Config struct {
	// Token (WEBFLOW_API_TOKEN) is a site or workspace API token.
	Token string
	// BaseURL (WEBFLOW_BASE_URL), default https://api.webflow.com/v2.
	BaseURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{BaseURL: "https://api.webflow.com/v2"} }

// APIError is a call Webflow refused: "Webflow API error (HTTP <status>): <message|error|body>",
// the HTTP status and the decoded body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return e.Message }

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads WEBFLOW_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.Token = env.String("WEBFLOW_API_TOKEN", "")
	cfg.BaseURL = cmp.Or(env.String("WEBFLOW_BASE_URL", ""), cfg.BaseURL)
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

// paging sends limit and offset when positive.
func paging(limit, offset int) url.Values {
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	if offset > 0 {
		q.Set("offset", strconv.Itoa(offset))
	}
	return q
}

func (c *Client) send(ctx context.Context, method, path string, query url.Values, body any) (map[string]any, error) {
	req := httpclient.BaseURL(strings.TrimRight(c.config.BaseURL, "/")).Token(c.config.Token).AcceptJSON()
	if len(query) > 0 {
		req = req.Query(query)
	}
	if body != nil {
		req = req.JSON(body)
	}
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	data, _ := res.JSON[map[string]any]()
	if res.Failed() {
		message, _ := data["message"].(string)
		e, _ := data["error"].(string)
		return nil, &APIError{Status: res.Status, Message: fmt.Sprintf("Webflow API error (HTTP %d): %s", res.Status, cmp.Or(message, e, res.Text())), Body: data}
	}
	return data, nil
}

func (c *Client) Get(ctx context.Context, path string, query url.Values) (map[string]any, error) {
	return c.send(ctx, http.MethodGet, path, query, nil)
}

func (c *Client) Post(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.send(ctx, http.MethodPost, path, nil, body)
}

func (c *Client) Patch(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.send(ctx, http.MethodPatch, path, nil, body)
}

func (c *Client) Sites(ctx context.Context) (map[string]any, error) {
	return c.Get(ctx, "/sites", nil)
}

func (c *Client) Site(ctx context.Context, siteID string) (map[string]any, error) {
	return c.Get(ctx, "/sites/"+siteID, nil)
}

// PublishSite publishes to custom domain ids and/or the webflow.io subdomain.
func (c *Client) PublishSite(ctx context.Context, siteID string, customDomains []string, webflowSubdomain bool) (map[string]any, error) {
	return c.Post(ctx, "/sites/"+siteID+"/publish", map[string]any{"customDomains": nonNil(customDomains), "publishToWebflowSubdomain": webflowSubdomain})
}

func (c *Client) Collections(ctx context.Context, siteID string) (map[string]any, error) {
	return c.Get(ctx, "/sites/"+siteID+"/collections", nil)
}

// CollectionItems lists items; limit and offset are sent when positive.
func (c *Client) CollectionItems(ctx context.Context, collectionID string, limit, offset int) (map[string]any, error) {
	return c.Get(ctx, "/collections/"+collectionID+"/items", paging(limit, offset))
}

func (c *Client) CollectionItem(ctx context.Context, collectionID, itemID string) (map[string]any, error) {
	return c.Get(ctx, "/collections/"+collectionID+"/items/"+itemID, nil)
}

// CreateCollectionItem takes fieldData keyed by field slug (name, slug, ...).
func (c *Client) CreateCollectionItem(ctx context.Context, collectionID string, fieldData map[string]any, isDraft, isArchived bool) (map[string]any, error) {
	return c.Post(ctx, "/collections/"+collectionID+"/items", map[string]any{"fieldData": fieldData, "isDraft": isDraft, "isArchived": isArchived})
}

func (c *Client) UpdateCollectionItem(ctx context.Context, collectionID, itemID string, fieldData map[string]any) (map[string]any, error) {
	return c.Patch(ctx, "/collections/"+collectionID+"/items/"+itemID, map[string]any{"fieldData": fieldData})
}

func (c *Client) PublishCollectionItems(ctx context.Context, collectionID string, itemIDs ...string) (map[string]any, error) {
	return c.Post(ctx, "/collections/"+collectionID+"/items/publish", map[string]any{"itemIds": nonNil(itemIDs)})
}

func (c *Client) Forms(ctx context.Context, siteID string) (map[string]any, error) {
	return c.Get(ctx, "/sites/"+siteID+"/forms", nil)
}

// FormSubmissions lists submissions; limit and offset are sent when positive.
func (c *Client) FormSubmissions(ctx context.Context, formID string, limit, offset int) (map[string]any, error) {
	return c.Get(ctx, "/forms/"+formID+"/submissions", paging(limit, offset))
}

// nonNil keeps an empty list a JSON [] instead of null.
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
