package customeraccount

// CreateParams contains parameters for creating a CBS customer account.
type CreateParams struct {
	CustomerID    string
	Email         string
	PhoneNumber   string
	Country       string
	AccountNumber string
	FirstName     string
	LastName      string
	KYCLevel      int // 1, 2, or 3
}

// CustomerAccount represents a CBS customer account record.
type CustomerAccount struct {
	ID            int64
	CustomerID    string
	KYCLevel      int
	AccountNumber string
	Country       string
}

// LimitResult is the result of a deposit limit check.
type LimitResult struct {
	Allowed bool
	Reason  *string
}
