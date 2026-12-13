package store

import (
	"testing"
	"time"

	"github.com/NimuthuGanegoda/WorldHistoryArchive/internal/models"
)

func TestParseStartYear(t *testing.T) {
	tests := []struct {
		reign    string
		expected int
	}{
		{"543–505 BCE", -543},
		{"205–161 BCE", -205},
		{"c. 2nd Century BCE", -200},
		{"c. 2nd c. BCE", -200},
		{"1017–1070 CE", 1017},
		{"1236–1284 CE", 1236},
		{"1st Century CE", 0},
		{"2nd Century CE", 100},
		{"", 9999},
	}

	for _, tt := range tests {
		got := ParseStartYear(tt.reign)
		if got != tt.expected {
			t.Errorf("ParseStartYear(%q) = %d, expected %d", tt.reign, got, tt.expected)
		}
	}
}

func TestFormatYear(t *testing.T) {
	tests := []struct {
		year     int
		expected string
	}{
		{-543, "543 BCE"},
		{-1, "1 BCE"},
		{0, "1 CE"},
		{1017, "1017 CE"},
		{9999, "Unknown Date"},
	}

	for _, tt := range tests {
		if got := FormatYear(tt.year); got != tt.expected {
			t.Errorf("FormatYear(%d) = %q, expected %q", tt.year, got, tt.expected)
		}
	}
}

func TestSlugify(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Sri Lanka", "sri-lanka"},
		{"  Ancient Egypt  ", "ancient-egypt"},
		{"King's Kingdom", "kings-kingdom"},
		{"Rome & Italy", "rome-&-italy"},
		{"Mesoamerica/Maya", "mesoamerica-maya"},
		{"", ""},
	}

	for _, tt := range tests {
		if got := Slugify(tt.input); got != tt.expected {
			t.Errorf("Slugify(%q) = %q, expected %q", tt.input, got, tt.expected)
		}
	}
}

func TestStoreDailyKingsDeterministic(t *testing.T) {
	s := New()
	kings := []models.King{
		{Slug: "k1", Title: "King One", Reign: "100 CE"},
		{Slug: "k2", Title: "King Two", Reign: "200 CE"},
		{Slug: "k3", Title: "King Three", Reign: "300 CE"},
		{Slug: "k4", Title: "King Four", Reign: "400 CE"},
		{Slug: "k5", Title: "King Five", Reign: "500 CE"},
		{Slug: "k6", Title: "King Six", Reign: "600 CE"},
		{Slug: "k7", Title: "King Seven", Reign: "700 CE"},
	}
	s.populate(kings, nil, nil, nil)

	fixedDate := time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)
	daily1 := s.GetDailyKings(3, fixedDate)
	daily2 := s.GetDailyKings(3, fixedDate)

	if len(daily1) != 3 {
		t.Fatalf("expected 3 daily kings, got %d", len(daily1))
	}

	for i := range daily1 {
		if daily1[i].Slug != daily2[i].Slug {
			t.Errorf("GetDailyKings not deterministic: index %d got %s vs %s", i, daily1[i].Slug, daily2[i].Slug)
		}
	}
}

func TestStoreSearch(t *testing.T) {
	s := New()
	kings := []models.King{
		{Slug: "dutugemunu", Title: "King Dutugemunu", Kingdom: "anuradhapura", Reign: "161–137 BCE", Biography: "Unified the island."},
		{Slug: "vijaya", Title: "King Vijaya", Kingdom: "tambapanni", Reign: "543–505 BCE", Biography: "First recorded king."},
	}
	kingdoms := []models.Kingdom{
		{Slug: "anuradhapura", Title: "Anuradhapura Kingdom", Reign: "437 BCE – 1017 CE"},
	}
	sites := []models.Site{
		{ID: "ruwanwelisaya", Name: "Ruwanwelisaya", Kingdom: "Anuradhapura", Description: "Great stupa."},
	}

	s.populate(kings, kingdoms, sites, nil)

	results := s.Search("Dutugemunu")
	if len(results) == 0 {
		t.Fatal("expected search results for 'Dutugemunu', got 0")
	}

	foundKing := false
	for _, r := range results {
		if r.Slug == "dutugemunu" && r.Type == "king" {
			foundKing = true
		}
	}
	if !foundKing {
		t.Error("expected to find king Dutugemunu in search results")
	}
}

func TestStoreNormalizesKingdomTitles(t *testing.T) {
	s := New()
	countries := []models.Country{
		{Name: "Sri Lanka", Code: "LK", Slug: "sri-lanka"},
	}
	kingdoms := []models.Kingdom{
		{Slug: "anuradhapura", Title: "Anuradhapura Kingdom", Reign: "437 BCE – 1017 CE", Country: "Sri Lanka"},
	}
	kings := []models.King{
		{Slug: "dutugemunu", Title: "King Dutugemunu", Kingdom: "anuradhapura", KingdomSlug: "anuradhapura", Country: "Sri Lanka", Reign: "161–137 BCE"},
	}
	sites := []models.Site{
		{ID: "ruwanwelisaya", Name: "Ruwanwelisaya", Kingdom: "anuradhapura", KingdomSlug: "anuradhapura", Country: "Sri Lanka", Coordinates: models.Coordinates{Lat: 8.35, Lng: 80.39}},
	}

	s.populate(kings, kingdoms, sites, countries)

	king, ok := s.GetKingBySlug("dutugemunu")
	if !ok {
		t.Fatal("expected king to be indexed")
	}
	if king.Kingdom != "Anuradhapura Kingdom" {
		t.Errorf("expected canonical kingdom title, got %q", king.Kingdom)
	}

	site, ok := s.GetSiteByID("ruwanwelisaya")
	if !ok {
		t.Fatal("expected site to be indexed")
	}
	if site.Kingdom != "Anuradhapura Kingdom" {
		t.Errorf("expected canonical kingdom title, got %q", site.Kingdom)
	}

	var kingdomEntry *models.TimelineEntry
	for _, entry := range s.GetTimeline() {
		if entry.Type == "kingdom" && entry.Slug == "anuradhapura" {
			entryCopy := entry
			kingdomEntry = &entryCopy
			break
		}
	}
	if kingdomEntry == nil {
		t.Fatal("expected Anuradhapura kingdom in timeline")
	}
	if kingdomEntry.Kingdom != "Anuradhapura Kingdom" {
		t.Errorf("expected timeline to show kingdom title, got %q", kingdomEntry.Kingdom)
	}
}

func TestStoreResolvesLegacyAliases(t *testing.T) {
	s := New()
	countries := []models.Country{
		{Name: "Ancient Egypt", Code: "EG", Slug: "egypt"},
	}
	kingdoms := []models.Kingdom{
		{Slug: "old-kingdom-egypt", Title: "Old Kingdom of Egypt (Age of the Pyramids)", Reign: "c. 2686–2181 BCE", Country: "Ancient Egypt", CountrySlug: "ancient-egypt", Description: "The age of the pyramid builders.", Sections: []models.Section{{Heading: "Statecraft", Content: []string{"Generic section copy."}}}},
	}
	kings := []models.King{
		{Slug: "khufu", Title: "Pharaoh Khufu", Kingdom: "Old Kingdom of Egypt (Age of the Pyramids)", Country: "Ancient Egypt", CountrySlug: "ancient-egypt", Reign: "c. 2589–2566 BCE"},
	}
	sites := []models.Site{
		{ID: "giza-pyramids", Name: "Great Pyramids of Giza", Kingdom: "old-kingdom-egypt", Country: "Ancient Egypt", CountrySlug: "ancient-egypt"},
	}

	s.populate(kings, kingdoms, sites, countries)

	kingdom, ok := s.GetKingdomBySlug("old-kingdom-egypt")
	if !ok {
		t.Fatal("expected kingdom to be indexed")
	}
	if kingdom.CountrySlug != "egypt" || kingdom.Country != "Ancient Egypt" {
		t.Errorf("expected legacy country alias to resolve to Egypt, got %q (%q)", kingdom.Country, kingdom.CountrySlug)
	}
	if kingdom.Description != "The age of the pyramid builders." {
		t.Errorf("expected curated description to be preserved, got %q", kingdom.Description)
	}

	king, ok := s.GetKingBySlug("khufu")
	if !ok {
		t.Fatal("expected king to be indexed")
	}
	if king.KingdomSlug != "old-kingdom-egypt" {
		t.Errorf("expected kingdom title to resolve by name, got %q", king.KingdomSlug)
	}

	site, ok := s.GetSiteByID("giza-pyramids")
	if !ok {
		t.Fatal("expected site to be indexed")
	}
	if site.Kingdom != "Old Kingdom of Egypt (Age of the Pyramids)" {
		t.Errorf("expected canonical kingdom title, got %q", site.Kingdom)
	}
	if site.Country != "Ancient Egypt" {
		t.Errorf("expected canonical country name, got %q", site.Country)
	}
}

func TestCountryKingdomHierarchy(t *testing.T) {
	s := New()
	countries := []models.Country{
		{Name: "Sri Lanka", Code: "LK", Slug: "sri-lanka", Description: "Island nation."},
		{Name: "Japan", Code: "JP", Slug: "japan", Description: "Island empire."},
	}
	kingdoms := []models.Kingdom{
		{Slug: "anuradhapura", Title: "Anuradhapura Kingdom", Reign: "437 BCE – 1017 CE", Country: "Sri Lanka"},
		{Slug: "edo-shogunate", Title: "Edo Shogunate", Reign: "1603–1868 CE", Country: "Japan"},
	}
	kings := []models.King{
		{Slug: "dutugemunu", Title: "King Dutugemunu", Kingdom: "anuradhapura", Country: "Sri Lanka", Reign: "161–137 BCE"},
		{Slug: "ieyasu", Title: "Tokugawa Ieyasu", Kingdom: "edo-shogunate", Country: "Japan", Reign: "1603–1605 CE"},
	}
	sites := []models.Site{
		{ID: "ruwanwelisaya", Name: "Ruwanwelisaya", Kingdom: "anuradhapura", Country: "Sri Lanka", Coordinates: models.Coordinates{Lat: 8.35, Lng: 80.39}},
		{ID: "himeji", Name: "Himeji Castle", Kingdom: "edo-shogunate", Country: "Japan", Coordinates: models.Coordinates{Lat: 34.83, Lng: 134.69}},
	}

	s.populate(kings, kingdoms, sites, countries)

	// Check country retrieval
	lk, exists := s.GetCountryBySlug("sri-lanka")
	if !exists || lk.Name != "Sri Lanka" {
		t.Fatalf("expected Sri Lanka country, got %v (exists=%v)", lk, exists)
	}
	if lk.KingdomsCount != 1 || lk.RulersCount != 1 || lk.SitesCount != 1 {
		t.Errorf("expected counts 1/1/1 for Sri Lanka, got %d/%d/%d", lk.KingdomsCount, lk.RulersCount, lk.SitesCount)
	}

	jp, exists := s.GetCountryBySlug("japan")
	if !exists || jp.Name != "Japan" {
		t.Fatalf("expected Japan country, got %v (exists=%v)", jp, exists)
	}
	if jp.KingdomsCount != 1 || jp.RulersCount != 1 || jp.SitesCount != 1 {
		t.Errorf("expected counts 1/1/1 for Japan, got %d/%d/%d", jp.KingdomsCount, jp.RulersCount, jp.SitesCount)
	}

	// Check kingdom subcategory filter
	lkKingdoms := s.GetKingdomsByCountry("sri-lanka")
	if len(lkKingdoms) != 1 || lkKingdoms[0].Slug != "anuradhapura" {
		t.Errorf("unexpected kingdoms for Sri Lanka: %v", lkKingdoms)
	}

	jpKings := s.GetKingsByCountry("japan")
	if len(jpKings) != 1 || jpKings[0].Slug != "ieyasu" {
		t.Errorf("unexpected kings for Japan: %v", jpKings)
	}

	jpSites := s.GetSitesByCountry("japan")
	if len(jpSites) != 1 || jpSites[0].ID != "himeji" {
		t.Errorf("unexpected sites for Japan: %v", jpSites)
	}
}

func TestCountryNameSlugResolutionAndValidation(t *testing.T) {
	s := New()
	countries := []models.Country{
		{Name: "Ancient Egypt", Code: "EG", Slug: "egypt", Description: "Nile civilization."},
		{Name: "Persia & Iran", Code: "IR", Slug: "persia", Description: "Iranian plateau empire."},
	}
	kingdoms := []models.Kingdom{
		{Slug: "old-kingdom-egypt", Title: "Old Kingdom of Egypt", Reign: "2686–2181 BCE", Country: "Ancient Egypt"},
		{Slug: "achaemenid-empire", Title: "Achaemenid Empire", Reign: "550–330 BCE", Country: "Persia & Iran"},
	}
	kings := []models.King{
		{Slug: "khufu", Title: "Pharaoh Khufu", Kingdom: "Old Kingdom of Egypt", Country: "Ancient Egypt", Reign: "2589–2566 BCE"},
		{Slug: "cyrus", Title: "Cyrus the Great", KingdomSlug: "achaemenid-empire", Country: "Persia & Iran", Reign: "559–530 BCE"},
	}
	sites := []models.Site{
		{ID: "giza", Name: "Great Pyramid of Giza", Kingdom: "Old Kingdom of Egypt", Country: "Ancient Egypt", Coordinates: models.Coordinates{Lat: 29.9792, Lng: 31.1342}},
		{ID: "persepolis", Name: "Persepolis", KingdomSlug: "achaemenid-empire", Country: "Persia & Iran", Coordinates: models.Coordinates{Lat: 29.9352, Lng: 52.8916}},
	}

	s.populate(kings, kingdoms, sites, countries)

	if errs := s.Validate(); len(errs) > 0 {
		t.Fatalf("expected 0 validation errors, got: %v", errs)
	}

	eg, ok := s.GetCountryBySlug("egypt")
	if !ok || eg.KingdomsCount != 1 || eg.RulersCount != 1 || eg.SitesCount != 1 {
		t.Errorf("expected Egypt counts 1/1/1, got %+v", eg)
	}

	ir, ok := s.GetCountryBySlug("persia")
	if !ok || ir.KingdomsCount != 1 || ir.RulersCount != 1 || ir.SitesCount != 1 {
		t.Errorf("expected Persia counts 1/1/1, got %+v", ir)
	}
}

func TestAutoHealerRepairsCorruptedDatasets(t *testing.T) {
	countries := []models.Country{
		{Name: "Sri Lanka", Code: "LK", Slug: "sri-lanka", Center: []float64{7.8731, 80.7718}},
		{Name: "Sri Lanka", Code: "LK", Slug: "sri-lanka"}, // duplicate
	}
	kingdoms := []models.Kingdom{
		{Title: "Gampola Kingdom", Reign: "1341–1411 CE", Country: "Sri Lanka", CountrySlug: "broken-country"}, // missing slug, broken countrySlug
	}
	kings := []models.King{
		{Title: "King Bhuvanekabahu IV", Reign: "1341–1351 CE", Kingdom: "Gampola Kingdom", KingdomSlug: "unknown-kd"}, // missing slug, broken kingdomSlug
	}
	sites := []models.Site{
		{Name: "Gadaladeniya Vihara", KingdomSlug: "gampola-kingdom"}, // missing id, zero coords, alias kingdomSlug
	}

	report := &HealReport{}
	hCountries, hKingdoms, hKings, hSites := HealDatasets(countries, kingdoms, kings, sites, report)

	if report.TotalRepairs == 0 {
		t.Fatal("expected Auto-Healer to record repairs, got 0")
	}
	if len(hCountries) != 1 {
		t.Errorf("expected deduplicated 1 country, got %d", len(hCountries))
	}

	s := New()
	s.populate(hKings, hKingdoms, hSites, hCountries)

	if errs := s.Validate(); len(errs) > 0 {
		t.Fatalf("expected 0 validation errors after HealDatasets, got: %v", errs)
	}
}
