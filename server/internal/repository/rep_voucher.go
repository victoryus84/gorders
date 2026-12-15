package repository

import (
	"errors"
	"time"

	"github.com/victoryus84/gorders/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrVoucherNotFound      = errors.New("voucherul nu a fost găsit")
	ErrVoucherNotActive     = errors.New("voucherul nu este activ sau a expirat")
	ErrInsufficientBalance  = errors.New("sold insuficient pe voucher")
	ErrTxNotPending         = errors.New("tranzacția nu mai așteaptă confirmare sau a expirat")
	ErrCancelWindowExpired  = errors.New("fereastra de 5 minute pentru anulare a expirat")
)

// 1. INTERFAȚA PUBLICĂ
type VoucherRepository interface {
	// Setări și teme
	GetSettings() (*models.VoucherSettings, error)
	UpdateSettings(settings *models.VoucherSettings) error
	GetThemeIDMap() (map[string]uint, error)
	GetActiveThemes() ([]models.VoucherTheme, error)

	// Gestiune Vouchere
	CreateVoucher(voucher *models.Voucher) error
	ActivateVoucherAfterPayment(token, paymentRef string) (*models.Voucher, error)
	FindVoucherByToken(token string) (*models.Voucher, error)
	FindVoucherByCodeOrPin(code, pin string) (*models.Voucher, error)
	UpdateVoucherStatus(voucherID uint, status string) error

	// Flux tranzacțional (Inițiere -> Confirmare -> Anulare în 5 min)
	CreatePendingTransaction(tx *models.VoucherTransaction) error
	FindPendingTransactionByToken(token string) (*models.VoucherTransaction, error)
	ConfirmTransactionAtomic(txUUID string) (*models.VoucherTransaction, error)
	CancelTransactionAtomic(txUUID string, partnerClientID uint) (*models.VoucherTransaction, error)

	// Decontări Admin <-> Partener și Audit
	GetTransactionsByPartner(partnerClientID uint, payoutStatus string) ([]models.VoucherTransaction, error)
	UpdatePayoutStatus(txID uint, status string, bankAccountID *uint, receiptURL string, adminID *uint) error
	CreateAuditLog(entry *models.VoucherAuditLog) error
}

// 2. STRUCTURA PRIVATĂ
type voucherRepository struct {
	db *gorm.DB
}

// 3. CONSTRUCTORUL UBER FX (returnează interfața, fără pointer)
func NewVoucherRepository(db *gorm.DB) VoucherRepository {
	return &voucherRepository{db: db}
}

// 4. IMPLEMENTĂRI

func (rep *voucherRepository) GetSettings() (*models.VoucherSettings, error) {
	var settings models.VoucherSettings
	err := rep.db.FirstOrCreate(&settings, models.VoucherSettings{
		Model: gorm.Model{ID: 1},
	}).Error
	return &settings, err
}

func (rep *voucherRepository) UpdateSettings(settings *models.VoucherSettings) error {
	return rep.db.Save(settings).Error
}

func (rep *voucherRepository) GetThemeIDMap() (map[string]uint, error) {
	return loadCodeIDMap(rep.db, &models.VoucherTheme{})
}

func (rep *voucherRepository) GetActiveThemes() ([]models.VoucherTheme, error) {
	var themes []models.VoucherTheme
	err := rep.db.Where("is_active = ?", true).Find(&themes).Error
	return themes, err
}

func (rep *voucherRepository) CreateVoucher(voucher *models.Voucher) error {
	return rep.db.Create(voucher).Error
}

func (rep *voucherRepository) ActivateVoucherAfterPayment(token, paymentRef string) (*models.Voucher, error) {
	var voucher models.Voucher
	err := rep.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("token = ?", token).First(&voucher).Error; err != nil {
			return err
		}
		if voucher.Status != "pending_payment" {
			return nil // Idempotent: webhook-ul băncii poate veni de 2 ori
		}
		voucher.Status = "active"
		voucher.PaymentRef = paymentRef
		return tx.Save(&voucher).Error
	})
	return &voucher, err
}

func (rep *voucherRepository) FindVoucherByToken(token string) (*models.Voucher, error) {
	var voucher models.Voucher
	err := rep.db.
		Preload("Currency").
		Preload("Theme").
		Preload("Transactions", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("Transactions.Client").
		Where("token = ?", token).
		First(&voucher).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrVoucherNotFound
	}
	return &voucher, err
}

func (rep *voucherRepository) FindVoucherByCodeOrPin(code, pin string) (*models.Voucher, error) {
	var voucher models.Voucher
	q := rep.db.Preload("Currency")
	if code != "" {
		q = q.Where("code = ?", code)
	} else {
		q = q.Where("pin_code = ?", pin)
	}
	err := q.First(&voucher).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrVoucherNotFound
	}
	return &voucher, err
}

func (rep *voucherRepository) UpdateVoucherStatus(voucherID uint, status string) error {
	return rep.db.Model(&models.Voucher{}).Where("id = ?", voucherID).Update("status", status).Error
}

func (rep *voucherRepository) CreatePendingTransaction(tx *models.VoucherTransaction) error {
	return rep.db.Create(tx).Error
}

func (rep *voucherRepository) FindPendingTransactionByToken(token string) (*models.VoucherTransaction, error) {
	var vtx models.VoucherTransaction
	err := rep.db.
		Joins("JOIN vouchers ON vouchers.id = voucher_transactions.voucher_id").
		Preload("Client").
		Where("vouchers.token = ? AND voucher_transactions.status = ? AND voucher_transactions.confirm_expires_at > ?",
			token, "pending_confirmation", time.Now()).
		Order("voucher_transactions.created_at DESC").
		First(&vtx).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &vtx, err
}

// ConfirmTransactionAtomic scade soldul și marchează tranzacția ca finalizată într-o singură tranzacție blocată
func (rep *voucherRepository) ConfirmTransactionAtomic(txUUID string) (*models.VoucherTransaction, error) {
	var vtx models.VoucherTransaction
	settings, err := rep.GetSettings()
	if err != nil {
		return nil, err
	}

	err = rep.db.Transaction(func(dbTx *gorm.DB) error {
		if err := dbTx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ?", txUUID).First(&vtx).Error; err != nil {
			return err
		}

		if vtx.Status != "pending_confirmation" || time.Now().After(vtx.ConfirmExpiresAt) {
			return ErrTxNotPending
		}

		var voucher models.Voucher
		if err := dbTx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&voucher, vtx.VoucherID).Error; err != nil {
			return err
		}

		if (voucher.Status != "active" && voucher.Status != "partially_used") || time.Now().After(voucher.ExpiresAt) {
			return ErrVoucherNotActive
		}
		if voucher.RemainingBalance < vtx.Amount {
			return ErrInsufficientBalance
		}

		now := time.Now()
		cancelDeadline := now.Add(time.Duration(settings.CancelWindowMinutes) * time.Minute)

		vtx.BalanceBefore = voucher.RemainingBalance
		vtx.BalanceAfter = voucher.RemainingBalance - vtx.Amount
		vtx.Status = "completed"
		vtx.ConfirmedAt = &now
		vtx.CancellableUntil = &cancelDeadline

		voucher.RemainingBalance = vtx.BalanceAfter
		if voucher.RemainingBalance == 0 {
			voucher.Status = "depleted"
		} else {
			voucher.Status = "partially_used"
		}

		if err := dbTx.Save(&voucher).Error; err != nil {
			return err
		}
		return dbTx.Save(&vtx).Error
	})

	return &vtx, err
}

// CancelTransactionAtomic permite partenerului să anuleze operațiunea în fereastra de 5 minute
func (rep *voucherRepository) CancelTransactionAtomic(txUUID string, partnerClientID uint) (*models.VoucherTransaction, error) {
	var vtx models.VoucherTransaction

	err := rep.db.Transaction(func(dbTx *gorm.DB) error {
		if err := dbTx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("uuid = ? AND client_id = ?", txUUID, partnerClientID).First(&vtx).Error; err != nil {
			return err
		}

		if vtx.Status != "completed" || vtx.CancellableUntil == nil || time.Now().After(*vtx.CancellableUntil) {
			return ErrCancelWindowExpired
		}

		var voucher models.Voucher
		if err := dbTx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&voucher, vtx.VoucherID).Error; err != nil {
			return err
		}

		now := time.Now()
		vtx.Status = "cancelled"
		vtx.CancelledAt = &now

		voucher.RemainingBalance += vtx.Amount
		if voucher.RemainingBalance == voucher.InitialAmount {
			voucher.Status = "active"
		} else {
			voucher.Status = "partially_used"
		}

		if err := dbTx.Save(&voucher).Error; err != nil {
			return err
		}
		return dbTx.Save(&vtx).Error
	})

	return &vtx, err
}

func (rep *voucherRepository) GetTransactionsByPartner(partnerClientID uint, payoutStatus string) ([]models.VoucherTransaction, error) {
	var list []models.VoucherTransaction
	q := rep.db.Preload("Voucher").Preload("ClientAddress").Where("client_id = ? AND status = ?", partnerClientID, "completed")
	if payoutStatus != "" {
		q = q.Where("payout_status = ?", payoutStatus)
	}
	err := q.Order("confirmed_at DESC").Find(&list).Error
	return list, err
}

func (rep *voucherRepository) UpdatePayoutStatus(txID uint, status string, bankAccountID *uint, receiptURL string, adminID *uint) error {
	updates := map[string]interface{}{
		"payout_status": status,
	}
	if status == "paid" {
		now := time.Now()
		updates["bank_account_id"] = bankAccountID
		updates["payout_receipt_url"] = receiptURL
		updates["paid_at"] = &now
		updates["paid_by_admin_id"] = adminID
	}
	return rep.db.Model(&models.VoucherTransaction{}).Where("id = ?", txID).Updates(updates).Error
}

func (rep *voucherRepository) CreateAuditLog(entry *models.VoucherAuditLog) error {
	return rep.db.Create(entry).Error
}