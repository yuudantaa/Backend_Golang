# PostgreSQL data and query-plan benchmark

The seed adds one million deterministic benchmark articles to the existing
`authors` and `articles` tables. Apply both migrations first. Seed IDs use the
`benchmark-` prefix; rerunning the script updates the benchmark authors and
leaves already-inserted benchmark articles untouched. Use a disposable
database for benchmarking, especially if you need clean, reproducible plans.

The dataset has:

- 1,000,000 benchmark articles;
- 300,000 articles (30%) assigned to `Benchmark Large Author`;
- 700 long-tail authors, each assigned 1,000 articles;
- four distinct long-tail authors sharing the name `Benchmark Shared Name`;
- Indonesian and English text, with `energi terbarukan` present in 100,000
  seeded articles.

Set `DATABASE_URL` in the PowerShell session to the same PostgreSQL database
used by the API, then run these commands from the repository root:

```powershell
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f .\benchmark\seed.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f .\benchmark\plans.sql > .\benchmark\plans-raw.txt
```

`plans.sql` prints the PostgreSQL version, actual row counts, and raw
`EXPLAIN (ANALYZE, BUFFERS, VERBOSE, SETTINGS, FORMAT TEXT)` output for the
total-count and first-page queries behind each requested case: unfiltered,
large author, long-tail author, and keyword search. The queries intentionally
match the joins, `ILIKE` author filter, full-text predicate, sort order, and
pagination in `internal/repository/article_repo.go`.

The seeded row counts are deterministic. Execution plans, timings, buffer
counts, total table counts, and machine specifications depend on the database
and host where the scripts run; capture them there rather than treating a plan
from another machine as representative. Record the host CPU, memory, OS,
PostgreSQL version, total table row counts, and the contents of
`plans-raw.txt` with the benchmark results.
