# Incremental delivery
| Phase | Acceptance gate | First slice scope |
| --- | --- | --- |
| 1. Foundation | Compose health checks, durable schema, reproducible fixtures, CI smoke path | Local stack, initial migration and contract |
| 2. Financial data | Re-import identical bytes without duplicate facts; preserve amendments; audit against filings | Per-CIK submissions and company facts, USD/share mappings, annual snapshots and retained interim contexts |
| 3. Fundamentals | Independently check formulas, show inputs and unavailable values | Annual financial statements, margins, cash flow, liquidity and financial history |
| 4. Valuation | Reconcile EV to equity, scenario schedules and terminal sensitivity | Interactive FCFF and bounded growth-implied reverse DCF for operating companies. EPV and peer valuation follow |
| 5. Screening | Reproduce each component from dated inputs; distinguish missing criteria | Planned: sector comparisons, value-trap signals, scores, screens and watchlists |
| 6. Research | Demonstrate investible historical universes and next-session execution | Planned: Python, NumPy, Polars, DuckDB, Parquet and benchmark/trade attribution |
| 7. Extensions | Specialist applicability and independently checked examples | Planned: financials, REITs, asset valuations and sourced narrative research |

## Next release gate
Reconcile one real operating company, accession by accession, with its filed annual statements, including a comparative restatement and share basis. Verify the live import and rerun it unchanged. Expand quarterly normalization with fiscal calendars, consistent YTD subtraction and TTM tests before adding a second cohort. Introduce bulk archives and approximately 100 US companies only after single-company reconciliation. Freeze mapping versions and curated historical datasets before ranking or backtesting.

## Saved valuations and model applicability

The operating-company model now supports named, immutable valuations, dated quotes, input origins, comparisons and edits using frozen filings. Ford is the first reviewed industrial and finance profile. It exposes a manual segment bridge. Add further profiles only after checking business structure, debt scope and share rights against the issuer’s filings. Segment extraction, independent valuations of the components and archiving specialist worksheets remain future work.
