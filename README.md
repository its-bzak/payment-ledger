# Payment Ledger

A system of record for a fictional payments platform: a Go service that moves money between accounts and never adds or removes any. It is crucial that the ledger stays correct under retries, crashes and load. This is proven with tests, SLOs and reconciliation.