# First-slice verification · 4 December 2026

| Scope | Executed during implementation |
| --- | --- |
| Foundation | Compose configuration parsed. Go binaries compiled. The migration and actual pgx persistence queries ran against embedded PostgreSQL through a test-only pipe transport. The test exercised a repeated migration, active-job deduplication, two imports, exact fact counts, job completion and historical cutoffs. |
| Import and normalization | Offline provider tests exercised retry throttling, cache hits, contact validation, fallback availability, currency filtering, quarterly/YTD exclusion from annual results, an actual synthetic amendment, and links to both raw response types. |
| Fundamentals and company view | Go tests checked missing, negative and zero inputs, formula results, period selection, identity checks and API responses. All three Vue components compiled with the Vue SFC compiler. Prettier and TypeScript checks on the API client and display helpers ran. |
| Valuation | Independent flat-perpetuity calculation, enterprise-to-equity bridge, numerical reverse DCF, no-solution case, nonpositive equity, invalid inputs, specialist guardrails and sensitivity checks ran. The API test exercised fixture ingestion through scenario output. |

The environment denied the Docker engine socket and loopback listeners. Shell registry access was unavailable and the npm cache lacked Nuxt UI and ECharts. Full Nuxt installation, production build, framework typecheck, Chromium E2E, Compose smoke test and live EDGAR import remain release gates. The Go PostgreSQL test normally uses a separate PostgreSQL service in CI. The embedded verification exercised the same migration, SQL, pgx driver and assertions using a temporary connection adapter. Live EDGAR testing requires a real operator contact. No CI run or filing reconciliation is claimed.

Direct frontend dependencies are pinned. A complete npm lockfile still requires a successful networked resolution. Capture it from the first verified install and use it for subsequent builds. Reconcile one live filing with the original annual report and check raw-object restore before expanding the universe.

The final Go build, gofmt check, go vet and race-enabled test suite passed. The opt-in network and standalone database tests skipped when their environment variables were absent. The database test then passed separately against embedded PostgreSQL. A transport test checked SigV4 request construction, original byte preservation and rejection of a corrupt archive download. Fixture-to-API test assertions check independently calculated scenario prices to the nearest cent.

## Saved valuation and specialist worksheet checks

The local checkout now contains the frontend lockfile. Nuxt type checking and production builds ran successfully during the equity bridge and saved valuation work. The saved valuation integration test exercises migration, duplicate-name rejection, exact stored scenario output, stale preview rejection, quote dates, original filing evidence, issuer isolation and repricing an independent copy after a simulated filing change. It runs with TEST_DATABASE_URL in CI and was exercised locally with pgx against embedded PostgreSQL. The industrial and finance bridge has an independent $9-per-share example and missing-input, share-count and applicability checks. The real Docker restart, Chromium journey and live issuer reconciliation still need verification on a host with the required access.
