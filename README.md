# 🏛️ World History Archive (Go 1.22 SSG & WebGL 3D Edition)

[![Deploy Go SSG to GitHub Pages](https://github.com/NimuthuGanegoda/WorldHistoryArchive/actions/workflows/deploy.yml/badge.svg)](https://github.com/NimuthuGanegoda/WorldHistoryArchive/actions/workflows/deploy.yml)
![Status](https://img.shields.io/badge/Status-Operational-success?style=flat-square)
![Stack](https://img.shields.io/badge/Stack-Go_1.22_%7C_Three.js_3D_%7C_Leaflet_4K-00ADD8?style=flat-square&logo=go)
![Archive](https://img.shields.io/badge/Records-19_Civilizations_%7C_82_Eras_%7C_286_Rulers_%7C_102_Sites-FFD700?style=flat-square)
![License](https://img.shields.io/badge/License-Open_Historical_Archive-amber?style=flat-square)

**World History Archive** is a monograph-grade historical knowledge platform, spatial cartography engine, and command-line research suite engineered in **100% pure Go (Golang)**. Designed with an Apple VisionOS / Pro Keynote interface, an in-memory relational index, sub-millisecond REST APIs, a Three.js 3D planetary globe, 4K satellite cartography, embedded historical cinema/documentary players, and deterministic Static Site Generation (SSG), it preserves and visualizes human civilization across **498 pre-rendered static pages**.

🌐 **Live Production Deployment:** [**`https://nimuthuganegoda.github.io/WorldHistoryArchive/`**](https://nimuthuganegoda.github.io/WorldHistoryArchive/)

---

## 📊 Archive Scale & 4-Tier Knowledge Graph

Every record in the archive is cross-indexed across a strict four-tier ontological hierarchy and validated for 100% referential integrity via `./wha validate`:

| Tier | Entity Category | Total Records | Scope & Scholarly Depth |
| :--- | :--- | :---: | :--- |
| **Tier 1** | 🌍 **World Civilizations** (`countries.json`) | **19** | Primary civilizational spheres with bounding boxes, orbital coordinates, and dynastic matrices. |
| **Tier 2** | 🏰 **Dynasties & Colonial Eras** (`kingdoms.json`) | **82** | Ancient kingdoms, imperial dynasties, and foreign/colonial administrations (avg. ~4,050 chars/entry + primary sources). |
| **Tier 3** | 👑 **Monarchs, Governors & Heroes** (`kings.json`) | **286** | Emperors, pharaohs, shoguns, colonial governors, and liberation leaders (avg. ~3,630 chars/entry + multi-section dossiers). |
| **Tier 4** | 📍 **Monuments, Forts & Demolished Sites** (`sites.json`) | **102** | Stupas, temples, palaces, Vauban star fortresses, demolished heritage sites, and **18 World Wonders** with technical dimensions, petrography, and epigraphy. |

---

## 🌟 Signature Capabilities

*   **⚡ Zero-Dependency Pure Go Engine (`wha`)**: Built entirely on the Go 1.22 standard library (`net/http`, `html/template`, `embed`, `encoding/json`). Compiles the entire 498-page static distribution and JSON API suite in **~350 milliseconds**.
*   **🌍 Dual-Mode 3D Google Earth Orbit & 2D 4K Satellite Atlas**:
    *   **3D Planetary Globe**: Three.js WebGL sphere with NASA Blue Marble textures, anisotropic filtering, rotating atmospheric cloud layer, ancient trade route arcs, and cinematic *Fly-To* horizon controls.
    *   **2D Spatial Cartography**: High-resolution Esri World Imagery 4K Satellite, Street, and Dark layers with zero watermarks, sliding place drawers, and instant filtering by civilization or World Wonder status.
*   **📚 Monograph-Grade Primary Sources & Epigraphy**: Every dynasty, ruler, and monument cites primary historical chronicles (*Mahāvamsa, Cūlavamsa, Epigraphia Zeylanica, Rājavaliya, VOC Overgekomen Brieven, British CO 54 Dispatches, Tiruvalangadu Copper Plates, Behistun Inscription, Shiji, Res Gestae*) alongside structural dimensions and masonry petrography.
*   **🎬 Embedded Cinema, Historical Feature Films & Documentaries**: Privacy-enhanced embedded YouTube players (`youtube-nocookie.com`) on every dynasty, ruler, and monument profile—featuring classic Sri Lankan historical cinema (*Aba, Maharaja Gemunu, Aloko Udapadi, Mahindagamanaya, Sri Daladagamanaya, Siri Parakum, Vijayaba Kollaya, Veera Puran Appu*) and 4K archaeological documentaries.
*   **🇱🇰 Complete Sri Lankan Sovereign, Colonial & Demolished Heritage Chronicle**:
    *   Covers all **16 indigenous kingdoms** (*Tambapanni* to *Kandy*) plus the **4 foreign/colonial epochs**: *Chola Occupation of Rajarata (993–1070 CE)*, *Portuguese Ceilão (1505–1658 CE)*, *Dutch VOC Governorate (1640–1796 CE)*, and *British Ceylon (1796–1948 CE)*.
    *   Documents coastal star-bastion forts (*Galle, Jaffna, Fort Fredrick, Matara Star Fort, Batticaloa, Mannar, Kalpitiya, Colombo*) as well as **10 major demolished monuments & fortresses** (*Ancient Koneswaram Temple of a Thousand Pillars, Tenavaram Kovil at Dondra, Munneswaram, Nallur Palace, Sitawaka Palace & Berendi Kovil, Kotte Ramparts, Colombo VOC Kasteel Walls, Negombo Fort, Kalutara Gangatilaka/Fort, and Hanwella Star Fort*).
*   **🔍 Instant Command Palette (`⌘K` / `Ctrl+K`)**: Client-side in-memory Spotlight search indexing all 19 civilizations, 82 eras, 286 rulers, and 102 sites with category pills.
*   **🛡️ Autonomous 3-Layer Auto-Healer (`./wha heal` + Client Runtime + CI/CD)**:
    *   **Layer 1 (Backend Dataset & SSG Auto-Healer)**: `./wha heal` automatically diagnoses and repairs missing/broken `countrySlug` and `kingdomSlug` foreign keys, synthesizes missing slugs/IDs/descriptions, heals `(0,0)` spatial coordinates, removes duplicate entries, and synchronizes `data/` with `cmd/wha/data/`.
    *   **Layer 2 (Browser Client Self-Healing Guardian)**: Embedded runtime supervisor in `layout.html`, `home.html`, and `map.html` that auto-heals legacy URL aliases, rewrites GitHub Pages subpath links, fails over from static `.json` endpoints to live `/api/*` or `sessionStorage` cache (`window.WHA_HEAL_FETCH`), generates a procedural 3D Earth canvas texture if external satellite textures are unreachable, and switches 2D map tiles on tile error.
    *   **Layer 3 (CI/CD Self-Healing Pipeline)**: `.github/workflows/deploy.yml` runs `./wha heal` prior to every static build and automatically commits any healed dataset repairs back to `main`.
*   **📅 Deterministic SLST Daily Spotlight**: Daily rotating showcase of 6 featured monarchs seeded deterministically by Sri Lanka Standard Time (`Asia/Colombo`, UTC+5:30).

---

## 🌍 Covered World Civilizations (19)

| Code | Civilization | Eras | Rulers | Sites | Highlights |
| :---: | :--- | :---: | :---: | :---: | :--- |
| `LK` | **Sri Lanka** | 20 | 202 | 49 | Anuradhapura, Polonnaruwa, Sigiriya, Kandy, Chola, Portuguese, Dutch VOC & British Forts, Demolished Temples |
| `EG` | **Ancient Egypt** | 7 | 13 | 4 | Old, Middle & New Kingdoms, Ptolemaic Dynasty, Giza Pyramids, Karnak, Abu Simbel, Pharos Lighthouse |
| `IT` | **Rome & Italy** | 5 | 8 | 4 | Roman Republic, Julio-Claudian, Flavian & Nerva-Antonine Dynasties, Colosseum, Pantheon, Pompeii |
| `JP` | **Japan** | 8 | 9 | 3 | Asuka-Nara, Heian, Kamakura, Muromachi-Sengoku & Edo Tokugawa Shogunate, Himeji Castle, Todai-ji, Kinkaku-ji |
| `IN` | **India** | 5 | 8 | 5 | Maurya, Gupta, Imperial Chola, Vijayanagara & Mughal Empires, Sanchi, Brihadisvara, Hampi, Taj Mahal |
| `CN` | **China** | 5 | 6 | 4 | Qin, Han, Tang, Song & Ming Dynasties, Great Wall of China, Terracotta Army, Forbidden City, Mogao Caves |
| `GRC` | **Ancient Greece** | 4 | 5 | 5 | Classical Athens, Sparta & Macedonian Empire, Parthenon, Delphi, Statue of Zeus, Colossus of Rhodes |
| `IR` | **Persia & Iran** | 4 | 5 | 3 | Achaemenid, Sasanian & Safavid Empires, Persepolis, Mausoleum at Halicarnassus, Petra |
| `BYZ` | **Byzantine Empire** | 3 | 3 | 2 | Eastern Roman, Justinianic & Macedonian Dynasties, Hagia Sophia, Basilica Cistern |
| `IQ` | **Mesopotamia & Iraq** | 3 | 4 | 3 | Sumer-Akkad, Old/Neo-Babylonian & Neo-Assyrian Empires, Ziggurat of Ur, Ishtar Gate, Hanging Gardens |
| `MX` | **Mesoamerica & Maya** | 3 | 4 | 4 | Classic Maya & Aztec Triple Alliance, Chichen Itza, Tikal, Teotihuacan |
| `GB` | **Great Britain** | 3 | 4 | 2 | Norman-Plantagenet & Tudor Dynasties, Stonehenge, Tower of London |
| `FR` | **France & Gaul** | 3 | 3 | 2 | Carolingian & Bourbon Dynasties, Mont-Saint-Michel, Palace of Versailles |
| `ET` | **Aksum & Ethiopia** | 3 | 3 | 2 | Kingdom of Aksum & Zagwe-Solomonic Dynasties, Obelisk of Aksum, Rock-Hewn Churches of Lalibela |
| `PE` | **Inca & Andes** | 2 | 3 | 2 | Tawantinsuyu Inca Empire, Machu Picchu, Sacsayhuamán |
| `KHM` | **Khmer Empire (Angkor)** | 1 | 2 | 2 | Angkorian Khmer Realm, Angkor Wat, Bayon Temple |
| `ML` | **Mali & West Africa** | 1 | 2 | 3 | Mali Empire (Manden Kurufaba), Timbuktu Sankore University, Great Mosque of Djenné |
| `MNG` | **Mongol Empire** | 1 | 2 | 1 | Mongol World Empire & Yuan Dynasty, Erdene Zuu Monastery (Karakorum) |
| `OTT` | **Ottoman Empire** | 1 | 2 | 2 | Classical Ottoman Sultanate, Topkapi Palace, Sultan Ahmed (Blue) Mosque |

---

## 🗂️ Repository Architecture

```text
WorldHistoryArchive/
├── cmd/wha/
│   ├── main.go                 # Unified CLI entrypoint (serve, build, validate, search, spotlight, export-md, stats)
│   └── data/                   # Embedded JSON dataset copy for standalone single-binary compilation
├── data/
│   ├── countries.json          # 19 Primary Civilizations with spatial bounds & centers
│   ├── kingdoms.json           # 82 Dynasties, Sovereign Realms & Colonial Administrations
│   ├── kings.json              # 286 Monarchs, Emperors, Governors & Liberation Heroes
│   ├── sites.json              # 102 Archaeological Monuments, Forts, Demolished Sites & 18 World Wonders
│   └── enriched-biographies.json
├── internal/
│   ├── models/models.go        # Core domain structs (Country, Kingdom, King, Site, MediaVideo, Section, InfoBox)
│   ├── store/
│   │   ├── store.go            # Thread-safe in-memory store, slug/alias resolver, LCG spotlight & strict validator
│   │   ├── parser.go           # Chronological BCE/CE reign & century parser
│   │   └── store_test.go       # Unit test suite for hierarchy, search, spotlight & foreign-key validation
│   ├── api/handlers.go         # Sub-millisecond REST API endpoints (/api/countries, /api/kingdoms, /api/kings, /api/sites)
│   ├── web/
│   │   ├── server.go           # HTTP router & template renderer
│   │   └── templates/          # VisionOS glassmorphic HTML templates, Three.js 3D Globe, Leaflet 2D Map & Video Players
│   └── ssg/generator.go        # Static Site Generator (dist/) & Markdown Archive Exporter
├── .github/workflows/
│   └── deploy.yml              # Automated CI/CD: Go test -> wha validate -> wha build -> GitHub Pages deploy
├── Makefile                    # Build, test, validate, ssg, and serve automation
└── README.md
```

---

## 🛠️ Development & CLI Operations

### 1. Build Standalone Binary
```bash
make build
# Copies data/*.json to cmd/wha/data/ and compiles ./wha
```

### 2. Run Auto-Healer, Unit Tests & Strict Referential Validation
```bash
make heal       # Auto-diagnose, repair, deduplicate & sync datasets + rebuild dist/
make test       # Run Go unit test suite (including Auto-Healer corruption tests)
make validate   # Verify 100% referential integrity across all 4 tiers
```
Output:
```text
✅ Validation PASSED!
   All 286 kings, 82 kingdoms, and 102 sites have valid schema constraints.
```

### 3. Generate Static Site Distribution (SSG)
```bash
make ssg
# or: ./wha build --out dist
```

### 4. Start Live Web & REST API Server
```bash
make serve
# Starts live server at http://localhost:8080
```

### 5. Terminal Research CLI Commands
```bash
./wha stats                   # View archive totals across all 4 tiers
./wha spotlight               # View today's 6 featured monarchs (Sri Lanka Standard Time)
./wha search "Keppetipola"    # Instant full-text terminal search across all entities
./wha export-md --out docs    # Export entire archive (with primary sources & filmography) to Markdown
```

---

## 📚 Technical Documentation

| Document | Purpose |
| :--- | :--- |
| 📖 **[Deployment Handbook](DEPLOYMENT.md)** | GitHub Pages CI/CD pipeline and static build architecture. |
| 🛠️ **[Update Guide](UPDATE_GUIDE.md)** | Schema rules and workflow for adding civilizations, dynasties, rulers, sites, and videos. |
| 🛡️ **[Security Policy](SECURITY.md)** | Zero-dependency Go security model, XSS auto-escaping, and data validation. |
| ✅ **[Setup Verification](SETUP_COMPLETE.md)** | Architecture verification and operational checklist. |

---

## 🏗️ Ecosystem & Heritage

| Project | Role |
| :--- | :--- |
| 🛡️ **[Sovereign Core](https://github.com/NimuthuGanegoda/Sanctuary-of-Eternity)** | Foundational security policies and architectural governance. |
| 👤 **[Nimuthu Ganegoda](https://github.com/NimuthuGanegoda)** | Project Architect and Lead Maintainer. |

---

**Architected & Maintained by Nimuthu Ganegoda | World History Archive | 2026**
