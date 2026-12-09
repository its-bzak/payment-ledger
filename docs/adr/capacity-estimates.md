## Capacity estimates

<!-- Goal: turn the spec's scale into peak requests/s, storage per year and DB connections.
     Rule: every number that isn't derived lives in one of the two tables below.
     The working sections only combine numbers from those tables or from lines above them.
     Round hard; when in doubt, round up. 
-->

### Inputs

<!-- Copy the spec's wording exactly. -->

| Input | Value | Kind | Source |
| ----- | ----- | ---- | ------ |
| Accounts |1M | given | spec |
| Transfers per day |5M | given | spec |
| Peak hour |10x avg | given | spec |
| Reads |5x transfer rate | given | spec |
| Retention | never deleted | given | spec |
| Seconds per day |86400 | derived | calculation|

### Assumptions

<!-- Every row needs a reason, even a weak one. Bytes per row: column types and
     per-row overhead come from the Postgres docs ("Data Types", "Database Page Layout").
     Other rows per transfer: what else gets written besides entries? -->

| Assumption | Value | Reason |
| --- | --- | --- |
| Share of transfers with a fee | 100% | Better to overestimate than underestimate. Every transfer credits 1% of the transfer (to a maximum of $50) to the fee account. |
| Who pays the fee | Recipient | Sending a flat amount for  a product or service is typically the norm. |
| Entry rows per transfer, no fee | 2 | Sender: One row, Receiver: One row |
| Entry rows per transfer, with fee | 4 | Sender: One row, Receiver: Two rows (transfer, fee), Platform: One row |
| Other rows per transfer | idempotency record and event, provisional, sizes TBD| original rows take care of everything|
| Bytes per entry row (with overhead) | 64B | Column data (timestamptz = 8 B) + per-row overhead ("Database Page Layout").|
| Index allowance | Indexes ≈ 1x table size (total = 2x table) | Rough rule until the schema is designed. Revisit by sizing one index per lookup the spec requires (L1 balance, L8 history, fetch a transaction). |
| Round trip, service ↔ Postgres| 0.5 ms | Looked up: same-data-centre round trip is 300–500 µs and took the top value. |
| Statement execution time (Q) | 0.5 ms | Assumed: single-row indexed reads and inserts on in-memory data usually take well under 1 ms.|
| Commit disk wait (F) | 10 ms | Looked up: AWS documents gp3 storage at single-digit ms latency. Took the upper bound.|
| Safety margin on hold times | x2 | Assumed: headroom for what isn't modelled yet (lock waits, retries, GC pauses).|

```text
Statements in one transfer (n):
  BEGIN                       1
  Funds check                 1   provisional: ADR 3
  Insert entries              4   from the Alice/Bob example
  Placeholder: ADR 2          1   provisional
  Placeholder: ADR 5          1   provisional
  Placeholder: ADR 6          1   provisional
  COMMIT                      1   + F
                          n = 10

Transfer hold time = n x (RTT + Q) + F
                   = 10 x (0.5 + 0.5) + 10
                   = 20 ms
  with x2 margin   = 40 ms

Read hold time     = RTT + Q        (single query, no explicit transaction)
                   = 0.5 + 0.5
                   = 1 ms
  with x2 margin   = 2 ms
```
**Ignored: app time between statements (microseconds).**

Transfer: Alice pays Bob $50.00, platform fee of 1% ($0.50), recipient pays the fee

| Entry | Account | Debit or credit | Amount (cents) |
| --- | --- | --- | --- |
| 1 | Alice| Debit| 5000|
| 2 | Bob| Credit | 5000|
| 3 | Bob| Debit| 50 |
| 4 | platform_fee| Credit| 50|

Alice - 5000
Bob + 5000
Bob - 50
Platform Fee + 50

Bob gets two entries because he is both the recipient of the transfer and the payer of the fee. The platform fee account gets credited with the fee amount.

Balances before: A = 8000, B = 3000, fee account = 0
Check: total debits = 5050, total credits = 5050
Balances after: A = 3000, B = 7950, fee account = 50

### 1. Requests per second

```text
Average transfers/s = 5M / 86400 = 60 transfers/sec
Peak transfers/s    = 60 x 10 = 600 transfers/sec
Average reads/s     = 60 x 5 = 300 reads/sec
Peak reads/s        = 600 x 5 = 3000 reads/sec
```

### 2. Rows written per second

```text
Average entry rows per transfer =
Peak rows written/s             =
```

### 3. Storage

```text
Entry row columns (assumed):

Bytes per entry row =
Storage per day     =
Storage per year    =
Storage at year 5   =
```

### 4. Database connections

<!-- Little's Law: busy connections = queries/s x seconds each query holds a connection. -->

```text
Peak queries/s        =
Hold time             =
Busy connections      =
Compare with          =
```

### 5. So what

| Number | What it means for the design | Decision it affects |
| --- | --- | --- |
| | | |

### 6. Estimated vs. measured

<!-- Leave empty until week 3. Fill from k6 and Prometheus, then explain every gap. -->

| Number | Estimated | Measured | Why they differ |
| --- | --- | --- | --- |
| | | | |