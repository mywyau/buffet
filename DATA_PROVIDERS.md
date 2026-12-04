# Data providers

## Single-company EDGAR import

A CIK identifies a filer. A ticker identifies a listing at a point in time, and a company can issue multiple share classes. Use the ten-digit, zero-padded CIK in API paths. Treat the current company name, tickers, exchanges and SIC industry as current metadata when constructing a historical view. The SEC warns that the ticker lookup has coverage and accuracy limitations. [SEC data access guide](https://www.sec.gov/search-filings/edgar-search-assistance/accessing-edgar-data)

| Source on `https://data.sec.gov` | Interpretation |
| --- | --- |
| `/submissions/CIK##########.json` | Issuer metadata and parallel arrays under `filings.recent`. Match accession, form, filing date, report date, acceptance timestamp and primary document by row index. Additional history may be listed under `filings.files`. |
| `/api/xbrl/companyfacts/CIK##########.json` | Read `facts[taxonomy][tag].units[unit][]`. A fact carries a value, period end, optional start, filing date, form and accession. Retain taxonomy, original tag and unit. A missing collection represents a coverage gap. |
| Filing archive | Use the issuer CIK and accession to resolve the filing on `www.sec.gov`. The accession prefix can identify a filing agent. The primary document and notes provide context when aggregated facts are ambiguous. |

Company Facts covers standard taxonomy facts applying to the entire entity. Custom extensions and segment details may require the source filing. A fiscal year or period label can describe the filing that repeated an earlier comparative value. Use the observation's own start/end for period identity. A single submission can contain annual, quarterly and year-to-date flows. Preserve the reporting interval before combining observations. [EDGAR API specification](https://www.sec.gov/search-filings/edgar-application-programming-interfaces) · [Example submissions](https://data.sec.gov/submissions/CIK0001652044.json) · [Example revenue disclosures](https://data.sec.gov/api/xbrl/companyconcept/CIK0000320193/us-gaap/RevenueFromContractWithCustomerExcludingAssessedTax.json)

## Availability and revisions

Join each observation's accession to its own submission before assigning an availability time. A later filing can revise an earlier period without using an amendment form. Preserve both accessions. Record provider retrieval time separately. Missing historical submission shards, post-acceptance corrections, missing tags and API publication delays limit the accuracy of retrospective reconstruction. Acceptance is a proxy for availability. Certain late submissions can be disseminated on the next business day. Verify dissemination before using intraday research or after-hours execution. [EDGAR dissemination and corrections](https://www.sec.gov/search-filings/edgar-search-assistance/accessing-edgar-data)

## Access and redistribution

The SEC public data APIs accept requests without an API key. Supply a descriptive User-Agent with the operator's real organization or application and a monitored contact email. Run one fetching worker in the local deployment. The SEC ceiling is ten requests per second per user across machines. Coordinate this budget before adding workers or a second instance. Use the local synthetic dataset for repeatable tests without network access. Keep downloaded data and object storage private pending review of display and redistribution rights. [SEC developer resources](https://www.sec.gov/about/developer-resources) · [SEC declared User-Agent guidance](https://www.sec.gov/search-filings/edgar-search-assistance/accessing-edgar-data)

## Expansion providers

- **SEC bulk JSON.** For the planned 100-company expansion, stage the nightly submissions and Company Facts ZIP archives with their retrieval times and hashes. Reuse the single-company normalization path and compare canonical observations against a direct import before enabling bulk jobs. These archives describe the provider's state when generated. Preserve successive snapshots for replay. [Bulk archive locations](https://www.sec.gov/search-filings/edgar-application-programming-interfaces)
- **SEC quarterly financial statement datasets.** These tabular archives use submission and numeric fact tables. A future adapter needs its own reconciliation tests against source filings and a documented extraction version. [SEC dataset and methodology](https://www.sec.gov/data-research/sec-markets-data/financial-statement-data-sets)
- **Financial Modeling Prep.** A future server-side adapter can supply contracted historical prices, corporate actions and normalized financials. Record adjustment conventions, revisions, availability, delisting coverage and the subscription's permitted uses before enabling research or export. The vertical slice accepts a manually entered USD price. [FMP API documentation](https://site.financialmodelingprep.com/developer/docs) · [FMP licensing and plans](https://site.financialmodelingprep.com/pricing-plans)
