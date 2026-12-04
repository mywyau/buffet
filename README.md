# Hypnoshroom Capital

A private fundamental equity research workspace. The first slice takes one US issuer from SEC submissions and Company Facts through dated annual statements, ratios and an interactive FCFF valuation. A synthetic instrument manufacturer uses the same importer, database and financial engine.

## Run locally

From this checkout, with Docker Compose v2.20+ and an active Docker engine:

```sh
docker compose up --build -d
```

The API builds one local backend image containing both Go executables. The worker runs the same image. On a disk-constrained machine, build the images in sequence with `docker compose build api && docker compose build web && docker compose up -d --no-build`.

Open **http://127.0.0.1:3000**. First build requires access to the container, Go and npm registries. Once built, the synthetic workflow runs without provider access or paid keys. PostgreSQL and the S3-compatible SeaweedFS store use named volumes. The API is available on **http://127.0.0.1:8080**. Stop with `docker compose down`. Preserve the named volumes for subsequent runs.

### Reproduce the fixture

1. Open **Canopy Instruments** at the default **1 March 2025** cutoff. The six annual periods and every market input for this company are synthetic.
2. Select **Annual revenue**. The inspector shows the reported 280,000,000 USD, accession, availability time, taxonomy tag and archived JSON. Switch to **Statements** for income, balance-sheet and cash-flow history.
3. Change the cutoff to **1 March 2024**, then **1 May 2024**. FY2023 operating income changes from $46m to $44m when the amendment becomes eligible. Its reporting period stays the same.
4. Return to **1 March 2025** and open **Valuation**. With the supplied synthetic assumptions, estimated values are **$30.13 bear, $36.07 base and $42.90 bull** per share. Change WACC from 10% to 12% to reprice all scenarios. Set it equal to 2% terminal growth to see the model reject the inputs.
5. Inspect the forecast, enterprise-to-equity bridge, implied revenue growth and sensitivity grid. Each valuation response includes the actual revenue fact, source digest, cutoff, model version and every assumption.

### Import a live company

Copy `.env.example` to `.env`. Set `SEC_USER_AGENT` to your organization or application name followed by your own monitored email address. Recreate the worker to load it:

```sh
docker compose up -d --force-recreate worker
```

Choose **Import company**, enter Apple’s CIK **0000320193**, and select **Start import**. The form shows the job ID, completion or failure detail. A successful import selects the issuer. Enter dated USD price, common-equivalent shares, debt, excess cash and other net claims in **Valuation**. The operating assumptions appear as editable hypotheses. Check them against the filings. A live issuer with multiple listed tickers, an unsupported SIC or missing eligible revenue will be blocked from this model.

The same workflow is available over HTTP:

```sh
curl -sS -H 'Content-Type: application/json' -d '{"cik":"0000320193"}' http://127.0.0.1:8080/api/imports
# Substitute the returned ID for 1.
curl -sS http://127.0.0.1:8080/api/imports/1
curl -sS 'http://127.0.0.1:8080/api/companies/0000320193?asOf=2025-03-01T23:59:59Z'
```

Use `docker compose logs --tail=100 worker api` to diagnose an import. Retry with the same CIK. The importer deduplicates active jobs and previously stored facts. A restarted worker requeues interrupted work. Each successful job records all response hashes. Provider failures and unavailable inputs remain visible. Republishing data requires a separate rights review.

## Configuration

| Variable | Use |
| --- | --- |
| SEC_USER_AGENT | Required only for live fetching. Server-side descriptive name and monitored email. |
| POSTGRES_PASSWORD | Local database password. Use URL-safe characters for the supplied Compose DSN. Set before first initialization. |
| OBJECT_SECRET | Local S3 credential shared by the backend and object store. |
| DATABASE_URL | PostgreSQL DSN for standalone Go processes. Compose supplies it. |
| S3_ENDPOINT, S3_BUCKET | Private path-style S3 endpoint and raw-filings bucket. Compose supplies both. |
| AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY | S3 SigV4 credentials. The local store uses us-east-1. |
| NUXT_API_ORIGIN | Server-only proxy destination. Compose points it at the Go API. |
| TEST_DATABASE_URL | Optional PostgreSQL test database. The integration test creates and cleans up its own schema. |
| LIVE_SEC_USER_AGENT | Explicit opt-in contact for the live Go integration test. |

## Checks

```sh
gofmt -l apps internal migrations datasets
go vet ./...
go test -race -count=1 ./...
docker compose config --quiet
# With the stack running
python3 infrastructure/smoke.py
cd apps/web
npm install
npm run lint
npm run typecheck
npm run build
npx playwright install chromium
npm run test:e2e
```

Run the database integration with `TEST_DATABASE_URL` set and `go test -v -count=1 ./internal/store`. Run the read-only live provider check with your own `LIVE_SEC_USER_AGENT` and `go test -count=1 -run TestLiveEDGAR -v ./internal/providers`. CI defines the PostgreSQL, Compose smoke and browser jobs. See the verification record for checks executed during implementation.

## Scope and methods

- [Architecture](ARCHITECTURE.md), [implementation roadmap](ROADMAP.md) and [architecture decisions](docs/adr/0001-local-research-slice.md)
- [Financial data model](DATA_MODEL.md), [provider behavior and licensing](DATA_PROVIDERS.md) and [financial formulas](FINANCIAL_FORMULAS.md)
- [Historical research methodology](BACKTESTING_METHODOLOGY.md) and [OpenAPI contract](packages/contracts/openapi.json)
- [Backup and restoration](docs/OPERATIONS.md) and [first-slice verification](docs/VERIFICATION.md)

The annual operating-company model uses nominal USD and an explicit analyst equity bridge. SEC acceptance approximates public availability. Interim contexts are retained. Quarterly deaccumulation, TTM, split reconciliation, peer valuation, scoring, licensed prices, delisted universes and historical simulation are subsequent milestones. The dashboard presents current issuer classification even when financial observations use a historical cutoff.

Under **Valuation → Start from this company's filings**, inspect each suggestion and select **Apply these inputs**. The panel shows the selected issuer and cutoff. **How do I choose the other inputs?** explains the remaining fields in plain language. Under **Equity bridge → Fill from the balance sheet**, inspect and apply reported shares and the borrowing subtotal. Select any eligible marketable securities, enter an operating cash reserve in USD millions, then click **Use calculated excess cash**. Enter the dated price and review other net claims. Each button fills one editable field. The worksheet uses annual balances, so check subsequent quarterly filings. To enable this feature on an existing installation, rebuild the shared backend and recreate its two services with `docker compose build api && docker compose up -d --no-build api worker`. Reimport an existing issuer to populate newly mapped tax and balance-sheet facts. The locally running Nuxt dev server picks up the UI changes.

## Save and compare valuations

With a valid discounted cash flow result, enter the price observation date in **Equity bridge**, give the valuation a name and select **Save valuation**. Names are unique within each company. Open a record under **Saved valuations** after a restart. The Saved column shows the original result. The Working column follows the editor below. With two saved records, choose **Compare with** to compare both archives directly. **Edit a copy using saved filings** restores the original assumptions, quote date, worksheet choices and filing basis. Editing a copy recalculates with the installed engine. Give the copy a new name to keep it. The original remains in PostgreSQL.

## Ford and financing subsidiaries

Import Ford Motor Company with CIK **0000037996**. **Valuation** explains how to treat industrial operations, Ford Credit and claims on common equity. Under **Combine your segment estimates**, enter six amounts in millions, using one valuation date. Supply industrial enterprise value and the lender’s equity value from your own segment analysis. The worksheet returns industrial equity, combined equity and value per common-equivalent share. It is a temporary reconciliation. Named archives currently cover the operating-company discounted cash flow model.

For this update, from the repository root, run `docker compose build api && docker compose up -d --no-build api worker`. The backend applies migration 002 on startup. A local Nuxt dev server reloads the frontend. If you also run the web service in Compose, run `docker compose build web && docker compose up -d --no-build web`.
