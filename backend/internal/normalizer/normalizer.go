package normalizer

import (
	"net/url"
	"regexp"
	"strings"
)

type EntityType string

const (
	BankAccount EntityType = "BANK_ACCOUNT"
	EWallet     EntityType = "EWALLET"
	PhoneWA     EntityType = "PHONE_WA"
	URLDomain   EntityType = "URL_DOMAIN"
)

type Entity struct {
	Type           EntityType `json:"entityType"`
	NormalizedValue string    `json:"normalizedValue"`
	ProviderCode   string     `json:"providerCode,omitempty"`
}

var (
	formatting = regexp.MustCompile(`[\s()-]`)
	digitsOnly = regexp.MustCompile(`^[0-9]+$`)
	
	labelRE    = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
	tldRE      = regexp.MustCompile(`^[a-z]{2,63}$`)
)

// NormalizeEntity returns nil for inputs that cannot be classified safely.
// Only explicitly supplied provider codes classify a phone-shaped value as EWALLET.
func NormalizeEntity(input, provider string) *Entity {
	value := strings.TrimSpace(input)
	if value == "" {
		return nil
	}

	if domain, ok := normalizeDomain(value); ok {
		return &Entity{Type: URLDomain, NormalizedValue: domain}
	}

	provider = strings.ToUpper(strings.TrimSpace(provider))
	if provider != "" && !validProvider(provider) {
		return nil
	}

	compact := formatting.ReplaceAllString(value, "")
	if strings.HasPrefix(compact, "+") {
		if !strings.HasPrefix(compact, "+62") {
			return nil
		}
		compact = compact[1:]
	}
	if !digitsOnly.MatchString(compact) {
		return nil
	}

	if strings.HasPrefix(compact, "08") || strings.HasPrefix(compact, "628") {
		canonical := compact
		if strings.HasPrefix(canonical, "08") {
			canonical = "62" + canonical[1:]
		}
		if len(canonical) < 10 || len(canonical) > 14 {
			return nil
		}
		if isWalletProvider(provider) {
			return &Entity{Type: EWallet, NormalizedValue: canonical, ProviderCode: provider}
		}
		return &Entity{Type: PhoneWA, NormalizedValue: canonical}
	}

	if len(compact) >= 8 && len(compact) <= 16 {
		if isWalletProvider(provider) {
			return &Entity{Type: EWallet, NormalizedValue: compact, ProviderCode: provider}
		}
		return &Entity{Type: BankAccount, NormalizedValue: compact, ProviderCode: provider}
	}
	return nil
}

func normalizeDomain(input string) (string, bool) {
	host := input
	lower := strings.ToLower(input)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		u, err := url.Parse(input)
		if err != nil || u.Scheme == "" || u.Host == "" || u.User != nil {
			return "", false
		}
		host = u.Hostname()
	} else {
		if strings.ContainsAny(input, "/?#@\\") || strings.Contains(input, ":") {
			return "", false
		}
		host = input
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if len(host) == 0 || len(host) > 253 || !strings.Contains(host, ".") || !isASCII(host) {
		return "", false
	}
	labels := strings.Split(host, ".")
	for i, label := range labels {
		if len(label) == 0 || len(label) > 63 || !labelRE.MatchString(label) {
			return "", false
		}
		if i == len(labels)-1 && !tldRE.MatchString(label) && !strings.HasPrefix(label, "xn--") {
			return "", false
		}
	}
	return host, true
}

func isASCII(value string) bool {
	for _, r := range value {
		if r > 127 {
			return false
		}
	}
	return true
}

var walletProviders = map[string]bool{"DANA": true, "OVO": true, "GOPAY": true, "SHOPEEPAY": true, "LINKAJA": true}
var bankProviders = map[string]bool{"BCA": true, "BRI": true, "MANDIRI": true, "BNI": true, "BSI": true, "CIMB": true, "PERMATA": true, "DANAMON": true, "BTN": true, "BTPN": true, "OCBC": true}

func validProvider(provider string) bool { return isWalletProvider(provider) || bankProviders[provider] }
func isWalletProvider(provider string) bool { return walletProviders[provider] }
