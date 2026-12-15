// Command init personalizes a repository created from 11ximi/lite-app-template
// in one step: rewrites Go module paths, app metadata, mygo.config.ts, and docs.
//
// Usage:
//
//	go run ./scripts/init -name "Lite-Notes" -module "github.com/11ximi/Lite-Notes"
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	templateModule = "github.com/11ximi/lite-app-template"
	templateRepo   = "11ximi/lite-app-template"
	templateSlug   = "lite-app-template"
	templateID     = "app.lite.template"
	templateName   = "Lite App"
)

func main() {
	name := flag.String("name", "", "Display name of the new app (e.g. Lite Notes)")
	module := flag.String("module", "", "Go module path (e.g. github.com/11ximi/Lite-Notes)")
	slug := flag.String("slug", "", "Lowercase slug (defaults to kebab-case of -name)")
	id := flag.String("id", "", "Bundle identifier (defaults to app.lite.<slug>)")
	ghRepo := flag.String("github", "", "GitHub owner/repo (defaults to owner/repo from -module)")
	flag.Parse()

	if strings.TrimSpace(*name) == "" || strings.TrimSpace(*module) == "" {
		fmt.Fprintln(os.Stderr, `Usage: go run ./scripts/init -name "Lite Notes" -module "github.com/11ximi/Lite-Notes"`)
		flag.PrintDefaults()
		os.Exit(2)
	}

	appName := strings.TrimSpace(*name)
	modPath := strings.TrimSpace(*module)
	appSlug := strings.TrimSpace(*slug)
	if appSlug == "" {
		appSlug = toSlug(appName)
	}
	appID := strings.TrimSpace(*id)
	if appID == "" {
		appID = "app.lite." + strings.ReplaceAll(appSlug, "-", "")
	}
	repo := strings.TrimSpace(*ghRepo)
	if repo == "" {
		repo = inferRepo(modPath)
	}

	replacements := []struct{ old, new string }{
		{templateModule, modPath},
		{templateRepo, repo},
		{templateID, appID},
		{templateSlug, appSlug},
		{templateName, appName},
	}

	changed := 0
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "build", "dist", "node_modules":
				return filepath.SkipDir
			}
			return nil
		}
		// Never rewrite the init script itself so constants stay intact.
		if filepath.ToSlash(path) == "scripts/init/main.go" {
			return nil
		}
		if !isTextTarget(path) {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		updated := string(raw)
		for _, r := range replacements {
			updated = strings.ReplaceAll(updated, r.old, r.new)
		}
		if updated == string(raw) {
			return nil
		}
		if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
			return err
		}
		changed++
		fmt.Println("updated:", path)
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "init failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nPersonalized %d files for %s (%s).\n", changed, appName, modPath)
	fmt.Println("Next steps:")
	fmt.Println("  1. go mod tidy && make check")
	fmt.Println("  2. go tool mygo keygen   # paste publicKey into mygo.config.ts, add private key as GitHub Secret MYGO_UPDATER_PRIVATE_KEY")
	fmt.Println("  3. Start adding features under internal/features/<your-feature>/ and register in internal/app/app.go")
}

func isTextTarget(path string) bool {
	base := filepath.Base(path)
	switch base {
	case "go.mod", "Makefile", "README.md", "AGENTS.md", "RELEASING.md", "CHANGELOG.md", "mygo.config.ts":
		return true
	}
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".go", ".md", ".yml", ".yaml", ".ts", ".json":
		return true
	}
	return false
}

func toSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevDash = false
		default:
			if !prevDash && b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func inferRepo(mod string) string {
	const prefix = "github.com/"
	if strings.HasPrefix(mod, prefix) {
		parts := strings.Split(strings.TrimPrefix(mod, prefix), "/")
		if len(parts) >= 2 {
			return parts[0] + "/" + parts[1]
		}
	}
	return "owner/repo"
}
