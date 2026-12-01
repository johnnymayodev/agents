package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/johnnymayodev/agents/agent-links/internal/catalog"
	"github.com/johnnymayodev/agents/agent-links/internal/config"
	"github.com/johnnymayodev/agents/agent-links/internal/harness"
	"github.com/johnnymayodev/agents/agent-links/internal/store"
	"github.com/johnnymayodev/agents/agent-links/internal/ui"
)

// fetchTimeout caps the whole tarball request.
const fetchTimeout = 30 * time.Second

// sourceFlags are the --repo and --source options. Both are only valid for
// bare agent-links and catalog.
type sourceFlags struct {
	repo, source       string
	hasRepo, hasSource bool
}

func (f sourceFlags) any() bool { return f.hasRepo || f.hasSource }

// extractSourceFlags removes --repo and --source (with a separate or
// =-joined value) from anywhere in args. A missing or repeated value, or an
// invalid repository, is an error.
func extractSourceFlags(args []string) ([]string, sourceFlags, error) {
	var flags sourceFlags
	rest := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		name, value, joined := strings.Cut(arg, "=")
		if name != "--repo" && name != "--source" {
			rest = append(rest, arg)
			continue
		}
		if !joined {
			if i+1 >= len(args) {
				return nil, flags, fmt.Errorf("missing value for %s", name)
			}
			i++
			value = args[i]
		}
		if value == "" {
			return nil, flags, fmt.Errorf("missing value for %s", name)
		}
		switch name {
		case "--repo":
			if flags.hasRepo {
				return nil, flags, errors.New("--repo given more than once")
			}
			if _, err := catalog.ParseRepo(value); err != nil {
				return nil, flags, err
			}
			flags.repo, flags.hasRepo = value, true
		default:
			if flags.hasSource {
				return nil, flags, errors.New("--source given more than once")
			}
			flags.source, flags.hasSource = value, true
		}
	}
	return rest, flags, nil
}

// acceptsSourceFlags reports whether the remaining arguments name a command
// that reads a source: bare agent-links (with or without --all) or catalog.
func acceptsSourceFlags(rest []string) bool {
	switch {
	case len(rest) == 0:
		return true
	case len(rest) == 1:
		return rest[0] == "--all" || rest[0] == "catalog"
	case len(rest) == 2:
		return rest[0] == "catalog" && rest[1] == "--list"
	}
	return false
}

// offlineError marks a failed download, as opposed to a broken local source.
type offlineError struct{ err error }

func (e offlineError) Error() string { return e.err.Error() }
func (e offlineError) Unwrap() error { return e.err }

// errReported means the flow already printed what went wrong; the run exits
// 1 without another error line.
var errReported = errors.New("reported")

// openSource picks the source: --source if given, otherwise the --repo or
// configured repository downloaded as one tarball. A download failure is an
// offlineError.
func openSource(opts Options, cfg config.Config, flags sourceFlags) (*catalog.Source, error) {
	if flags.hasSource {
		path := flags.source
		if !filepath.IsAbs(path) {
			path = filepath.Join(opts.Cwd, path)
		}
		path = filepath.Clean(path)
		if !isCheckout(path) {
			return nil, fmt.Errorf("not an agents checkout: %s (no %s or skills/)", path, harness.SourceFileName)
		}
		return catalog.LocalSource(path)
	}

	spec := cfg.Repo
	if flags.hasRepo {
		spec = flags.repo
	}
	repo, err := catalog.ParseRepo(spec)
	if err != nil {
		return nil, err
	}
	client := opts.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: fetchTimeout}
	}
	base := opts.CodeloadURL
	if base == "" {
		base = catalog.CodeloadURL
	}
	ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
	defer cancel()
	src, err := catalog.FetchTarball(ctx, client, base, repo)
	if err != nil {
		return nil, offlineError{err}
	}
	return src, nil
}

func isCheckout(path string) bool {
	for _, name := range []string{harness.SourceFileName, "skills"} {
		if _, err := os.Stat(filepath.Join(path, name)); err == nil {
			return true
		}
	}
	return false
}

// catalogListFlow prints every item in the source with its store state. When
// the source cannot be downloaded it prints the installed items, reports
// that it is offline on stderr, and fails.
func catalogListFlow(ctx harness.Context, p ui.Prompter, opts Options, cfg config.Config, flags sourceFlags) error {
	manifest, err := store.LoadManifest(ctx.Store)
	if err != nil {
		return err
	}

	src, err := openSource(opts, cfg, flags)
	var offline offlineError
	if errors.As(err, &offline) {
		rows, _, err := catalogRows(ctx, manifest, nil)
		if err != nil {
			return err
		}
		storePath := harness.DisplayPath(ctx.Store, ctx.Home)
		printCatalog(p, "Installed items: "+storePath, storePath, rows, nil)
		fmt.Fprintf(p.Err, "offline: %v; showing installed items only\n", offline.err)
		return errReported
	}
	if err != nil {
		return err
	}

	items, err := src.Catalog()
	if err != nil {
		return err
	}
	rows, notes, err := catalogRows(ctx, manifest, items)
	if err != nil {
		return err
	}
	printCatalog(p, "Catalog: "+src.Label, src.Label, rows, notes)
	return nil
}

// printCatalog prints the table, or a one-line message when there are no
// rows.
func printCatalog(p ui.Prompter, title, where string, rows []ui.CatalogRow, notes []string) {
	if len(rows) == 0 {
		fmt.Fprintf(p.Out, "No items in %s.\n", where)
		return
	}
	fmt.Fprintln(p.Out, ui.RenderCatalogTable(title, rows, notes))
}

// catalogRows merges the source items with the installed ones. items is nil
// when offline, which lists installed items only.
func catalogRows(ctx harness.Context, manifest store.Manifest, items []catalog.Item) ([]ui.CatalogRow, []string, error) {
	offered := make(map[string]catalog.Item, len(items))
	all := append([]catalog.Item(nil), items...)
	for _, it := range items {
		offered[it.ID] = it
	}
	for _, e := range manifest.Items {
		if _, ok := offered[e.ID]; ok {
			continue
		}
		if it, ok := catalog.ItemFromID(e.ID); ok {
			all = append(all, it)
		}
	}
	catalog.SortItems(all)

	var rows []ui.CatalogRow
	var unavailable, unmanaged []string
	for _, it := range all {
		row := ui.CatalogRow{Item: it.Name, Group: it.Group}
		if it.Kind == catalog.Instructions {
			row.Group = "instructions"
		}
		source, inSource := offered[it.ID]
		if source.Unavailable != "" {
			row.Item += " (unavailable)"
			unavailable = append(unavailable, it.ID+": "+source.Unavailable)
		}

		if entry, installed := manifest.Find(it.ID); installed {
			row.Installed = true
			switch {
			case items != nil && !inSource:
				row.UpdateText = "not in source"
			case inSource && source.Unavailable == "" && source.Hash != entry.Hash:
				row.Update = true
			}
			edited, err := store.HasLocalEdits(ctx.Store, entry)
			row.LocalEdits = edited || err != nil
		} else {
			path, err := store.ItemPath(ctx.Store, it.ID)
			if err != nil {
				return nil, nil, err
			}
			if _, err := os.Lstat(path); err == nil {
				unmanaged = append(unmanaged, it.ID+": present in the store but not managed (download adopts it if identical)")
			}
		}
		rows = append(rows, row)
	}
	return rows, append(unavailable, unmanaged...), nil
}
