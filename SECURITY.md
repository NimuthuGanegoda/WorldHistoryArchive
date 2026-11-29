# 🛡️ Security Policy (Go SSG Architecture)

## Overview
This document outlines the security architecture and data integrity standards of the **World History Archive**.

## Security Measures Implemented

### 1. Zero-Dependency Pure Go Runtime & Static Export
- **Eliminated NPM Supply-Chain Surface**: The platform is compiled purely with the Go 1.22 standard library (`net/http`, `html/template`, `embed`, `encoding/json`), eliminating external Node.js/npm runtime vulnerabilities.
- **Context-Aware HTML Auto-Escaping**: All web pages are rendered using Go's `html/template`, which automatically sanitizes and escapes dynamic content against Cross-Site Scripting (XSS).
- **Deterministic Static Site Generation (SSG)**: Production deployments export pre-rendered HTML and JSON files to `./dist`, leaving zero server-side runtime or database injection attack surface on GitHub Pages.

### 2. Data Integrity & Schema Validation
- `./wha validate` performs strict cross-entity validation on every build and CI run:
  - Ensures all `kings`, `kingdoms`, `sites`, and `countries` have canonical slugs/IDs.
  - Verifies foreign-key referential integrity (`kingdomSlug` -> `kingdoms.json` and `countrySlug` -> `countries.json`).
  - Validates spatial coordinates (`lat`, `lng`) for all archaeological monuments.

### 3. HTTP Security Headers
Static hosting headers are defined in `public/_headers`:
- `Strict-Transport-Security`: Enforces HTTPS connections
- `X-Frame-Options: SAMEORIGIN`: Protects against clickjacking
- `X-Content-Type-Options: nosniff`: Prevents MIME-type sniffing
- `Referrer-Policy: strict-origin-when-cross-origin`

## Development & Verification Best Practices

```bash
# Run unit tests and schema validation before every push
make test
make validate
make ssg
```

## Reporting Security Issues
If you discover a security vulnerability, please report it directly to the Project Architect (**Nimuthu Ganegoda**) via GitHub Security Advisories or private contact.

---
**Last Updated**: November 2026
