// Package lgpd is the LGPD (Lei Geral de Proteção de Dados, Brazil) core for Laravel for Go, on
// the laravel-go-privacy engine: the LGPD data categories (art. 5) and legal bases (art. 7 and
// 11), typed on each personal data column, and the engine keyed with LGPD_HASH_KEY.
//
// Inventory, export, anonymization, retention, the audit log and the consent ledger are the
// engine's: resolve it with privacy.From(ctx).
package lgpd

import (
	"maps"

	laravel "go.laravel.com"

	"github.com/jeffersongoncalves/laravel-go-privacy"
)

// DataCategory is a personal data category.
type DataCategory string

const (
	// Personal is LGPD art. 5, I.
	Personal DataCategory = "personal"
	// Sensitive is LGPD art. 5, II: racial/ethnic origin, religion, politics, union membership,
	// health, sex life, genetic or biometric data.
	Sensitive DataCategory = "sensitive"
)

// LegalBasis is a legal basis for processing (LGPD art. 7; sensitive data follows art. 11).
type LegalBasis string

const (
	Consent            LegalBasis = "consent"
	LegalObligation    LegalBasis = "legal_obligation"
	PublicPolicy       LegalBasis = "public_policy"
	Research           LegalBasis = "research"
	Contract           LegalBasis = "contract"
	ExerciseOfRights   LegalBasis = "exercise_of_rights"
	LifeProtection     LegalBasis = "life_protection"
	HealthProtection   LegalBasis = "health_protection"
	LegitimateInterest LegalBasis = "legitimate_interest"
	CreditProtection   LegalBasis = "credit_protection"
	// FraudPrevention is art. 11, II, g: sensitive data only.
	FraudPrevention LegalBasis = "fraud_prevention"
)

var articles = map[LegalBasis]string{
	Consent:            "art. 7, I",
	LegalObligation:    "art. 7, II",
	PublicPolicy:       "art. 7, III",
	Research:           "art. 7, IV",
	Contract:           "art. 7, V",
	ExerciseOfRights:   "art. 7, VI",
	LifeProtection:     "art. 7, VII",
	HealthProtection:   "art. 7, VIII",
	LegitimateInterest: "art. 7, IX",
	CreditProtection:   "art. 7, X",
	FraudPrevention:    "art. 11, II, g",
}

// Article is the article and item of the law, such as "art. 7, V" ("" for an unknown basis).
func (b LegalBasis) Article() string { return articles[b] }

// ParseLegalBasis returns the basis named value, and whether it is one.
func ParseLegalBasis(value string) (LegalBasis, bool) {
	_, ok := articles[LegalBasis(value)]
	return LegalBasis(value), ok
}

// Describe returns f with the LGPD details (category, legal_basis, purpose) the inventory
// (privacy:inventory) shows. Empty values are left out.
func Describe(f privacy.Field, category DataCategory, basis LegalBasis, purpose string) privacy.Field {
	details := maps.Clone(f.Details)
	if details == nil {
		details = map[string]string{}
	}
	for k, v := range map[string]string{"category": string(category), "legal_basis": string(basis), "purpose": purpose} {
		if v != "" {
			details[k] = v
		}
	}
	f.Details = details
	return f
}

// Package is the privacy engine with the hash key from LGPD_HASH_KEY (then PRIVACY_HASH_KEY,
// then APP_KEY). Register it instead of privacy.New.
type Package struct {
	configure []func(cfg *privacy.Config)
}

// New returns the package. configure runs after the env vars, as on privacy.New.
func New(configure ...func(cfg *privacy.Config)) *Package {
	return &Package{configure: configure}
}

// Register registers the privacy engine (services, migrations, privacy:* commands).
func (p *Package) Register(app *laravel.Registrar) error {
	configure := p.configure
	if key := app.Env().String("LGPD_HASH_KEY", ""); key != "" {
		configure = append([]func(cfg *privacy.Config){func(cfg *privacy.Config) { cfg.HashKey = key }}, p.configure...)
	}
	return privacy.New(configure...).Register(app)
}
