package lgpd_test

import (
	"context"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/schema"

	"github.com/jeffersongoncalves/laravel-go-lgpd"
	"github.com/jeffersongoncalves/laravel-go-privacy"
)

func newApp(t *testing.T, env map[string]string) context.Context {
	t.Helper()
	env["APP_KEY"] = "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	env["DATABASE_URL"] = "sqlite::memory:"
	ctx := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{lgpd.New(func(cfg *privacy.Config) {
			cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
				lgpd.Describe(privacy.Field{Column: "cpf", Anonymize: privacy.Hash}, "", lgpd.Contract, "billing"),
				lgpd.Describe(privacy.Field{Column: "health_notes"}, lgpd.Sensitive, lgpd.HealthProtection, ""),
			}}}
		})},
	}, laraveltest.Env(env), laraveltest.RefreshDatabase).Context()
	if err := schema.Create(ctx, "customers", func(t *schema.Blueprint) {
		t.ID()
		t.String("cpf").Nullable()
		t.String("health_notes").Nullable()
	}); err != nil {
		t.Fatal(err)
	}
	return ctx
}

func TestInventoryHasLgpdDetails(t *testing.T) {
	rows := privacy.From(newApp(t, map[string]string{})).Inventory()
	if len(rows) != 2 {
		t.Fatalf("rows = %v", rows)
	}
	if rows[0]["legal_basis"] != "contract" || rows[0]["purpose"] != "billing" || rows[0]["category"] != "" {
		t.Errorf("cpf = %v", rows[0])
	}
	if rows[1]["category"] != "sensitive" || rows[1]["legal_basis"] != "health_protection" {
		t.Errorf("health_notes = %v", rows[1])
	}
}

func anonymizedCPF(t *testing.T, env map[string]string) any {
	t.Helper()
	ctx := newApp(t, env)
	id, err := db.Table("customers").InsertGetID(ctx, db.Values{"cpf": "123.456.789-00"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := privacy.From(ctx).Anonymize(ctx, "Customer", id); err != nil {
		t.Fatal(err)
	}
	row, err := db.Table("customers").Where("id", "=", id).Pluck[string](ctx, "cpf")
	if err != nil || len(row) != 1 {
		t.Fatal(row, err)
	}
	return row[0]
}

func TestLgpdHashKey(t *testing.T) {
	if got := anonymizedCPF(t, map[string]string{"LGPD_HASH_KEY": "lgpd-key", "PRIVACY_HASH_KEY": "other"}); got != privacy.Hash.Apply("123.456.789-00", "lgpd-key") {
		t.Errorf("cpf = %v, want the LGPD_HASH_KEY hash", got)
	}
	if got := anonymizedCPF(t, map[string]string{"PRIVACY_HASH_KEY": "other"}); got != privacy.Hash.Apply("123.456.789-00", "other") {
		t.Errorf("cpf = %v, want the PRIVACY_HASH_KEY fallback", got)
	}
}

func TestLegalBasis(t *testing.T) {
	if lgpd.Contract.Article() != "art. 7, V" || lgpd.FraudPrevention.Article() != "art. 11, II, g" {
		t.Error("articles")
	}
	if b, ok := lgpd.ParseLegalBasis("legitimate_interest"); !ok || b != lgpd.LegitimateInterest {
		t.Error("parse")
	}
	if _, ok := lgpd.ParseLegalBasis("nope"); ok {
		t.Error("parse unknown")
	}
}
