package repository

import (
	"github.com/victoryus84/gorders/internal/models"
	"gorm.io/gorm"
)

type PaymentRepository interface {
	Create(p *models.Payment) error
	FindByPayID(payID string) (*models.Payment, error)
	Update(p *models.Payment) error
}

type paymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) Create(p *models.Payment) error {
	return r.db.Create(p).Error
}

func (r *paymentRepository) FindByPayID(payID string) (*models.Payment, error) {
	var p models.Payment
	err := r.db.Where("pay_id = ?", payID).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *paymentRepository) Update(p *models.Payment) error {
	return r.db.Save(p).Error
}