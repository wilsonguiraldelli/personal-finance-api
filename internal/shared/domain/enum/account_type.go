package enum

// AccountType segue os valores de type da Pluggy.
type AccountType string

const (
	AccountTypeBank   AccountType = "BANK"
	AccountTypeCredit AccountType = "CREDIT"
)

// AccountSubtype segue os valores de subtype da Pluggy.
type AccountSubtype string

const (
	AccountSubtypeChecking   AccountSubtype = "CHECKING_ACCOUNT"
	AccountSubtypeSavings    AccountSubtype = "SAVINGS_ACCOUNT"
	AccountSubtypeCreditCard AccountSubtype = "CREDIT_CARD"
)
