# twofold

A double-entry ledger library in Go, built on Postgres, for apps that hold
balances: wallets, marketplaces and credits.

Every movement of money is a transaction whose debits and credits must be equal.
History is never edited or deleted: mistakes are fixed with a reversing transaction.

## License

[MIT](LICENSE)
