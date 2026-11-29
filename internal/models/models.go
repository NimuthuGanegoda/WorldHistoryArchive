package models

// InfoBox represents a key highlighted fact or metadata box.
type InfoBox struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// MediaVideo represents an embedded documentary, historical film, or YouTube lecture.
type MediaVideo struct {
	Title       string `json:"title"`
	Category    string `json:"category"`              // e.g. "Historical Feature Film", "Archaeological Documentary", "3D Reconstruction"
	Year        string `json:"year,omitempty"`        // e.g. "2008", "1979", "2018"
	Director    string `json:"director,omitempty"`    // e.g. "Jayantha Chandrasiri", "Lester James Peries", "Ridley Scott"
	Description string `json:"description,omitempty"` // Historical context & portrayal notes
	YouTubeID   string `json:"youtubeId,omitempty"`   // Optional direct 11-char YouTube video ID
	EmbedQuery  string `json:"embedQuery,omitempty"`  // Search/playlist query for embedded YouTube player
	WatchURL    string `json:"watchUrl,omitempty"`    // Direct link to watch/search on YouTube
}

// Section represents a structured section in a biography or kingdom description.
type Section struct {
	Heading   string    `json:"heading"`
	Content   []string  `json:"content"`
	InfoBoxes []InfoBox `json:"infoBoxes,omitempty"`
}

// King represents a monarch, ruler, or regent in the historical archive.
type King struct {
	Slug                     string    `json:"slug"`
	Title                    string    `json:"title"`
	Reign                    string    `json:"reign"`
	Kingdom                  string    `json:"kingdom"`
	KingdomSlug              string    `json:"kingdomSlug,omitempty"`
	Country                  string    `json:"country,omitempty"`
	CountrySlug              string    `json:"countrySlug,omitempty"`
	Biography                string    `json:"biography"`
	Sections                 []Section `json:"sections,omitempty"`
	InternationalConnections string       `json:"internationalConnections,omitempty"`
	PrimarySources           []string     `json:"primarySources,omitempty"`
	Filmography              []MediaVideo `json:"filmography,omitempty"`
	StartYear                int          `json:"startYear,omitempty"`
}

// Kingdom represents a historical dynasty, realm, or kingdom (Sub-Category).
type Kingdom struct {
	Slug           string       `json:"slug"`
	Title          string       `json:"title"`
	Reign          string       `json:"reign"`
	Country        string       `json:"country,omitempty"`
	CountrySlug    string       `json:"countrySlug,omitempty"`
	Capital        string       `json:"capital,omitempty"`
	StartYear      int          `json:"startYear,omitempty"`
	RulerCount     int          `json:"rulerCount,omitempty"`
	SiteCount      int          `json:"siteCount,omitempty"`
	Description    string       `json:"description,omitempty"`
	Biography      string       `json:"biography,omitempty"`
	Sections       []Section    `json:"sections,omitempty"`
	PrimarySources []string     `json:"primarySources,omitempty"`
	Filmography    []MediaVideo `json:"filmography,omitempty"`
}

// Coordinates represents geographic latitude and longitude.
type Coordinates struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// Site represents an archaeological site, monument, stupa, or historical landmark.
type Site struct {
	ID                      string      `json:"id"`
	Name                    string      `json:"name"`
	Kingdom                 string      `json:"kingdom"`
	KingdomSlug             string      `json:"kingdomSlug,omitempty"`
	Period                  string      `json:"period,omitempty"`
	Type                    string      `json:"type"`
	BuiltBy                 string      `json:"builtBy,omitempty"`
	BuiltByKingID           string      `json:"builtByKingId,omitempty"`
	Constructed             string      `json:"constructed,omitempty"`
	Description             string      `json:"description"`
	History                 string      `json:"history,omitempty"`
	Construction            string      `json:"construction,omitempty"`
	Architecture            string      `json:"architecture,omitempty"`
	Significance            string      `json:"significance,omitempty"`
	CurrentStatus           string      `json:"currentStatus,omitempty"`
	Dimensions              string      `json:"dimensions,omitempty"`
	Materials               string      `json:"materials,omitempty"`
	Epigraphy               string      `json:"epigraphy,omitempty"`
	PrimarySources          []string     `json:"primarySources,omitempty"`
	Filmography             []MediaVideo `json:"filmography,omitempty"`
	Sections                []Section    `json:"sections,omitempty"`
	GoogleMapsURL           string      `json:"googleMapsUrl,omitempty"`
	Media                   []string    `json:"media,omitempty"`
	Coordinates             Coordinates `json:"coordinates"`
	Country                 string      `json:"country,omitempty"`
	CountrySlug             string      `json:"countrySlug,omitempty"`
	// World Wonder Chronicle Attributes
	IsWorldWonder           bool        `json:"isWorldWonder,omitempty"`
	WonderCategory          string      `json:"wonderCategory,omitempty"`          // e.g. "Ancient 7 Wonders", "New 7 Wonders", "Eighth Wonder / Medieval Wonder", "New7Wonders Finalist"
	WonderDesignationYear   string      `json:"wonderDesignationYear,omitempty"`   // e.g. "c. 225 BC (Antipater of Sidon List)" or "July 7, 2007 (New7Wonders Official Declaration)"
	WonderStatus            string      `json:"wonderStatus,omitempty"`            // e.g. "Standing (Honorary Wonder)", "Standing", "Destroyed by Earthquake (1323 AD)", "Destroyed in 226 BC"
	WonderReplacedYear      string      `json:"wonderReplacedYear,omitempty"`      // e.g. "July 7, 2007 (Succeeded by New 7 Wonders Modern Registry)"
	WonderReplacedBy        string      `json:"wonderReplacedBy,omitempty"`        // e.g. "New 7 Wonders Global Foundation Campaign (100M+ international votes)"
	WonderHistoricalContext string      `json:"wonderHistoricalContext,omitempty"` // Complete authoritative history of its wonder status, destruction or modern replacement
}

// Region represents a sub-geographic province or zone within a civilization.
type Region struct {
	Name       string    `json:"name"`
	Center     []float64 `json:"center,omitempty"`
	MajorSites []string  `json:"major_sites,omitempty"`
}

// Country represents a primary Civilization / Country category.
type Country struct {
	Slug          string      `json:"slug"`
	Name          string      `json:"name"`
	Code          string      `json:"code"`
	Center        []float64   `json:"center,omitempty"`
	Bounds        [][]float64 `json:"bounds,omitempty"`
	Zoom          int         `json:"zoom,omitempty"`
	Description   string      `json:"description,omitempty"`
	Regions       []Region    `json:"regions,omitempty"`
	KingdomsCount int         `json:"kingdomsCount,omitempty"`
	RulersCount   int         `json:"rulersCount,omitempty"`
	SitesCount    int         `json:"sitesCount,omitempty"`
}

// SearchResult represents a unified search hit across entities.
type SearchResult struct {
	Type        string `json:"type"` // "country", "kingdom", "king", "site"
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	Subtitle    string `json:"subtitle"`
	Description string `json:"description"`
	URL         string `json:"url"`
}

// TimelineEntry represents a unified chronological milestone.
type TimelineEntry struct {
	Year        int    `json:"year"`
	Formatted   string `json:"formatted"`
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	Type        string `json:"type"` // "country", "kingdom", "king", "site"
	Kingdom     string `json:"kingdom"`
	Country     string `json:"country,omitempty"`
	Description string `json:"description"`
}

// ArchiveStats provides summary analytics of the historical dataset.
type ArchiveStats struct {
	TotalKings     int `json:"totalKings"`
	TotalKingdoms  int `json:"totalKingdoms"`
	TotalSites     int `json:"totalSites"`
	TotalCountries int `json:"totalCountries"`
}
