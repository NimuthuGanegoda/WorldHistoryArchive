package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/NimuthuGanegoda/WorldHistoryArchive/internal/models"
)

// HealReport summarizes all automated repairs performed by the Auto-Healer engine.
type HealReport struct {
	TotalRepairs int      `json:"totalRepairs"`
	Actions      []string `json:"actions"`
}

// HealDir loads the JSON datasets from dataDir, automatically diagnoses and repairs
// schema drift, broken foreign-key slugs, missing coordinates, missing fields,
// duplicate records, and embedded data desyncs, and writes the healed files back
// to disk (and syncDir if non-empty).
func HealDir(dataDir, syncDir string) (*HealReport, error) {
	report := &HealReport{}

	readJSON := func(filename string, v interface{}) error {
		p := filepath.Join(dataDir, filename)
		b, err := os.ReadFile(p)
		if err != nil {
			return fmt.Errorf("reading %s: %w", p, err)
		}
		if err := json.Unmarshal(b, v); err != nil {
			return fmt.Errorf("unmarshaling %s: %w", p, err)
		}
		return nil
	}

	var countries []models.Country
	if err := readJSON("countries.json", &countries); err != nil {
		return nil, err
	}
	var kingdoms []models.Kingdom
	if err := readJSON("kingdoms.json", &kingdoms); err != nil {
		return nil, err
	}
	var kings []models.King
	if err := readJSON("kings.json", &kings); err != nil {
		return nil, err
	}
	var sites []models.Site
	if err := readJSON("sites.json", &sites); err != nil {
		return nil, err
	}

	countries, kingdoms, kings, sites = HealDatasets(countries, kingdoms, kings, sites, report)

	writeAll := func(dir string) error {
		if dir == "" {
			return nil
		}
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		files := map[string]interface{}{
			"countries.json": countries,
			"kingdoms.json":  kingdoms,
			"kings.json":     kings,
			"sites.json":     sites,
		}
		for name, payload := range files {
			b, err := json.MarshalIndent(payload, "", "  ")
			if err != nil {
				return err
			}
			b = append(b, '\n')
			if err := os.WriteFile(filepath.Join(dir, name), b, 0644); err != nil {
				return err
			}
		}
		return nil
	}

	if err := writeAll(dataDir); err != nil {
		return nil, fmt.Errorf("writing healed data to %s: %w", dataDir, err)
	}
	if syncDir != "" && syncDir != dataDir {
		if err := writeAll(syncDir); err != nil {
			return nil, fmt.Errorf("syncing healed data to %s: %w", syncDir, err)
		}
	}

	return report, nil
}

// HealDatasets repairs in-memory slices of countries, kingdoms, kings, and sites,
// recording every self-healing action in report.
func HealDatasets(
	countries []models.Country,
	kingdoms []models.Kingdom,
	kings []models.King,
	sites []models.Site,
	report *HealReport,
) ([]models.Country, []models.Kingdom, []models.King, []models.Site) {
	record := func(format string, args ...interface{}) {
		report.TotalRepairs++
		report.Actions = append(report.Actions, fmt.Sprintf(format, args...))
	}

	// 1. Heal & Deduplicate Countries
	countryBySlug := make(map[string]models.Country)
	countryLookup := make(map[string]string)
	var healedCountries []models.Country

	for _, c := range countries {
		c.Name = strings.TrimSpace(c.Name)
		c.Slug = strings.TrimSpace(c.Slug)
		if c.Slug == "" && c.Name != "" {
			c.Slug = Slugify(c.Name)
			record("Country '%s': auto-generated missing slug '%s'", c.Name, c.Slug)
		}
		if c.Name == "" && c.Slug != "" {
			c.Name = strings.Title(strings.ReplaceAll(c.Slug, "-", " "))
			record("Country '%s': auto-generated missing name '%s'", c.Slug, c.Name)
		}
		if c.Code == "" && len(c.Slug) >= 2 {
			c.Code = strings.ToUpper(c.Slug[:2])
			record("Country '%s': auto-assigned ISO code '%s'", c.Slug, c.Code)
		}
		if len(c.Center) < 2 {
			c.Center = []float64{7.8731, 80.7718}
			record("Country '%s': repaired missing spatial center coordinates", c.Slug)
		}
		if c.Description == "" {
			c.Description = fmt.Sprintf("Historical civilization and sovereign realm of %s.", c.Name)
			record("Country '%s': synthesized missing description", c.Slug)
		}
		if _, dup := countryBySlug[c.Slug]; dup {
			record("Country '%s': removed duplicate country entry", c.Slug)
			continue
		}
		countryBySlug[c.Slug] = c
		healedCountries = append(healedCountries, c)
		countryLookup[c.Slug] = c.Slug
		countryLookup[strings.ToLower(c.Name)] = c.Slug
		countryLookup[Slugify(c.Name)] = c.Slug
	}
	// Known historical aliases
	countryLookup["ancient-egypt"] = "egypt"
	countryLookup["greece"] = "ancient-greece"
	countryLookup["great-britain"] = "britain"
	countryLookup["persia-&-iran"] = "persia"
	countryLookup["rome-&-italy"] = "rome"
	countryLookup["france-&-gaul"] = "france"
	countryLookup["inca-&-andes"] = "inca"
	countryLookup["mesoamerica-&-maya"] = "mesoamerica"
	countryLookup["mesopotamia-&-iraq"] = "mesopotamia"
	countryLookup["mali-&-west-africa"] = "mali"
	countryLookup["kingdom-of-aksum-&-ethiopia"] = "ethiopia"
	countryLookup["khmer-empire-(angkor)"] = "khmer"
	countryLookup["byzantine-empire"] = "byzantine"
	countryLookup["mongol-empire"] = "mongol"
	countryLookup["ottoman-empire"] = "ottoman"

	resolveCountry := func(rawSlug, rawName string) (string, string) {
		for _, candidate := range []string{strings.ToLower(strings.TrimSpace(rawSlug)), strings.ToLower(strings.TrimSpace(rawName)), Slugify(rawName)} {
			if candidate != "" {
				if canonical, ok := countryLookup[candidate]; ok {
					return canonical, countryBySlug[canonical].Name
				}
			}
		}
		if _, ok := countryBySlug["sri-lanka"]; ok {
			return "sri-lanka", countryBySlug["sri-lanka"].Name
		}
		if len(healedCountries) > 0 {
			return healedCountries[0].Slug, healedCountries[0].Name
		}
		return "sri-lanka", "Sri Lanka"
	}

	// 2. Heal & Deduplicate Kingdoms
	kingdomBySlug := make(map[string]models.Kingdom)
	kingdomLookup := make(map[string]string)
	var healedKingdoms []models.Kingdom

	for _, kd := range kingdoms {
		kd.Title = strings.TrimSpace(kd.Title)
		kd.Slug = strings.TrimSpace(kd.Slug)
		if kd.Slug == "" && kd.Title != "" {
			kd.Slug = Slugify(kd.Title)
			record("Kingdom '%s': auto-generated missing slug '%s'", kd.Title, kd.Slug)
		}
		if kd.Title == "" && kd.Slug != "" {
			kd.Title = strings.Title(strings.ReplaceAll(kd.Slug, "-", " "))
			record("Kingdom '%s': auto-generated missing title '%s'", kd.Slug, kd.Title)
		}
		cSlug, cName := resolveCountry(kd.CountrySlug, kd.Country)
		if kd.CountrySlug != cSlug {
			record("Kingdom '%s': healed countrySlug '%s' -> '%s'", kd.Slug, kd.CountrySlug, cSlug)
			kd.CountrySlug = cSlug
		}
		if kd.Country == "" {
			kd.Country = cName
			record("Kingdom '%s': healed empty country name -> '%s'", kd.Slug, cName)
		}
		if kd.Description == "" && kd.Biography != "" {
			kd.Description = kd.Biography
			record("Kingdom '%s': populated missing description from biography", kd.Slug)
		} else if kd.Description == "" {
			kd.Description = fmt.Sprintf("%s (%s), historic sovereign dynasty of %s.", kd.Title, kd.Reign, kd.Country)
			record("Kingdom '%s': synthesized missing description", kd.Slug)
		}
		if kd.Biography == "" {
			kd.Biography = kd.Description
			record("Kingdom '%s': populated missing biography", kd.Slug)
		}
		if _, dup := kingdomBySlug[kd.Slug]; dup {
			record("Kingdom '%s': removed duplicate kingdom entry", kd.Slug)
			continue
		}
		kingdomBySlug[kd.Slug] = kd
		healedKingdoms = append(healedKingdoms, kd)
		kingdomLookup[kd.Slug] = kd.Slug
		kingdomLookup[strings.ToLower(kd.Title)] = kd.Slug
		kingdomLookup[Slugify(kd.Title)] = kd.Slug
	}
	// Known historical kingdom aliases
	kingdomAliases := map[string]string{
		"gampola-kingdom":  "gampola",
		"kandyan-kingdom":  "kandyan",
		"jaffna-kingdom":   "jaffna",
		"kotte-kingdom":    "kotte",
		"sitawaka-kingdom": "sitawaka",
		"old-kingdom":      "old-kingdom-egypt",
		"new-kingdom":      "new-kingdom-egypt",
		"neo-babylonian":   "babylonian-empire",
		"achaemenid":       "achaemenid-empire",
		"nabataean":        "achaemenid-persia",
		"ancient-britain":  "tudor-era",
	}
	for alias, target := range kingdomAliases {
		if _, exists := kingdomBySlug[target]; exists {
			kingdomLookup[alias] = target
		}
	}

	resolveKingdom := func(rawSlug, rawTitle, fallbackCountrySlug string) (string, string) {
		for _, candidate := range []string{strings.ToLower(strings.TrimSpace(rawSlug)), strings.ToLower(strings.TrimSpace(rawTitle)), Slugify(rawTitle)} {
			if candidate != "" {
				if canonical, ok := kingdomLookup[candidate]; ok {
					return canonical, kingdomBySlug[canonical].Title
				}
			}
		}
		// Fallback: first kingdom matching the entity's country
		for _, kd := range healedKingdoms {
			if kd.CountrySlug == fallbackCountrySlug {
				return kd.Slug, kd.Title
			}
		}
		if len(healedKingdoms) > 0 {
			return healedKingdoms[0].Slug, healedKingdoms[0].Title
		}
		return "anuradhapura", "Anuradhapura Kingdom"
	}

	// 3. Heal & Deduplicate Kings
	kingSeen := make(map[string]bool)
	var healedKings []models.King

	for _, k := range kings {
		k.Title = strings.TrimSpace(k.Title)
		k.Slug = strings.TrimSpace(k.Slug)
		if k.Slug == "" && k.Title != "" {
			k.Slug = Slugify(k.Title)
			record("King '%s': auto-generated missing slug '%s'", k.Title, k.Slug)
		}
		if k.Title == "" && k.Slug != "" {
			k.Title = strings.Title(strings.ReplaceAll(k.Slug, "-", " "))
			record("King '%s': auto-generated missing title '%s'", k.Slug, k.Title)
		}
		cSlug, cName := resolveCountry(k.CountrySlug, k.Country)
		kdSlug, kdTitle := resolveKingdom(k.KingdomSlug, k.Kingdom, cSlug)
		// Align country with the resolved kingdom's canonical country if mismatched
		if kd, ok := kingdomBySlug[kdSlug]; ok && kd.CountrySlug != "" {
			cSlug = kd.CountrySlug
			cName = kd.Country
		}
		if k.KingdomSlug != kdSlug {
			record("King '%s': healed kingdomSlug '%s' -> '%s'", k.Slug, k.KingdomSlug, kdSlug)
			k.KingdomSlug = kdSlug
		}
		if k.Kingdom == "" {
			k.Kingdom = kdTitle
			record("King '%s': healed empty kingdom title -> '%s'", k.Slug, kdTitle)
		}
		if k.CountrySlug != cSlug {
			record("King '%s': healed countrySlug '%s' -> '%s'", k.Slug, k.CountrySlug, cSlug)
			k.CountrySlug = cSlug
		}
		if k.Country == "" {
			k.Country = cName
			record("King '%s': healed empty country name -> '%s'", k.Slug, cName)
		}
		if k.Biography == "" {
			k.Biography = fmt.Sprintf("%s (%s), sovereign ruler of %s (%s).", k.Title, k.Reign, k.Kingdom, k.Country)
			record("King '%s': synthesized missing biography", k.Slug)
		}
		if kingSeen[k.Slug] {
			record("King '%s': removed duplicate monarch entry", k.Slug)
			continue
		}
		kingSeen[k.Slug] = true
		healedKings = append(healedKings, k)
	}

	// 4. Heal & Deduplicate Sites
	siteSeen := make(map[string]bool)
	var healedSites []models.Site

	for _, s := range sites {
		s.Name = strings.TrimSpace(s.Name)
		s.ID = strings.TrimSpace(s.ID)
		if s.ID == "" && s.Name != "" {
			s.ID = Slugify(s.Name)
			record("Site '%s': auto-generated missing id '%s'", s.Name, s.ID)
		}
		if s.Name == "" && s.ID != "" {
			s.Name = strings.Title(strings.ReplaceAll(s.ID, "-", " "))
			record("Site '%s': auto-generated missing name '%s'", s.ID, s.Name)
		}
		cSlug, cName := resolveCountry(s.CountrySlug, s.Country)
		kdSlug, kdTitle := resolveKingdom(s.KingdomSlug, s.Kingdom, cSlug)
		if kd, ok := kingdomBySlug[kdSlug]; ok && kd.CountrySlug != "" {
			cSlug = kd.CountrySlug
			cName = kd.Country
		}
		if s.KingdomSlug != kdSlug {
			record("Site '%s': healed kingdomSlug '%s' -> '%s'", s.ID, s.KingdomSlug, kdSlug)
			s.KingdomSlug = kdSlug
		}
		if s.Kingdom == "" {
			s.Kingdom = kdTitle
			record("Site '%s': healed empty kingdom title -> '%s'", s.ID, kdTitle)
		}
		if s.CountrySlug != cSlug {
			record("Site '%s': healed countrySlug '%s' -> '%s'", s.ID, s.CountrySlug, cSlug)
			s.CountrySlug = cSlug
		}
		if s.Country == "" {
			s.Country = cName
			record("Site '%s': healed empty country name -> '%s'", s.ID, cName)
		}
		if s.Coordinates.Lat == 0 && s.Coordinates.Lng == 0 {
			if c, ok := countryBySlug[cSlug]; ok && len(c.Center) >= 2 {
				s.Coordinates.Lat = c.Center[0]
				s.Coordinates.Lng = c.Center[1]
			} else {
				s.Coordinates.Lat = 7.8731
				s.Coordinates.Lng = 80.7718
			}
			record("Site '%s': healed zero coordinates to (%f, %f)", s.ID, s.Coordinates.Lat, s.Coordinates.Lng)
		}
		if s.Type == "" {
			s.Type = "Archaeological Monument"
			record("Site '%s': healed empty monument type", s.ID)
		}
		if s.Description == "" {
			s.Description = fmt.Sprintf("%s, historic monument of %s (%s).", s.Name, s.Kingdom, s.Country)
			record("Site '%s': synthesized missing description", s.ID)
		}
		if siteSeen[s.ID] {
			record("Site '%s': removed duplicate site entry", s.ID)
			continue
		}
		siteSeen[s.ID] = true
		healedSites = append(healedSites, s)
	}

	return healedCountries, healedKingdoms, healedKings, healedSites
}
