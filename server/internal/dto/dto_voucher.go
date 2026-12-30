package dto

import "time"

// --- REQUEST DTOs ---

// CheckoutVoucherRequest - trimis de pe site la cumpărarea unui voucher (200..10.000 MDL, multiplu de 100)
type CheckoutVoucherRequest struct {
	Amount          float64 `json:"amount" binding:"required"`
	CurrencyCode    string  `json:"currency_code"` // default "MDL"
	ThemeCode       string  `json:"theme_code"`
	BuyerName       string  `json:"buyer_name" binding:"required"`
	BuyerEmail      string  `json:"buyer_email" binding:"required,email"`
	BuyerPhone      string  `json:"buyer_phone" binding:"required"`
	RecipientName   string  `json:"recipient_name"`
	RecipientPhone  string  `json:"recipient_phone"` // obligatoriu dacă se folosește confirmarea prin SMS
	GreetingMessage string  `json:"greeting_message"`
	Language        string  `json:"language"` // "ro","ru","en"
	ProtectWithPin  bool    `json:"protect_with_pin"`
}

// InitiateSpendRequest - trimis de partener la scanarea QR sau introducerea PIN-ului
type InitiateSpendRequest struct {
	Code               string  `json:"code"`     // codul din QR
	PinCode            string  `json:"pin_code"` // sau PIN-ul introdus manual
	Amount             float64 `json:"amount" binding:"required"`
	ClientAddressID    *uint   `json:"client_address_id"`
	ConfirmationMethod string  `json:"confirmation_method"` // "web_link" sau "sms_code"
}

// ConfirmSpendRequest - confirmarea retragerii de către destinatar (pe link sau prin cod SMS)
type ConfirmSpendRequest struct {
	TransactionUUID string `json:"transaction_uuid" binding:"required"`
	SmsCode         string `json:"sms_code"` // completat doar dacă ConfirmationMethod == "sms_code"
}

// MarkPayoutPaidRequest - folosit de Admin când atașează chitanța de transfer către partener
type MarkPayoutPaidRequest struct {
	BankAccountID    uint   `json:"bank_account_id" binding:"required"`
	PayoutReceiptURL string `json:"payout_receipt_url" binding:"required"`
}

// --- RESPONSE DTOs (pentru Web și Flutter, în snake_case) ---

type VoucherPublicResponse struct {
	Token            string                      `json:"token,omitempty"`
	Code             string                      `json:"code"`
	PinCode          string                      `json:"pin_code,omitempty"`
	HasLinkPassword  bool                        `json:"has_link_password"`
	InitialAmount    float64                     `json:"initial_amount"`
	RemainingBalance float64                     `json:"remaining_balance"`
	CurrencyCode     string                      `json:"currency_code"`
	RecipientName    string                      `json:"recipient_name"`
	GreetingMessage  string                      `json:"greeting_message"`
	Language         string                      `json:"language"`
	Status           string                      `json:"status"`
	ExpiresAt        time.Time                   `json:"expires_at"`
	CanSplit         bool                        `json:"can_split"`
	MinSpendAmount   float64                     `json:"min_spend_amount"`
	PendingTx        *VoucherTransactionSummary  `json:"pending_transaction,omitempty"`
	History          []VoucherTransactionSummary `json:"history"`
	ThemeCode      	 string 					 `json:"theme_code,omitempty"`
	PrimaryColor   	 string 					 `json:"primary_color,omitempty"`
	SecondaryColor 	 string 					 `json:"secondary_color,omitempty"`
}

type VoucherTransactionSummary struct {
	UUID               string     `json:"uuid"`
	PartnerName        string     `json:"partner_name"`
	Amount             float64    `json:"amount"`
	BalanceAfter       float64    `json:"balance_after"`
	ConfirmationMethod string     `json:"confirmation_method"`
	Status             string     `json:"status"`
	PayoutStatus       string     `json:"payout_status"`
	ConfirmExpiresAt   time.Time  `json:"confirm_expires_at"`
	ConfirmedAt        *time.Time `json:"confirmed_at,omitempty"`
	CancellableUntil   *time.Time `json:"cancellable_until,omitempty"`
}