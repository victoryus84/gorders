package models

import (
	"time"

	"gorm.io/gorm"
)

// ********** VoucherTheme - Designul paginii destinatarului (RU/RO/EN) **********
type VoucherTheme struct {
	gorm.Model
	UUIDModel      `gorm:"embedded"`
	Code           string `gorm:"type:varchar(30);uniqueIndex;not null"`
	NameRo         string `gorm:"type:varchar(100);not null"`
	NameRu         string `gorm:"type:varchar(100);not null"`
	NameEn         string `gorm:"type:varchar(100);not null"`
	BackgroundURL  string `gorm:"type:varchar(255)"`
	PrimaryColor   string `gorm:"type:varchar(20);default:'#10b981'"`
	SecondaryColor string `gorm:"type:varchar(20);default:'#064e3b'"`
	CustomTextRo   string `gorm:"type:text"`
	CustomTextRu   string `gorm:"type:text"`
	CustomTextEn   string `gorm:"type:text"`
	IsActive       bool   `gorm:"default:true"`
	IsDefault      bool   `gorm:"default:false"`
}

// ********** VoucherSettings - Regulile globale configurate de Admin **********
type VoucherSettings struct {
	gorm.Model
	MinAmount             float64 `gorm:"type:decimal(10,2);default:200.0"`                // Minim 200 MDL
	MaxAmount             float64 `gorm:"type:decimal(10,2);default:10000.0"`              // Maxim 10.000 MDL
	AmountStep            float64 `gorm:"type:decimal(10,2);default:100.0"`               // Rotunjire la 00 (pas 100)
	SplitMinVoucherAmount float64 `gorm:"type:decimal(10,2);default:2000.0"` // Fracționare de la 2000 MDL
	SplitMinSpendAmount   float64 `gorm:"type:decimal(10,2);default:1000.0"`   // Retragere minimă 1000 MDL
	DefaultValidityDays   int     `gorm:"default:365"`
	ConfirmTimeoutMinutes int     `gorm:"default:5"`
	CancelWindowMinutes   int     `gorm:"default:5"` // Fereastră anulare de către partener (5 min)
	RequireLinkPassword   bool    `gorm:"default:false"`
}

// ********** Voucher - Voucherul cadou universal **********
type Voucher struct {
	gorm.Model
	UUIDModel        `gorm:"embedded"`
	Token            string               `gorm:"type:varchar(64);uniqueIndex;not null"` // Token unic pentru link (/gift/:token)
	Code             string               `gorm:"type:varchar(20);uniqueIndex;not null"`  // Codul din QR
	PinCode          string               `gorm:"type:varchar(10);not null"`          // PIN pentru introducere manuală
	LinkPasswordHash string               `gorm:"type:varchar(255)"`
	HasLinkPassword  bool                 `gorm:"default:false"`
	InitialAmount    float64              `gorm:"type:decimal(10,2);not null"`
	RemainingBalance float64              `gorm:"type:decimal(10,2);not null"`
	CurrencyID       uint                 `gorm:"not null"`
	Currency         Currency             `gorm:"foreignKey:CurrencyID;references:ID"`
	ThemeID          *uint
	Theme            *VoucherTheme        `gorm:"foreignKey:ThemeID;references:ID"`
	BuyerName        string               `gorm:"type:varchar(100)"`
	BuyerEmail       string               `gorm:"type:varchar(120);index"`
	BuyerPhone       string               `gorm:"type:varchar(30);index"`
	PaymentRef       string               `gorm:"type:varchar(100);index"`
	RecipientName    string               `gorm:"type:varchar(100)"`
	RecipientPhone   string               `gorm:"type:varchar(30);index"`
	GreetingMessage  string               `gorm:"type:text"`
	Language         string               `gorm:"type:varchar(5);default:'ro'"`
	Status           string               `gorm:"type:varchar(25);default:'pending_payment';index"` // pending_payment, active, partially_used, depleted, expired, blocked, refunded
	ExpiresAt        time.Time            `gorm:"not null;index"`
	Transactions     []VoucherTransaction `gorm:"foreignKey:VoucherID"`
}

// ********** VoucherTransaction - Retragerile (fracționare) și decontările **********
type VoucherTransaction struct {
	gorm.Model
	UUIDModel          `gorm:"embedded"`
	VoucherID          uint               `gorm:"not null;index"`
	Voucher            Voucher            `gorm:"foreignKey:VoucherID;references:ID"`
	ClientID           uint               `gorm:"not null;index"` // Partenerul (Client cu IsPartner=true)
	Client             Client             `gorm:"foreignKey:ClientID;references:ID"`
	ClientAddressID    *uint              `gorm:"index"`          // Filiala/magazinul exact unde s-a scanat
	ClientAddress      *ClientAddress     `gorm:"foreignKey:ClientAddressID;references:ID"`
	CashierUserID      *uint              `gorm:"index"`
	Amount             float64            `gorm:"type:decimal(10,2);not null"`
	BalanceBefore      float64            `gorm:"type:decimal(10,2);not null"`
	BalanceAfter       float64            `gorm:"type:decimal(10,2);not null"`
	ConfirmationMethod string             `gorm:"type:varchar(20);default:'web_link'"` // web_link, sms_code
	SmsCodeHash        string             `gorm:"type:varchar(255)"`
	Status             string             `gorm:"type:varchar(25);default:'pending_confirmation';index"` // pending_confirmation, completed, cancelled, expired
	ConfirmExpiresAt   time.Time          `gorm:"not null"`
	ConfirmedAt        *time.Time
	CancellableUntil   *time.Time
	CancelledAt        *time.Time
	PayoutStatus       string             `gorm:"type:varchar(20);default:'unpaid';index"` // unpaid, paid, disputed
	BankAccountID      *uint              `gorm:"index"`                                   // Contul IBAN din ClientBankAccount
	BankAccount        *ClientBankAccount `gorm:"foreignKey:BankAccountID;references:ID"`
	PayoutReceiptURL   string             `gorm:"type:varchar(255)"`
	PaidAt             *time.Time
	PaidByAdminID      *uint
}

// ********** VoucherAuditLog - Jurnalul complet de audit al acțiunilor **********
type VoucherAuditLog struct {
	gorm.Model
	VoucherID     *uint  `gorm:"index"`
	TransactionID *uint  `gorm:"index"`
	ClientID      *uint  `gorm:"index"`
	ActorType     string `gorm:"type:varchar(20);not null"` // buyer, recipient, partner, admin, system
	ActorID       *uint
	Action        string `gorm:"type:varchar(50);not null;index"`
	Details       string `gorm:"type:text"`
	IPAddress     string `gorm:"type:varchar(45)"`
}