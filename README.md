![Laravel Go LGPD](banners/laravel-go-lgpd.png)

# Laravel Go LGPD

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-lgpd?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-lgpd/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-lgpd/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-lgpd/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-lgpd?style=flat-square)](LICENSE.md)

LGPD (Lei Geral de Proteção de Dados, Brazil's data protection law) core for [Laravel for Go](https://go.laravel.com): the LGPD data categories (art. 5) and legal bases (art. 7 and 11), typed on each personal data column, on top of the [laravel-go-privacy](https://github.com/jeffersongoncalves/laravel-go-privacy) engine (inventory, export, anonymization, retention, audit log, consent ledger).

Go port of [jeffersongoncalves/laravel-lgpd](https://github.com/jeffersongoncalves/laravel-lgpd).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-lgpd
```

Register `lgpd.New` instead of `privacy.New`: it is the same engine (models, purposes, the `privacy_*` migrations and `privacy:*` commands), keyed with `LGPD_HASH_KEY`.

```go
import (
	"github.com/jeffersongoncalves/laravel-go-lgpd"
	"github.com/jeffersongoncalves/laravel-go-privacy"
)

laravel.Options{
	Packages: []laravel.Package{lgpd.New(func(cfg *privacy.Config) {
		cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
			lgpd.Describe(privacy.Field{Column: "cpf", Anonymize: privacy.Hash}, lgpd.Personal, lgpd.Contract, "billing"),
			lgpd.Describe(privacy.Field{Column: "health_notes"}, lgpd.Sensitive, lgpd.HealthProtection, ""),
		}}}
	})},
}
```

| Env | Default | |
|---|---|---|
| `LGPD_HASH_KEY` | `PRIVACY_HASH_KEY`, then `APP_KEY` | Key of the `Hash` strategy's HMAC-SHA256 |

## Usage

The category, legal basis and purpose land in the inventory (`privacy:inventory`); everything else is the engine's:

```go
p := privacy.From(ctx)
p.Inventory()                        // one row per column, with category/legal_basis/purpose
p.Export(ctx, "Customer", 1)         // access / portability request (art. 18, II and V)
p.Anonymize(ctx, "Customer", 1)      // erasure (art. 18, VI), tombstoned and audited

lgpd.Contract.Article()              // "art. 7, V"
lgpd.ParseLegalBasis("legitimate_interest") // lgpd.LegitimateInterest, true
```

Errors come back as `error` (unknown model, missing record, no hash key, query errors).

Differences from the PHP package: columns are declared on a `privacy.Model` (no `#[PersonalData]` attribute or model trait), and the anonymize strategies are the engine's `privacy.Strategy`.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
