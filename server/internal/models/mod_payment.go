package models

import (
	"time"

	"gorm.io/gorm"
)

// ********** Payment - Tranzacții de plată online (MAIB e-Commerce) **********
type Payment struct {
	gorm.Model
	UUIDModel      `gorm:"embedded"`
	Provider       string     `gorm:"type:varchar(20);default:'maib';not null;index"`
	PayID          string     `gorm:"type:varchar(64);uniqueIndex"`          // ID-ul tranzacției asignat de MAIB
	OrderReference string     `gorm:"type:varchar(64);not null;index"`       // orderId trimis la MAIB (ex: Voucher.Token)
	VoucherID      *uint      `gorm:"index"`                                 // Legătură opțională către Voucher
	Voucher        *Voucher   `gorm:"foreignKey:VoucherID;references:ID"`
	OrderID        *uint      `gorm:"index"`                                 // Rezervat pentru viitoarele comenzi (Orders)
	Amount         float64    `gorm:"type:decimal(10,2);not null"`
	CurrencyID     uint       `gorm:"not null"`
	Currency       Currency   `gorm:"foreignKey:CurrencyID;references:ID"`
	Status         string     `gorm:"type:varchar(25);default:'pending';index"` // pending, ok, failed, declined, refunded
	StatusCode     string     `gorm:"type:varchar(20)"`
	StatusMessage  string     `gorm:"type:varchar(255)"`
	RRN            string     `gorm:"type:varchar(32);index"`                // Retrieval Reference Number MAIB
	ApprovalCode   string     `gorm:"type:varchar(32)"`
	CardNumber     string     `gorm:"type:varchar(32)"`                      // Număr card mascat (ex: 510218******1124)
	ThreeDS        string     `gorm:"type:varchar(32)"`                      // AUTHENTICATED etc.
	PayURL         string     `gorm:"type:text"`                             // Link-ul checkout MAIB
	RawCallback    string     `gorm:"type:text"`                             // Payload-ul brut primit la webhook (audit)
	PaidAt         *time.Time
}