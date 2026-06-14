// Package packagist exposes packagist.org as a kit Domain.
//
// A multi-domain host (ant) enables it with a single blank import:
//
//	import _ "github.com/tamnd/packagist-cli/packagist"
//
// The same Domain also builds the standalone packagist binary.
package packagist

import (
	"context"
	"time"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

func init() { kit.Register(Domain{}) }

// Domain is the packagist driver.
type Domain struct{}

// Info describes the scheme, hostnames, and binary identity.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "packagist",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "packagist",
			Short:  "PHP/Composer package registry search and info (packagist.org)",
			Long: `packagist fetches package search results and package info
from the public Packagist.org API. No API key required.`,
			Site: Host,
			Repo: "https://github.com/tamnd/packagist-cli",
		},
	}
}

// Register installs the client factory and operations onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	// search: find packages matching a query
	kit.Handle(app, kit.OpMeta{
		Name:    "search",
		Group:   "read",
		List:    true,
		Summary: "Search for Composer packages",
		Args:    []kit.Arg{{Name: "query", Help: "search query"}},
	}, searchOp)

	// info: fetch info for a single package
	kit.Handle(app, kit.OpMeta{
		Name:    "info",
		Group:   "read",
		Single:  true,
		Summary: "Show info for a Composer package",
		Args:    []kit.Arg{{Name: "name", Help: "package name (vendor/package)"}},
	}, infoOp)

	// list: list packages, optionally by vendor
	kit.Handle(app, kit.OpMeta{
		Name:    "list",
		Group:   "read",
		List:    true,
		Summary: "List all packages, optionally by vendor",
	}, listOp)
}

// newClient bridges kit.Config to Config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- inputs ---

type searchInput struct {
	Query  string        `kit:"arg" help:"search query"`
	Limit  int           `kit:"flag,inherit" help:"max results"`
	Delay  time.Duration `kit:"flag,inherit" help:"minimum spacing between requests"`
	Client *Client       `kit:"inject"`
}

type infoInput struct {
	Name   string  `kit:"arg" help:"package name (vendor/package)"`
	Client *Client `kit:"inject"`
}

type listInput struct {
	Vendor string        `kit:"flag" help:"filter by vendor (e.g. laravel)"`
	Limit  int           `kit:"flag,inherit" help:"max results"`
	Delay  time.Duration `kit:"flag,inherit" help:"minimum spacing between requests"`
	Client *Client       `kit:"inject"`
}

// --- handlers ---

func searchOp(ctx context.Context, in searchInput, emit func(Package) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 10
	}
	items, err := in.Client.Search(ctx, in.Query, limit)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

func infoOp(ctx context.Context, in infoInput, emit func(Package) error) error {
	pkg, err := in.Client.Info(ctx, in.Name)
	if err != nil {
		return mapErr(err)
	}
	return emit(pkg)
}

func listOp(ctx context.Context, in listInput, emit func(ListEntry) error) error {
	limit := in.Limit
	items, err := in.Client.List(ctx, in.Vendor, limit)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

// --- Resolver ---

// Classify maps a package name to (type, id).
func (Domain) Classify(input string) (uriType, id string, err error) {
	if input == "" {
		return "", "", errs.Usage("empty packagist reference")
	}
	return "package", input, nil
}

// Locate returns the packagist.org page URL for a (type, id).
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "package":
		return "https://packagist.org/packages/" + id, nil
	default:
		return "", errs.Usage("packagist has no resource type %q", uriType)
	}
}

// mapErr converts a library error into a kit error kind.
func mapErr(err error) error {
	return err
}
