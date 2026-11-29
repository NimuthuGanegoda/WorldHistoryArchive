package ssg

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"

	"github.com/NimuthuGanegoda/WorldHistoryArchive/internal/store"
	"github.com/NimuthuGanegoda/WorldHistoryArchive/internal/web"
)

// Generator builds static HTML & JSON files for deployment.
type Generator struct {
	store  *store.Store
	server *web.Server
}

// New creates a new static site generator.
func New(s *store.Store, srv *web.Server) *Generator {
	return &Generator{
		store:  s,
		server: srv,
	}
}

// Build generates all static pages into outputDir.
func (g *Generator) Build(outputDir string) error {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	handler := g.server.Handler()

	// List of core static routes to pre-render
	routes := []string{
		"/",
		"/countries",
		"/kings",
		"/kingdoms",
		"/timeline",
		"/sites",
		"/map",
		"/about",
		// JSON APIs
		"/api/stats",
		"/api/kings",
		"/api/kingdoms",
		"/api/sites",
		"/api/countries",
		"/api/timeline",
		"/api/daily",
	}

	// Add dynamic detail routes for all countries, kings, kingdoms, sites
	for _, c := range g.store.GetCountries() {
		routes = append(routes, "/countries/"+c.Slug)
		routes = append(routes, "/api/countries/"+c.Slug)
	}
	for _, k := range g.store.GetKings() {
		routes = append(routes, "/kings/"+k.Slug)
		routes = append(routes, "/api/kings/"+k.Slug)
	}
	for _, kd := range g.store.GetKingdoms() {
		routes = append(routes, "/kingdoms/"+kd.Slug)
		routes = append(routes, "/api/kingdoms/"+kd.Slug)
	}
	for _, site := range g.store.GetSites() {
		routes = append(routes, "/sites/"+site.ID)
		routes = append(routes, "/api/sites/"+site.ID)
	}

	for _, route := range routes {
		req := httptest.NewRequest("GET", route, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			return fmt.Errorf("rendering %s failed with status %d", route, rec.Code)
		}

		var targetFile string
		if route == "/" {
			targetFile = filepath.Join(outputDir, "index.html")
		} else if isAPIRoute(route) {
			targetFile = filepath.Join(outputDir, route+".json")
		} else {
			targetFile = filepath.Join(outputDir, route, "index.html")
		}

		if err := os.MkdirAll(filepath.Dir(targetFile), 0755); err != nil {
			return fmt.Errorf("creating parent dir for %s: %w", targetFile, err)
		}

		if err := os.WriteFile(targetFile, rec.Body.Bytes(), 0644); err != nil {
			return fmt.Errorf("writing %s: %w", targetFile, err)
		}
	}

	// Write .nojekyll for GitHub Pages
	_ = os.WriteFile(filepath.Join(outputDir, ".nojekyll"), []byte(""), 0644)

	// Copy index.html as 404.html for GitHub Pages fallback routing
	if indexBytes, err := os.ReadFile(filepath.Join(outputDir, "index.html")); err == nil {
		_ = os.WriteFile(filepath.Join(outputDir, "404.html"), indexBytes, 0644)
	}

	return nil
}

func isAPIRoute(route string) bool {
	return len(route) >= 4 && route[:4] == "/api"
}

// ExportMarkdown exports all records into structured Markdown files.
func (g *Generator) ExportMarkdown(outputDir string) error {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	// 1. Export Kingdoms index
	var kingdomIndex = "# 🏰 Historical Kingdoms\n\n"
	for _, kd := range g.store.GetKingdoms() {
		kingdomIndex += fmt.Sprintf("- **[%s](%s/index.md)** (%s) — %s\n", kd.Title, kd.Slug, kd.Reign, kd.Description)

		kdDir := filepath.Join(outputDir, kd.Slug)
		_ = os.MkdirAll(kdDir, 0755)

		var kdContent = fmt.Sprintf("# %s\n\n*Period: %s* • *Region: %s* • *Capital: %s*\n\n%s\n\n", kd.Title, kd.Reign, kd.Country, kd.Capital, kd.Biography)
		for _, sec := range kd.Sections {
			if sec.Heading != "" {
				kdContent += fmt.Sprintf("## %s\n\n", sec.Heading)
			}
			for _, p := range sec.Content {
				kdContent += fmt.Sprintf("%s\n\n", p)
			}
		}
		if len(kd.PrimarySources) > 0 {
			kdContent += "## Primary Chronicles & Archival Sources\n\n"
			for _, src := range kd.PrimarySources {
				kdContent += fmt.Sprintf("- %s\n", src)
			}
			kdContent += "\n"
		}
		if len(kd.Filmography) > 0 {
			kdContent += "## Cinema, Historical Films & Video Documentaries\n\n"
			for _, v := range kd.Filmography {
				kdContent += fmt.Sprintf("- **[%s](%s)** (%s, %s) — %s\n", v.Title, v.WatchURL, v.Category, v.Year, v.Description)
			}
			kdContent += "\n"
		}
		_ = os.WriteFile(filepath.Join(kdDir, "index.md"), []byte(kdContent), 0644)
	}
	_ = os.WriteFile(filepath.Join(outputDir, "kingdoms.md"), []byte(kingdomIndex), 0644)

	// 2. Export Kings
	for _, k := range g.store.GetKings() {
		kdSlug := k.KingdomSlug
		if kdSlug == "" {
			kdSlug = store.Slugify(k.Kingdom)
		}
		kdDir := filepath.Join(outputDir, kdSlug)
		_ = os.MkdirAll(kdDir, 0755)

		var kContent = fmt.Sprintf("# %s\n\n**Reign:** %s\n**Kingdom:** %s\n**Region:** %s\n\n## Biography\n\n%s\n",
			k.Title, k.Reign, k.Kingdom, k.Country, k.Biography)

		for _, sec := range k.Sections {
			if sec.Heading != "" {
				kContent += fmt.Sprintf("\n## %s\n\n", sec.Heading)
			}
			for _, p := range sec.Content {
				kContent += fmt.Sprintf("%s\n\n", p)
			}
		}

		if k.InternationalConnections != "" {
			kContent += fmt.Sprintf("\n## International Connections\n\n%s\n", k.InternationalConnections)
		}

		if len(k.PrimarySources) > 0 {
			kContent += "\n## Primary Chronicles, Epigraphy & Scholarly Sources\n\n"
			for _, src := range k.PrimarySources {
				kContent += fmt.Sprintf("- %s\n", src)
			}
		}

		if len(k.Filmography) > 0 {
			kContent += "\n## Cinema, Historical Films & Video Documentaries\n\n"
			for _, v := range k.Filmography {
				kContent += fmt.Sprintf("- **[%s](%s)** (%s, %s) — %s\n", v.Title, v.WatchURL, v.Category, v.Year, v.Description)
			}
		}

		_ = os.WriteFile(filepath.Join(kdDir, k.Slug+".md"), []byte(kContent), 0644)
	}

	// 3. Export Sites
	sitesDir := filepath.Join(outputDir, "sites")
	_ = os.MkdirAll(sitesDir, 0755)
	for _, site := range g.store.GetSites() {
		siteContent := fmt.Sprintf("# %s\n\n**Type:** %s\n**Kingdom:** %s\n**Period:** %s\n**Built By:** %s\n**Coordinates:** %f, %f\n**Status:** %s\n\n## Description\n\n%s\n\n## History\n\n%s\n\n## Engineering & Construction\n\n%s\n\n## Architecture\n\n%s\n\n## Technical Specifications\n\n- **Dimensions:** %s\n- **Materials:** %s\n- **Epigraphy:** %s\n",
			site.Name, site.Type, site.Kingdom, site.Period, site.BuiltBy, site.Coordinates.Lat, site.Coordinates.Lng, site.CurrentStatus, site.Description, site.History, site.Construction, site.Architecture, site.Dimensions, site.Materials, site.Epigraphy)
		if len(site.PrimarySources) > 0 {
			siteContent += "\n## Primary Sources & Archaeological Citations\n\n"
			for _, src := range site.PrimarySources {
				siteContent += fmt.Sprintf("- %s\n", src)
			}
		}
		if len(site.Filmography) > 0 {
			siteContent += "\n## Embedded Video Tours, 3D Reconstructions & Films\n\n"
			for _, v := range site.Filmography {
				siteContent += fmt.Sprintf("- **[%s](%s)** (%s, %s) — %s\n", v.Title, v.WatchURL, v.Category, v.Year, v.Description)
			}
		}
		_ = os.WriteFile(filepath.Join(sitesDir, site.ID+".md"), []byte(siteContent), 0644)
	}

	// 4. Export JSON dump
	stats := g.store.GetStats()
	statsBytes, _ := json.MarshalIndent(stats, "", "  ")
	_ = os.WriteFile(filepath.Join(outputDir, "stats.json"), statsBytes, 0644)

	return nil
}
