package businessaccount

// CreateParams contains parameters for creating a CBS business account.
type CreateParams struct {
	BusinessID    string
	Email         string
	PhoneNumber   string
	Country       string
	AccountNumber string
	Name          string
	Address       string
	Location      string
	Category      string
	KYBLevel      int // 1, 2, or 3
}

// BusinessAccount represents a CBS business account record.
type BusinessAccount struct {
	ID            int64
	BusinessID    string
	KYBLevel      int
	AccountNumber string
	Country       string
}
