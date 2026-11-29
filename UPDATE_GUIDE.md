# 🛠️ Quick Start: Updating the World History Archive

## Three Simple Steps to Update the Archive

### 1️⃣ Edit Historical Datasets or Templates
All canonical historical datasets reside in `data/` (which are automatically copied into `cmd/wha/data/` by `make build`):
- `data/countries.json` — Add or edit primary Civilizations / Countries (19 total)
- `data/kingdoms.json` — Add or edit Dynasties & Eras (82 total)
- `data/kings.json` — Add or edit Monarchs & Rulers (286 total)
- `data/sites.json` — Add or edit Archaeological Monuments, Forts, Demolished Sites & World Wonders (102 total)
- `internal/web/templates/*.html` — Edit UI templates, 3D Globe, or 2D Leaflet Map

### 2️⃣ Validate, Test & Build Locally
```bash
make test       # Run Go unit tests
make validate   # Verify referential integrity across all 4 tiers
make ssg        # Compile static distribution into dist/
```

### 3️⃣ Commit & Push
```bash
git add .
git commit -m "Describe your historical or architectural update"
git push origin main
```

GitHub Actions ([`.github/workflows/deploy.yml`](.github/workflows/deploy.yml)) will automatically run tests, validate the JSON schema, generate the static site, and publish to GitHub Pages.

---

## 📋 Schema & Referential Integrity Rules

When adding new records, ensure `./wha validate` passes:
1. **Countries (`data/countries.json`)**: Must have `slug`, `name`, `code`, and `center` (`[lat, lng]`).
2. **Kingdoms (`data/kingdoms.json`)**: Must have `slug`, `title`, `reign`, `country`, and a valid `countrySlug` matching a country in `countries.json`.
3. **Kings (`data/kings.json`)**: Must have `slug`, `title`, `reign`, `kingdom`, `kingdomSlug` (matching a kingdom in `kingdoms.json`), and `countrySlug`.
4. **Sites (`data/sites.json`)**: Must have `id`, `name`, `type`, `kingdomSlug` (matching a kingdom in `kingdoms.json`), `countrySlug`, and non-zero `coordinates` (`lat`, `lng`).

---

## 💻 Helpful CLI Commands

```bash
./wha stats                   # View total counts across all 4 tiers
./wha validate                # Validate schema & foreign keys
./wha search "Sigiriya"       # Full-text search from terminal
./wha spotlight               # View today's 6 featured monarchs (SLST)
./wha serve --port 8080       # Start local live server on http://localhost:8080
./wha export-md --out docs    # Export entire archive to Markdown
```
