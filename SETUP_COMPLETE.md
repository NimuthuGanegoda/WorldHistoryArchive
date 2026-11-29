# ✅ World History Archive — Environment & Architecture Verification

## Architecture Summary (Go 1.22 SSG Edition)

1. **Zero-Dependency Go Engine (`wha`)** ✅
   - Single binary compiling `cmd/wha`, `internal/store`, `internal/api`, `internal/web`, and `internal/ssg`.
   - Sub-millisecond in-memory indexing with deterministic Static Site Generation (`./wha build --out dist`).

2. **4-Tier Historical Knowledge Graph** ✅
   - **19 World Civilizations** (`data/countries.json`)
   - **82 Sovereign Dynasties & Colonial Eras** (`data/kingdoms.json`)
   - **286 Historical Monarchs, Governors & Freedom Heroes** (`data/kings.json`)
   - **102 Archaeological Monuments, Colonial Forts, Demolished Sites & 18 World Wonders** (`data/sites.json`)

3. **3D Planetary Globe & 2D Spatial Atlas** ✅
   - Photorealistic Three.js 3D Earth (NASA Blue Marble + rotating cloud atmosphere + anisotropic filtering + Fly-To horizon controls).
   - 2D Leaflet Satellite, Street, and Dark cartography with sliding place drawers and World Wonder filters.

4. **Automated GitHub Pages CI/CD** ✅
   - Configured in `.github/workflows/deploy.yml` with unit testing, strict schema validation (`./wha validate`), and daily UTC cron for SLST spotlight rotation.

---

## Standard Workflow

```bash
# 1. Run unit tests
make test

# 2. Validate dataset referential integrity
make validate

# 3. Build static distribution
make ssg

# 4. Serve locally on http://localhost:8080
make serve
```
