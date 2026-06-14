package packagist_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/packagist-cli/packagist"
)

const fakeSearchJSON = `{"results":[{"name":"laravel/framework","description":"The Laravel Framework.","downloads":{"total":312456789},"url":"https://packagist.org/packages/laravel/framework","repository":"https://github.com/laravel/framework"},{"name":"laravel/laravel","description":"The Laravel Application.","downloads":{"total":98765432},"url":"https://packagist.org/packages/laravel/laravel","repository":"https://github.com/laravel/laravel"}],"total":90967}`

const fakeInfoJSON = `{"package":{"name":"laravel/framework","description":"The Laravel Framework.","repository":"https://github.com/laravel/framework","downloads":{"total":312456789,"monthly":5678901,"daily":123456},"favers":32456}}`

func newTestClient(ts *httptest.Server) *packagist.Client {
	cfg := packagist.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return packagist.NewClient(cfg)
}

func TestSearchSendsUA(t *testing.T) {
	var gotUA string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		_, _ = fmt.Fprint(w, fakeSearchJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Search(context.Background(), "laravel", 0)
	if err != nil {
		t.Fatal(err)
	}
	if gotUA == "" {
		t.Error("User-Agent not sent")
	}
}

func TestSearchParsesTwoPackages(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeSearchJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	items, err := c.Search(context.Background(), "laravel", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(items))
	}
	if items[0].Name != "laravel/framework" {
		t.Errorf("items[0].Name = %q, want laravel/framework", items[0].Name)
	}
	if items[0].Description != "The Laravel Framework." {
		t.Errorf("items[0].Description = %q", items[0].Description)
	}
	if items[0].Downloads != 312456789 {
		t.Errorf("items[0].Downloads = %d, want 312456789", items[0].Downloads)
	}
	if items[0].URL != "https://packagist.org/packages/laravel/framework" {
		t.Errorf("items[0].URL = %q", items[0].URL)
	}
	if items[1].Name != "laravel/laravel" {
		t.Errorf("items[1].Name = %q, want laravel/laravel", items[1].Name)
	}
}

func TestSearchLimitRespected(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeSearchJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	items, err := c.Search(context.Background(), "laravel", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Errorf("len(items) = %d, want 1", len(items))
	}
}

func TestSearchRetriesOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = fmt.Fprint(w, fakeSearchJSON)
	}))
	defer ts.Close()

	cfg := packagist.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 3
	c := packagist.NewClient(cfg)

	_, err := c.Search(context.Background(), "laravel", 0)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
}

func TestInfoParsesPackage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeInfoJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	pkg, err := c.Info(context.Background(), "laravel/framework")
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Name != "laravel/framework" {
		t.Errorf("pkg.Name = %q, want laravel/framework", pkg.Name)
	}
	if pkg.Downloads != 312456789 {
		t.Errorf("pkg.Downloads = %d, want 312456789", pkg.Downloads)
	}
	if pkg.Favers != 32456 {
		t.Errorf("pkg.Favers = %d, want 32456", pkg.Favers)
	}
}

const fakeListJSON = `{"packageNames":["laravel/laravel","laravel/framework","laravel/cashier","laravel/passport","laravel/sanctum"]}`

func TestListParsesVendor(t *testing.T) {
	var gotQuery string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = fmt.Fprint(w, fakeListJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	items, err := c.List(context.Background(), "laravel", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 5 {
		t.Fatalf("len(items) = %d, want 5", len(items))
	}
	if items[0].Name != "laravel/laravel" {
		t.Errorf("items[0].Name = %q, want laravel/laravel", items[0].Name)
	}
	if items[0].Rank != 1 {
		t.Errorf("items[0].Rank = %d, want 1", items[0].Rank)
	}
	if items[0].URL != "https://packagist.org/packages/laravel/laravel" {
		t.Errorf("items[0].URL = %q", items[0].URL)
	}
	if gotQuery != "vendor=laravel" {
		t.Errorf("query = %q, want vendor=laravel", gotQuery)
	}
}

func TestListLimitRespected(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeListJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	items, err := c.List(context.Background(), "laravel", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Errorf("len(items) = %d, want 3", len(items))
	}
}
