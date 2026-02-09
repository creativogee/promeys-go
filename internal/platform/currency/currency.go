package currency

import "strings"

// countryToCurrency maps ISO 3166-1 alpha-2 country codes to ISO 4217 currency codes.
// Used for subscription invoices, fee configs, and other country-scoped amounts.
// Fallback is NGN for unknown countries (Nigeria-first platform).
var countryToCurrency = map[string]string{
	"NG": "NGN", // Nigeria
	"GH": "GHS", // Ghana
	"KE": "KES", // Kenya
	"ZA": "ZAR", // South Africa
	"EG": "EGP", // Egypt
	"UG": "UGX", // Uganda
	"TZ": "TZS", // Tanzania
	"ET": "ETB", // Ethiopia
	"RW": "RWF", // Rwanda
	"SN": "XOF", // Senegal (West African CFA)
	"CI": "XOF", // Ivory Coast (West African CFA)
	"CM": "XAF", // Cameroon (Central African CFA)
	"MA": "MAD", // Morocco
	"TN": "TND", // Tunisia
	"DZ": "DZD", // Algeria
	"BW": "BWP", // Botswana
	"ZM": "ZMW", // Zambia
	"ZW": "ZWL", // Zimbabwe
	"GB": "GBP", // United Kingdom
	"US": "USD", // United States
	"EU": "EUR", // Eurozone (generic)
}

// DefaultCurrency is the fallback when country is unknown or unsupported.
const DefaultCurrency = "NGN"

// FromCountry returns the currency code for a given country code (ISO 3166-1 alpha-2).
// Returns DefaultCurrency (NGN) for unknown countries.
func FromCountry(country string) string {
	if country == "" {
		return DefaultCurrency
	}
	cc := strings.ToUpper(strings.TrimSpace(country))
	if len(cc) >= 2 {
		if c := countryToCurrency[cc[:2]]; c != "" {
			return c
		}
	}
	return DefaultCurrency
}
