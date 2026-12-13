package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NimuthuGanegoda/WorldHistoryArchive/internal/models"
	"github.com/NimuthuGanegoda/WorldHistoryArchive/internal/store"
)

func newTestAPI(t *testing.T) *http.ServeMux {
	t.Helper()

	countries := []models.Country{
		{Name: "Sri Lanka", Code: "LK", Slug: "sri-lanka", Description: "Island nation."},
		{Name: "Japan", Code: "JP", Slug: "japan", Description: "Island empire."},
	}
	kingdoms := []models.Kingdom{
		{Slug: "anuradhapura", Title: "Anuradhapura Kingdom", Reign: "437 BCE – 1017 CE", Country: "Sri Lanka"},
		{Slug: "edo", Title: "Edo Shogunate", Reign: "1603–1868 CE", Country: "Japan"},
	}
	kings := []models.King{
		{Slug: "dutugemunu", Title: "King Dutugemunu", Kingdom: "anuradhapura", Country: "Sri Lanka", Reign: "161–137 BCE", Biography: "Unified the island."},
		{Slug: "ieyasu", Title: "Tokugawa Ieyasu", Kingdom: "edo", Country: "Japan", Reign: "1603–1605 CE", Biography: "Founded the Tokugawa shogunate."},
	}
	sites := []models.Site{
		{ID: "ruwanwelisaya", Name: "Ruwanwelisaya", Kingdom: "anuradhapura", Country: "Sri Lanka", Description: "Great stupa."},
		{ID: "himeji", Name: "Himeji Castle", Kingdom: "edo", Country: "Japan", Description: "Hilltop castle."},
	}

	marshal := func(v interface{}) []byte {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("marshaling fixture: %v", err)
		}
		return b
	}

	s := store.New()
	if err := s.LoadFromBytes(marshal(kings), marshal(kingdoms), marshal(sites), marshal(countries)); err != nil {
		t.Fatalf("loading fixture store: %v", err)
	}

	mux := http.NewServeMux()
	New(s).RegisterRoutes(mux)
	return mux
}

func request(t *testing.T, h http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decoding response %q: %v", rec.Body.String(), err)
	}
	return v
}

func TestHandleStats(t *testing.T) {
	mux := newTestAPI(t)
	rec := request(t, mux, "/api/stats")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("unexpected Content-Type: %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("unexpected CORS header: %q", got)
	}

	stats := decode[models.ArchiveStats](t, rec)
	want := models.ArchiveStats{TotalKings: 2, TotalKingdoms: 2, TotalSites: 2, TotalCountries: 2}
	if stats != want {
		t.Errorf("GetStats = %+v, expected %+v", stats, want)
	}
}

func TestHandleKingsFilters(t *testing.T) {
	mux := newTestAPI(t)

	tests := []struct {
		name      string
		target    string
		wantSlugs []string
	}{
		{"no filters", "/api/kings", []string{"dutugemunu", "ieyasu"}},
		{"country filter", "/api/kings?country=Japan", []string{"ieyasu"}},
		{"kingdom filter", "/api/kings?kingdom=anuradhapura", []string{"dutugemunu"}},
		{"search filter", "/api/kings?search=tokugawa", []string{"ieyasu"}},
		{"search is case insensitive", "/api/kings?search=DUTUGEMUNU", []string{"dutugemunu"}},
		{"limit truncates results", "/api/kings?limit=1", []string{"dutugemunu"}},
		{"invalid limit is ignored", "/api/kings?limit=abc", []string{"dutugemunu", "ieyasu"}},
		{"zero limit is ignored", "/api/kings?limit=0", []string{"dutugemunu", "ieyasu"}},
		{"no matches", "/api/kings?country=Egypt", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := request(t, mux, tt.target)
			if rec.Code != http.StatusOK {
				t.Fatalf("expected status 200, got %d", rec.Code)
			}

			kings := decode[[]models.King](t, rec)
			if len(kings) != len(tt.wantSlugs) {
				t.Fatalf("got %d kings (%v), expected %d (%v)", len(kings), slugsOf(kings), len(tt.wantSlugs), tt.wantSlugs)
			}
			for i, want := range tt.wantSlugs {
				if kings[i].Slug != want {
					t.Errorf("index %d: got slug %q, expected %q", i, kings[i].Slug, want)
				}
			}
		})
	}
}

func slugsOf(kings []models.King) []string {
	slugs := make([]string, len(kings))
	for i, k := range kings {
		slugs[i] = k.Slug
	}
	return slugs
}

func TestHandleKingBySlug(t *testing.T) {
	mux := newTestAPI(t)

	rec := request(t, mux, "/api/kings/dutugemunu")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	king := decode[models.King](t, rec)
	if king.Slug != "dutugemunu" || king.Title != "King Dutugemunu" {
		t.Errorf("unexpected king: %+v", king)
	}

	rec = request(t, mux, "/api/kings/does-not-exist")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
	if msg := decode[map[string]string](t, rec)["error"]; msg != "King not found" {
		t.Errorf("unexpected error message: %q", msg)
	}
}

func TestHandleDailyKings(t *testing.T) {
	mux := newTestAPI(t)

	tests := []struct {
		name    string
		target  string
		wantLen int
	}{
		{"explicit count", "/api/daily?count=1", 1},
		{"default count capped at dataset size", "/api/daily", 2},
		{"invalid count falls back to default", "/api/daily?count=abc", 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := request(t, mux, tt.target)
			if rec.Code != http.StatusOK {
				t.Fatalf("expected status 200, got %d", rec.Code)
			}
			if kings := decode[[]models.King](t, rec); len(kings) != tt.wantLen {
				t.Errorf("got %d daily kings, expected %d", len(kings), tt.wantLen)
			}
		})
	}
}

func TestHandleKingdoms(t *testing.T) {
	mux := newTestAPI(t)

	rec := request(t, mux, "/api/kingdoms")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if kingdoms := decode[[]models.Kingdom](t, rec); len(kingdoms) != 2 {
		t.Errorf("got %d kingdoms, expected 2", len(kingdoms))
	}

	rec = request(t, mux, "/api/kingdoms?country=Japan")
	kingdoms := decode[[]models.Kingdom](t, rec)
	if len(kingdoms) != 1 || kingdoms[0].Slug != "edo" {
		t.Errorf("unexpected kingdoms for Japan: %+v", kingdoms)
	}
}

func TestHandleKingdomBySlug(t *testing.T) {
	mux := newTestAPI(t)

	rec := request(t, mux, "/api/kingdoms/edo")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if kd := decode[models.Kingdom](t, rec); kd.Slug != "edo" {
		t.Errorf("unexpected kingdom: %+v", kd)
	}

	rec = request(t, mux, "/api/kingdoms/does-not-exist")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
	if msg := decode[map[string]string](t, rec)["error"]; msg != "Kingdom not found" {
		t.Errorf("unexpected error message: %q", msg)
	}
}

func TestHandleSites(t *testing.T) {
	mux := newTestAPI(t)

	tests := []struct {
		name    string
		target  string
		wantIDs []string
	}{
		{"all sites", "/api/sites", []string{"ruwanwelisaya", "himeji"}},
		{"country filter", "/api/sites?country=Sri%20Lanka", []string{"ruwanwelisaya"}},
		{"kingdom filter", "/api/sites?kingdom=edo", []string{"himeji"}},
		{"country takes precedence over kingdom", "/api/sites?country=Japan&kingdom=anuradhapura", []string{"himeji"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := request(t, mux, tt.target)
			if rec.Code != http.StatusOK {
				t.Fatalf("expected status 200, got %d", rec.Code)
			}
			sites := decode[[]models.Site](t, rec)
			if len(sites) != len(tt.wantIDs) {
				t.Fatalf("got %d sites, expected %d", len(sites), len(tt.wantIDs))
			}
			for i, want := range tt.wantIDs {
				if sites[i].ID != want {
					t.Errorf("index %d: got site %q, expected %q", i, sites[i].ID, want)
				}
			}
		})
	}
}

func TestHandleSiteByID(t *testing.T) {
	mux := newTestAPI(t)

	rec := request(t, mux, "/api/sites/himeji")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if site := decode[models.Site](t, rec); site.Name != "Himeji Castle" {
		t.Errorf("unexpected site: %+v", site)
	}

	rec = request(t, mux, "/api/sites/does-not-exist")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
	if msg := decode[map[string]string](t, rec)["error"]; msg != "Site not found" {
		t.Errorf("unexpected error message: %q", msg)
	}
}

func TestHandleCountries(t *testing.T) {
	mux := newTestAPI(t)

	rec := request(t, mux, "/api/countries")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if countries := decode[[]models.Country](t, rec); len(countries) != 2 {
		t.Errorf("got %d countries, expected 2", len(countries))
	}
}

func TestHandleCountryBySlug(t *testing.T) {
	mux := newTestAPI(t)

	type countryResponse struct {
		models.Country
		Kingdoms []models.Kingdom `json:"kingdoms"`
		Kings    []models.King    `json:"kings"`
		Sites    []models.Site    `json:"sites"`
	}

	rec := request(t, mux, "/api/countries/japan")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	resp := decode[countryResponse](t, rec)
	if resp.Name != "Japan" {
		t.Errorf("unexpected country: %+v", resp.Country)
	}
	if len(resp.Kingdoms) != 1 || len(resp.Kings) != 1 || len(resp.Sites) != 1 {
		t.Errorf("expected 1/1/1 related records, got %d/%d/%d", len(resp.Kingdoms), len(resp.Kings), len(resp.Sites))
	}

	rec = request(t, mux, "/api/countries/does-not-exist")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
	if msg := decode[map[string]string](t, rec)["error"]; msg != "Country not found" {
		t.Errorf("unexpected error message: %q", msg)
	}
}

func TestHandleCountrySubresources(t *testing.T) {
	mux := newTestAPI(t)

	tests := []struct {
		name   string
		target string
		decode func(*testing.T, *httptest.ResponseRecorder) int
	}{
		{"kingdoms", "/api/countries/japan/kingdoms", func(t *testing.T, rec *httptest.ResponseRecorder) int {
			return len(decode[[]models.Kingdom](t, rec))
		}},
		{"kings", "/api/countries/japan/kings", func(t *testing.T, rec *httptest.ResponseRecorder) int {
			return len(decode[[]models.King](t, rec))
		}},
		{"sites", "/api/countries/japan/sites", func(t *testing.T, rec *httptest.ResponseRecorder) int {
			return len(decode[[]models.Site](t, rec))
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := request(t, mux, tt.target)
			if rec.Code != http.StatusOK {
				t.Fatalf("expected status 200, got %d", rec.Code)
			}
			if got := tt.decode(t, rec); got != 1 {
				t.Errorf("got %d related records, expected 1", got)
			}
		})
	}
}

func TestHandleTimeline(t *testing.T) {
	mux := newTestAPI(t)

	rec := request(t, mux, "/api/timeline")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	entries := decode[[]models.TimelineEntry](t, rec)
	if len(entries) != 4 {
		t.Fatalf("got %d timeline entries, expected 4", len(entries))
	}
	for i := 1; i < len(entries); i++ {
		if entries[i-1].Year > entries[i].Year {
			t.Errorf("timeline not sorted: index %d year %d after year %d", i, entries[i].Year, entries[i-1].Year)
		}
	}
}

func TestHandleSearch(t *testing.T) {
	mux := newTestAPI(t)

	rec := request(t, mux, "/api/search?q=Dutugemunu")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	results := decode[[]models.SearchResult](t, rec)
	found := false
	for _, r := range results {
		if r.Type == "king" && r.Slug == "dutugemunu" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected king result for 'Dutugemunu', got %+v", results)
	}

	rec = request(t, mux, "/api/search?q=")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if results := decode[[]models.SearchResult](t, rec); len(results) != 0 {
		t.Errorf("expected no results for empty query, got %d", len(results))
	}
}
