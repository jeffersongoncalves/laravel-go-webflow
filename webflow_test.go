package webflow_test

import (
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-webflow"
)

func client() *webflow.Client {
	cfg := webflow.DefaultConfig()
	cfg.Token = "wf_tok"
	return webflow.WithConfig(cfg)
}

func TestCallsTheAPI(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{webflow.New()}})
	http := httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{"items": []any{}}))
	ctx := app.Context()
	wf := client()

	must := func(_ map[string]any, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(wf.CollectionItems(ctx, "col1", 20, 0))
	must(wf.CreateCollectionItem(ctx, "col1", map[string]any{"name": "Hello", "slug": "hello"}, true, false))
	must(wf.UpdateCollectionItem(ctx, "col1", "it1", map[string]any{"name": "Hi"}))
	must(wf.PublishSite(ctx, "site1", []string{"dom1"}, true))

	sent := http.Sent()
	if sent[0].URL != "https://api.webflow.com/v2/collections/col1/items?limit=20" || !sent[0].HasHeader("Authorization", "Bearer wf_tok") {
		t.Errorf("sent[0] = %s %v", sent[0].URL, sent[0].Header)
	}
	if body, _ := sent[1].JSON[map[string]any](); !reflect.DeepEqual(body, map[string]any{
		"fieldData": map[string]any{"name": "Hello", "slug": "hello"}, "isDraft": true, "isArchived": false}) {
		t.Errorf("sent[1] = %v", body)
	}
	if sent[2].Method != "PATCH" {
		t.Errorf("sent[2] = %s", sent[2].Method)
	}
	if body, _ := sent[3].JSON[map[string]any](); !reflect.DeepEqual(body, map[string]any{
		"customDomains": []any{"dom1"}, "publishToWebflowSubdomain": true}) {
		t.Errorf("sent[3] = %v", body)
	}
}

func TestErrors(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(app).
		Respond("*/sites", httpclienttest.JSON(map[string]any{"message": "Request not authorized"}).WithStatus(401)).
		Respond("*", httpclienttest.Text("Bad Gateway").WithStatus(502))
	ctx := app.Context()
	wf := client()

	_, err := wf.Sites(ctx)
	var api *webflow.APIError
	if !errors.As(err, &api) || api.Status != 401 || api.Message != "Webflow API error (HTTP 401): Request not authorized" {
		t.Errorf("err = %v", err)
	}
	_, err = wf.Forms(ctx, "s1")
	if !errors.As(err, &api) || api.Message != "Webflow API error (HTTP 502): Bad Gateway" {
		t.Errorf("err = %v", err)
	}
}
