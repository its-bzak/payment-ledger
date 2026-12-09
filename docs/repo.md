# Repository Structure

payment-ledger/ - the root directory of the payment ledger service repository
|
|-- cmd/ - contains the main application code for the payment ledger service
|   |-- payment-ledger/ - contains the main package for the payment ledger service
|       |
|       |-- main.go - the entry point for the payment ledger service
|
|-- internal/ - contains internal packages for the payment ledger service
|
|-- pkg/ - contains shared packages that can be used by other services
|
|-- docs/ - contains documentation for the payment ledger service
|   |
|   adr/ - contains architecture decision records for the payment ledger service
|   design.md - contains design documentation for the payment ledger service
|   repo.md - contains repository structure documentation for the payment ledger service (this file)
|
|-- db/ - contains database migration files and scripts
|
|-- configs/ - contains configuration files for the payment ledger service
|
|-- scripts/ - contains utility scripts for the payment ledger service
|
|-- tests/ - contains test files for the payment ledger service
|
|-- api/ - contains API definitions and documentation for the payment ledger service
|
|
README.md - the main readme file for the repository
.env.example - an example environment file for the payment ledger service