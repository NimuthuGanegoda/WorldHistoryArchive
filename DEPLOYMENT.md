# 🚀 Deployment Handbook (Go SSG on GitHub Pages)

## Overview

This website automatically builds and deploys to **GitHub Pages** at:
**`https://nimuthuganegoda.github.io/WorldHistoryArchive/`**

The deployment is handled natively by the Go Static Site Generator (SSG) via GitHub Actions ([`.github/workflows/deploy.yml`](.github/workflows/deploy.yml)) whenever commits are merged into `main`, or on a daily UTC cron for spotlight monarch rotation.

---

## ⚙️ Architecture & Build Pipeline

1. **Trigger**: Push to `main`, manual dispatch (`workflow_dispatch`), or daily UTC cron (`0 19 * * *` / 00:30 SLST) for featured monarch rotation.
2. **Validation & Tests**: Runs `go test -v ./...` and `./wha validate` to verify 100% referential integrity across all 19 civilizations, 82 dynasties, 286 monarchs, and 102 sites.
3. **Build Engine**: Pure Go binary (`./wha build --out dist`) compiles static HTML pages and static JSON API endpoints directly to `./dist`.
4. **GitHub Pages Deploy**: Deploys `./dist` artifact directly to GitHub Pages with `.nojekyll` and `404.html` fallback.

```bash
# Local static build command
make ssg
# or: ./wha build --out dist
```

### Build Output
- **Location**: `./dist` directory
- **Pages**: 440+ pre-rendered static HTML pages (`/` + countries + kingdoms + kings + sites + timeline + map + about)
- **Static JSON API**: Pre-baked `/api/*.json` endpoints for instant client-side search (`⌘K`) and 3D/2D map telemetry

---

## 🔍 Deployment Verification

1. **Check Workflow Status**:
   - Visit: `https://github.com/NimuthuGanegoda/WorldHistoryArchive/actions`
   - Confirm the **Deploy Go SSG to GitHub Pages** workflow succeeded ✅
2. **Test Locally Before Pushing**:
   ```bash
   make test
   make validate
   make ssg
   ```

---

## 🛡️ Performance & Security

- **Zero Server Runtime Attack Surface**: Deployed as deterministic static HTML & JSON assets.
- **Infallible Spatial Data Cache**: `home.html` and `map.html` embed baked JSON caches alongside static `/api/*.json` endpoints so 3D and 2D maps render instantaneously under any hosting path.
- **Strict Referential Validation**: `./wha validate` enforces cross-entity foreign key validation (`kingdomSlug`, `countrySlug`, coordinates, and non-empty slugs/IDs).

---

**Last Updated**: November 2026
**Deployment Method**: Pure Go 1.22 SSG + GitHub Actions + GitHub Pages
**Build Time**: ~1.5 seconds (local SSG) / ~45 seconds (CI pipeline)
