package store

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/NimuthuGanegoda/WorldHistoryArchive/internal/models"
)

// Store holds the in-memory indexed historical datasets.
type Store struct {
	mu                sync.RWMutex
	kings             []models.King
	kingdoms          []models.Kingdom
	sites             []models.Site
	countries         []models.Country
	kingsBySlug       map[string]models.King
	kingdomBySlug     map[string]models.Kingdom
	sitesByID         map[string]models.Site
	countryBySlug     map[string]models.Country
	kingsByKingdom    map[string][]models.King
	sitesByKingdom    map[string][]models.Site
	kingdomsByCountry map[string][]models.Kingdom
	kingsByCountry    map[string][]models.King
	sitesByCountry    map[string][]models.Site
}

// New creates an uninitialized Store instance.
func New() *Store {
	return &Store{
		kingsBySlug:       make(map[string]models.King),
		kingdomBySlug:     make(map[string]models.Kingdom),
		sitesByID:         make(map[string]models.Site),
		countryBySlug:     make(map[string]models.Country),
		kingsByKingdom:    make(map[string][]models.King),
		sitesByKingdom:    make(map[string][]models.Site),
		kingdomsByCountry: make(map[string][]models.Kingdom),
		kingsByCountry:    make(map[string][]models.King),
		sitesByCountry:    make(map[string][]models.Site),
	}
}

// LoadFromDir reads JSON datasets from a filesystem directory.
func (s *Store) LoadFromDir(dir string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 1. Kings
	kingsBytes, err := os.ReadFile(filepath.Join(dir, "kings.json"))
	if err != nil {
		return fmt.Errorf("reading kings.json: %w", err)
	}
	var kings []models.King
	if err := json.Unmarshal(kingsBytes, &kings); err != nil {
		return fmt.Errorf("unmarshaling kings.json: %w", err)
	}

	// 2. Kingdoms
	kingdomsBytes, err := os.ReadFile(filepath.Join(dir, "kingdoms.json"))
	if err != nil {
		return fmt.Errorf("reading kingdoms.json: %w", err)
	}
	var kingdoms []models.Kingdom
	if err := json.Unmarshal(kingdomsBytes, &kingdoms); err != nil {
		return fmt.Errorf("unmarshaling kingdoms.json: %w", err)
	}

	// 3. Sites
	sitesBytes, err := os.ReadFile(filepath.Join(dir, "sites.json"))
	if err != nil {
		return fmt.Errorf("reading sites.json: %w", err)
	}
	var sites []models.Site
	if err := json.Unmarshal(sitesBytes, &sites); err != nil {
		return fmt.Errorf("unmarshaling sites.json: %w", err)
	}

	// 4. Countries
	countriesBytes, err := os.ReadFile(filepath.Join(dir, "countries.json"))
	if err != nil {
		return fmt.Errorf("reading countries.json: %w", err)
	}
	var countries []models.Country
	if err := json.Unmarshal(countriesBytes, &countries); err != nil {
		return fmt.Errorf("unmarshaling countries.json: %w", err)
	}

	s.populate(kings, kingdoms, sites, countries)
	return nil
}

// LoadFromBytes loads datasets from raw in-memory JSON byte slices.
func (s *Store) LoadFromBytes(kingsJSON, kingdomsJSON, sitesJSON, countriesJSON []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var kings []models.King
	if err := json.Unmarshal(kingsJSON, &kings); err != nil {
		return fmt.Errorf("unmarshaling kings: %w", err)
	}

	var kingdoms []models.Kingdom
	if err := json.Unmarshal(kingdomsJSON, &kingdoms); err != nil {
		return fmt.Errorf("unmarshaling kingdoms: %w", err)
	}

	var sites []models.Site
	if err := json.Unmarshal(sitesJSON, &sites); err != nil {
		return fmt.Errorf("unmarshaling sites: %w", err)
	}

	var countries []models.Country
	if err := json.Unmarshal(countriesJSON, &countries); err != nil {
		return fmt.Errorf("unmarshaling countries: %w", err)
	}

	s.populate(kings, kingdoms, sites, countries)
	return nil
}

func Slugify(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "'", "")
	s = strings.ReplaceAll(s, "\"", "")
	s = strings.ReplaceAll(s, "/", "-")
	return s
}

func (s *Store) populate(kings []models.King, kingdoms []models.Kingdom, sites []models.Site, countries []models.Country) {
	s.kingsBySlug = make(map[string]models.King)
	s.kingdomBySlug = make(map[string]models.Kingdom)
	s.sitesByID = make(map[string]models.Site)
	s.countryBySlug = make(map[string]models.Country)
	s.kingsByKingdom = make(map[string][]models.King)
	s.sitesByKingdom = make(map[string][]models.Site)
	s.kingdomsByCountry = make(map[string][]models.Kingdom)
	s.kingsByCountry = make(map[string][]models.King)
	s.sitesByCountry = make(map[string][]models.Site)

	// Map of country name (and slug) to canonical country slug
	countryNameToSlug := make(map[string]string)
	for i := range countries {
		if countries[i].Slug == "" {
			countries[i].Slug = Slugify(countries[i].Name)
		}
		cSlug := countries[i].Slug
		countryNameToSlug[strings.ToLower(countries[i].Name)] = cSlug
		countryNameToSlug[cSlug] = cSlug
		countryNameToSlug[Slugify(countries[i].Name)] = cSlug
	}
	// Legacy alias mapping
	countryNameToSlug["ancient-egypt"] = "egypt"
	countryNameToSlug["greece"] = "ancient-greece"

	countryNameBySlug := make(map[string]string, len(countries))
	for i := range countries {
		countryNameBySlug[countries[i].Slug] = countries[i].Name
	}

	resolveCountrySlug := func(rawSlug, rawName string) string {
		if rawSlug != "" {
			if canonical, ok := countryNameToSlug[strings.ToLower(rawSlug)]; ok {
				return canonical
			}
		}
		if rawName != "" {
			if canonical, ok := countryNameToSlug[strings.ToLower(rawName)]; ok {
				return canonical
			}
			if canonical, ok := countryNameToSlug[Slugify(rawName)]; ok {
				return canonical
			}
		}
		if rawSlug != "" {
			return Slugify(rawSlug)
		}
		if rawName != "" {
			return Slugify(rawName)
		}
		return "sri-lanka"
	}

	// Map of kingdom slug/title to canonical kingdom slug and country slug for inference
	kingdomToCountry := make(map[string]string)
	kingdomAliasToSlug := make(map[string]string)
	kingdomTitleBySlug := make(map[string]string, len(kingdoms))
	for i := range kingdoms {
		if kingdoms[i].Country == "" {
			kingdoms[i].Country = "Sri Lanka"
		}
		cSlug := resolveCountrySlug(kingdoms[i].CountrySlug, kingdoms[i].Country)
		kingdoms[i].CountrySlug = cSlug
		if name, ok := countryNameBySlug[cSlug]; ok && name != "" {
			kingdoms[i].Country = name
		}
		kingdomToCountry[kingdoms[i].Slug] = cSlug
		kingdomToCountry[strings.ToLower(kingdoms[i].Title)] = cSlug
		kingdomAliasToSlug[kingdoms[i].Slug] = kingdoms[i].Slug
		kingdomAliasToSlug[strings.ToLower(kingdoms[i].Title)] = kingdoms[i].Slug
		kingdomAliasToSlug[Slugify(kingdoms[i].Title)] = kingdoms[i].Slug
		kingdomTitleBySlug[kingdoms[i].Slug] = kingdoms[i].Title
	}

	resolveKingdomSlug := func(rawSlug, rawTitle string) string {
		if rawSlug != "" {
			if canonical, ok := kingdomAliasToSlug[strings.ToLower(rawSlug)]; ok {
				return canonical
			}
		}
		if rawTitle != "" {
			if canonical, ok := kingdomAliasToSlug[strings.ToLower(rawTitle)]; ok {
				return canonical
			}
			if canonical, ok := kingdomAliasToSlug[Slugify(rawTitle)]; ok {
				return canonical
			}
		}
		if rawSlug != "" {
			return Slugify(rawSlug)
		}
		return Slugify(rawTitle)
	}

	// 1. Enrich and index Kings
	for i := range kings {
		kings[i].StartYear = ParseStartYear(kings[i].Reign)
		kings[i].KingdomSlug = resolveKingdomSlug(kings[i].KingdomSlug, kings[i].Kingdom)
		if title, ok := kingdomTitleBySlug[kings[i].KingdomSlug]; ok && title != "" {
			kings[i].Kingdom = title
		}
		if kings[i].Country == "" && kings[i].CountrySlug == "" {
			if cSlug, ok := kingdomToCountry[kings[i].KingdomSlug]; ok {
				kings[i].CountrySlug = cSlug
			} else {
				kings[i].Country = "Sri Lanka"
				kings[i].CountrySlug = "sri-lanka"
			}
		} else {
			kings[i].CountrySlug = resolveCountrySlug(kings[i].CountrySlug, kings[i].Country)
		}
		if name, ok := countryNameBySlug[kings[i].CountrySlug]; ok && name != "" {
			kings[i].Country = name
		}

		s.kingsBySlug[kings[i].Slug] = kings[i]
		if kings[i].KingdomSlug != "" {
			s.kingsByKingdom[kings[i].KingdomSlug] = append(s.kingsByKingdom[kings[i].KingdomSlug], kings[i])
		}
		if kings[i].CountrySlug != "" {
			s.kingsByCountry[kings[i].CountrySlug] = append(s.kingsByCountry[kings[i].CountrySlug], kings[i])
		}
	}
	sort.SliceStable(kings, func(i, j int) bool {
		return kings[i].StartYear < kings[j].StartYear
	})
	s.kings = kings

	// 2. Enrich and index Sites
	for i := range sites {
		sites[i].KingdomSlug = resolveKingdomSlug(sites[i].KingdomSlug, sites[i].Kingdom)
		if title, ok := kingdomTitleBySlug[sites[i].KingdomSlug]; ok && title != "" {
			sites[i].Kingdom = title
		}
		if sites[i].Country == "" && sites[i].CountrySlug == "" {
			if cSlug, ok := kingdomToCountry[sites[i].KingdomSlug]; ok {
				sites[i].CountrySlug = cSlug
			} else {
				sites[i].Country = "Sri Lanka"
				sites[i].CountrySlug = "sri-lanka"
			}
		} else {
			sites[i].CountrySlug = resolveCountrySlug(sites[i].CountrySlug, sites[i].Country)
		}
		if name, ok := countryNameBySlug[sites[i].CountrySlug]; ok && name != "" {
			sites[i].Country = name
		}

		s.sitesByID[sites[i].ID] = sites[i]
		if sites[i].KingdomSlug != "" {
			s.sitesByKingdom[sites[i].KingdomSlug] = append(s.sitesByKingdom[sites[i].KingdomSlug], sites[i])
		}
		if sites[i].CountrySlug != "" {
			s.sitesByCountry[sites[i].CountrySlug] = append(s.sitesByCountry[sites[i].CountrySlug], sites[i])
		}
	}
	s.sites = sites

	// 3. Enrich and index Kingdoms (Sub-categories)
	for i := range kingdoms {
		kingdoms[i].StartYear = ParseStartYear(kingdoms[i].Reign)
		if kingdoms[i].Country == "" {
			kingdoms[i].Country = "Sri Lanka"
		}
		kingdoms[i].CountrySlug = resolveCountrySlug(kingdoms[i].CountrySlug, kingdoms[i].Country)

		rulerList := s.kingsByKingdom[kingdoms[i].Slug]
		kingdoms[i].RulerCount = len(rulerList)
		siteList := s.sitesByKingdom[kingdoms[i].Slug]
		kingdoms[i].SiteCount = len(siteList)

		if kingdoms[i].Description == "" {
			if len(kingdoms[i].Sections) > 0 && len(kingdoms[i].Sections[0].Content) > 0 {
				kingdoms[i].Description = kingdoms[i].Sections[0].Content[0]
			} else if kingdoms[i].Biography != "" {
				kingdoms[i].Description = kingdoms[i].Biography
			}
		}
		s.kingdomBySlug[kingdoms[i].Slug] = kingdoms[i]
		s.kingdomsByCountry[kingdoms[i].CountrySlug] = append(s.kingdomsByCountry[kingdoms[i].CountrySlug], kingdoms[i])
	}
	sort.SliceStable(kingdoms, func(i, j int) bool {
		return kingdoms[i].StartYear < kingdoms[j].StartYear
	})
	s.kingdoms = kingdoms

	// 4. Enrich and index Countries (Primary Categories)
	for i := range countries {
		if countries[i].Slug == "" {
			countries[i].Slug = Slugify(countries[i].Name)
		}
		cSlug := countries[i].Slug
		countries[i].KingdomsCount = len(s.kingdomsByCountry[cSlug])
		countries[i].RulersCount = len(s.kingsByCountry[cSlug])
		countries[i].SitesCount = len(s.sitesByCountry[cSlug])
		s.countryBySlug[cSlug] = countries[i]
	}
	s.countries = countries
}

// GetKings returns all monarchs sorted chronologically.
func (s *Store) GetKings() []models.King {
	s.mu.RLock()
	defer s.mu.RUnlock()
	res := make([]models.King, len(s.kings))
	copy(res, s.kings)
	return res
}

// GetKingBySlug returns a single monarch by slug.
func (s *Store) GetKingBySlug(slug string) (models.King, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	k, exists := s.kingsBySlug[slug]
	return k, exists
}

// GetKingdoms returns all kingdoms/eras.
func (s *Store) GetKingdoms() []models.Kingdom {
	s.mu.RLock()
	defer s.mu.RUnlock()
	res := make([]models.Kingdom, len(s.kingdoms))
	copy(res, s.kingdoms)
	return res
}

// GetKingdomBySlug returns a single kingdom by slug.
func (s *Store) GetKingdomBySlug(slug string) (models.Kingdom, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	k, exists := s.kingdomBySlug[slug]
	return k, exists
}

// GetSites returns all archaeological and cultural sites.
func (s *Store) GetSites() []models.Site {
	s.mu.RLock()
	defer s.mu.RUnlock()
	res := make([]models.Site, len(s.sites))
	copy(res, s.sites)
	return res
}

// GetSiteByID returns a single site by ID.
func (s *Store) GetSiteByID(id string) (models.Site, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	site, exists := s.sitesByID[id]
	return site, exists
}

// GetCountries returns all supported countries/civilizations.
func (s *Store) GetCountries() []models.Country {
	s.mu.RLock()
	defer s.mu.RUnlock()
	res := make([]models.Country, len(s.countries))
	copy(res, s.countries)
	return res
}

// GetCountryBySlug returns a single country category by slug.
func (s *Store) GetCountryBySlug(slug string) (models.Country, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, exists := s.countryBySlug[slug]
	return c, exists
}

// GetKingdomsByCountry returns all kingdoms/eras for a specific country category.
func (s *Store) GetKingdomsByCountry(countrySlug string) []models.Kingdom {
	s.mu.RLock()
	defer s.mu.RUnlock()
	kds := s.kingdomsByCountry[countrySlug]
	res := make([]models.Kingdom, len(kds))
	copy(res, kds)
	return res
}

// GetKingsByCountry returns all monarchs for a specific country category.
func (s *Store) GetKingsByCountry(countrySlug string) []models.King {
	s.mu.RLock()
	defer s.mu.RUnlock()
	kings := s.kingsByCountry[countrySlug]
	res := make([]models.King, len(kings))
	copy(res, kings)
	return res
}

// GetSitesByCountry returns all sites for a specific country category.
func (s *Store) GetSitesByCountry(countrySlug string) []models.Site {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sites := s.sitesByCountry[countrySlug]
	res := make([]models.Site, len(sites))
	copy(res, sites)
	return res
}

// GetKingsByKingdom returns all monarchs in a kingdom sub-category.
func (s *Store) GetKingsByKingdom(kingdomSlug string) []models.King {
	s.mu.RLock()
	defer s.mu.RUnlock()
	kings := s.kingsByKingdom[kingdomSlug]
	res := make([]models.King, len(kings))
	copy(res, kings)
	return res
}

// GetSitesByKingdom returns all sites in a kingdom sub-category.
func (s *Store) GetSitesByKingdom(kingdomSlug string) []models.Site {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sites := s.sitesByKingdom[kingdomSlug]
	res := make([]models.Site, len(sites))
	copy(res, sites)
	return res
}

// GetStats returns summary statistics of the archive.
func (s *Store) GetStats() models.ArchiveStats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return models.ArchiveStats{
		TotalKings:     len(s.kings),
		TotalKingdoms:  len(s.kingdoms),
		TotalSites:     len(s.sites),
		TotalCountries: len(s.countries),
	}
}

// GetDailyKings deterministically calculates today's featured monarchs
// seeded by the date in Sri Lanka Standard Time (Asia/Colombo), matching TypeScript LCG.
func (s *Store) GetDailyKings(count int, t time.Time) []models.King {
	s.mu.RLock()
	defer s.mu.RUnlock()

	total := len(s.kings)
	if total == 0 {
		return nil
	}
	if count > total {
		count = total
	}

	loc, err := time.LoadLocation("Asia/Colombo")
	if err != nil {
		loc = time.FixedZone("SLST", 5*3600+1800) // UTC+5:30
	}
	slTime := t.In(loc)

	// Format YYYY-MM-DD
	y, m, d := slTime.Date()
	currentDayUTC := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	epoch := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	daysSinceEpoch := int(currentDayUTC.Sub(epoch).Hours() / 24)

	// Linear Congruential Generator (LCG) matching TypeScript implementation:
	seed := 12345
	nextRand := func() float64 {
		seed = (seed*9301 + 49297) % 233280
		return math.Abs(float64(seed)) / 233280.0
	}

	// Fisher-Yates shuffle on copy
	shuffled := make([]models.King, total)
	copy(shuffled, s.kings)
	mCount := total
	for mCount > 0 {
		i := int(math.Floor(nextRand() * float64(mCount)))
		mCount--
		shuffled[mCount], shuffled[i] = shuffled[i], shuffled[mCount]
	}

	startIndex := (daysSinceEpoch * count) % total
	if startIndex < 0 {
		startIndex = (startIndex + total) % total
	}

	result := make([]models.King, count)
	for i := 0; i < count; i++ {
		result[i] = shuffled[(startIndex+i)%total]
	}
	return result
}

// Search performs full-text search across all entities.
func (s *Store) Search(query string) []models.SearchResult {
	s.mu.RLock()
	defer s.mu.RUnlock()

	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}

	var results []models.SearchResult

	// 1. Search Countries (Primary Categories)
	for _, c := range s.countries {
		if strings.Contains(strings.ToLower(c.Name), q) ||
			strings.Contains(strings.ToLower(c.Slug), q) ||
			strings.Contains(strings.ToLower(c.Description), q) {
			desc := c.Description
			if len(desc) > 160 {
				desc = desc[:157] + "..."
			}
			results = append(results, models.SearchResult{
				Type:        "country",
				Title:       c.Name,
				Slug:        c.Slug,
				Subtitle:    fmt.Sprintf("Civilization / Country • %d Dynasties", c.KingdomsCount),
				Description: desc,
				URL:         "/countries/" + c.Slug,
			})
		}
	}

	// 2. Search Kingdoms (Sub-Categories)
	for _, kd := range s.kingdoms {
		if strings.Contains(strings.ToLower(kd.Title), q) ||
			strings.Contains(strings.ToLower(kd.Slug), q) ||
			strings.Contains(strings.ToLower(kd.Description), q) ||
			strings.Contains(strings.ToLower(kd.Reign), q) ||
			strings.Contains(strings.ToLower(kd.Country), q) {
			desc := kd.Description
			if len(desc) > 160 {
				desc = desc[:157] + "..."
			}
			results = append(results, models.SearchResult{
				Type:        "kingdom",
				Title:       kd.Title,
				Slug:        kd.Slug,
				Subtitle:    fmt.Sprintf("%s • %s", kd.Country, kd.Reign),
				Description: desc,
				URL:         "/kingdoms/" + kd.Slug,
			})
		}
	}

	// 3. Search Kings
	for _, k := range s.kings {
		if strings.Contains(strings.ToLower(k.Title), q) ||
			strings.Contains(strings.ToLower(k.Slug), q) ||
			strings.Contains(strings.ToLower(k.Biography), q) ||
			strings.Contains(strings.ToLower(k.Reign), q) ||
			strings.Contains(strings.ToLower(k.Country), q) {
			desc := k.Biography
			if len(desc) > 160 {
				desc = desc[:157] + "..."
			}
			results = append(results, models.SearchResult{
				Type:        "king",
				Title:       k.Title,
				Slug:        k.Slug,
				Subtitle:    fmt.Sprintf("%s • %s", k.Kingdom, k.Reign),
				Description: desc,
				URL:         "/kings/" + k.Slug,
			})
		}
	}

	// 4. Search Sites
	for _, site := range s.sites {
		if strings.Contains(strings.ToLower(site.Name), q) ||
			strings.Contains(strings.ToLower(site.ID), q) ||
			strings.Contains(strings.ToLower(site.Description), q) ||
			strings.Contains(strings.ToLower(site.History), q) ||
			strings.Contains(strings.ToLower(site.Country), q) {
			desc := site.Description
			if len(desc) > 160 {
				desc = desc[:157] + "..."
			}
			results = append(results, models.SearchResult{
				Type:        "site",
				Title:       site.Name,
				Slug:        site.ID,
				Subtitle:    fmt.Sprintf("Archaeological Site • %s (%s)", site.Kingdom, site.Country),
				Description: desc,
				URL:         "/sites/" + site.ID,
			})
		}
	}

	return results
}

// GetTimeline returns unified chronological timeline events.
func (s *Store) GetTimeline() []models.TimelineEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var entries []models.TimelineEntry

	for _, k := range s.kings {
		entries = append(entries, models.TimelineEntry{
			Year:        k.StartYear,
			Formatted:   FormatYear(k.StartYear),
			Title:       k.Title,
			Slug:        k.Slug,
			Type:        "king",
			Kingdom:     k.Kingdom,
			Country:     k.Country,
			Description: fmt.Sprintf("Reign: %s", k.Reign),
		})
	}

	for _, kd := range s.kingdoms {
		entries = append(entries, models.TimelineEntry{
			Year:        kd.StartYear,
			Formatted:   FormatYear(kd.StartYear),
			Title:       kd.Title,
			Slug:        kd.Slug,
			Type:        "kingdom",
			Kingdom:     kd.Title,
			Country:     kd.Country,
			Description: fmt.Sprintf("Dynasty established (%s)", kd.Reign),
		})
	}

	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].Year < entries[j].Year
	})

	return entries
}

// Validate verifies cross-entity referential integrity and schema consistency.
func (s *Store) Validate() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var errs []string

	for _, c := range s.countries {
		if c.Slug == "" {
			errs = append(errs, fmt.Sprintf("Country missing slug: %s", c.Name))
		}
		if c.Name == "" {
			errs = append(errs, fmt.Sprintf("Country missing name: slug=%s", c.Slug))
		}
	}

	for _, kd := range s.kingdoms {
		if kd.Slug == "" {
			errs = append(errs, fmt.Sprintf("Kingdom missing slug: %s", kd.Title))
		}
		if len(s.countries) > 0 {
			if _, ok := s.countryBySlug[kd.CountrySlug]; !ok {
				errs = append(errs, fmt.Sprintf("Kingdom %s references unknown countrySlug: %s", kd.Slug, kd.CountrySlug))
			}
		}
	}

	for _, k := range s.kings {
		if k.Slug == "" {
			errs = append(errs, fmt.Sprintf("King missing slug: %s", k.Title))
		}
		if k.Title == "" {
			errs = append(errs, fmt.Sprintf("King missing title: slug=%s", k.Slug))
		}
		if len(s.kingdoms) > 0 {
			if _, ok := s.kingdomBySlug[k.KingdomSlug]; !ok {
				errs = append(errs, fmt.Sprintf("King %s references unknown kingdomSlug: %s", k.Slug, k.KingdomSlug))
			}
		}
		if len(s.countries) > 0 {
			if _, ok := s.countryBySlug[k.CountrySlug]; !ok {
				errs = append(errs, fmt.Sprintf("King %s references unknown countrySlug: %s", k.Slug, k.CountrySlug))
			}
		}
	}

	for _, site := range s.sites {
		if site.ID == "" {
			errs = append(errs, fmt.Sprintf("Site missing id: %s", site.Name))
		}
		if site.Coordinates.Lat == 0 && site.Coordinates.Lng == 0 {
			errs = append(errs, fmt.Sprintf("Site missing coordinates: %s", site.Name))
		}
		if len(s.kingdoms) > 0 {
			if _, ok := s.kingdomBySlug[site.KingdomSlug]; !ok {
				errs = append(errs, fmt.Sprintf("Site %s references unknown kingdomSlug: %s", site.ID, site.KingdomSlug))
			}
		}
		if len(s.countries) > 0 {
			if _, ok := s.countryBySlug[site.CountrySlug]; !ok {
				errs = append(errs, fmt.Sprintf("Site %s references unknown countrySlug: %s", site.ID, site.CountrySlug))
			}
		}
	}

	return errs
}
