package repository

import (
	"github.com/victoryus84/gorders/internal/models"
	"gorm.io/gorm"
)

// 1. Interfața
type VatTaxRepository interface {
	FindVatTaxByID(id uint) (*models.VatTax, error)
	GetVatIDMap() (map[string]uint, error)
}

// 2. Structura privată
type vatTaxRepository struct {
	db *gorm.DB
}

// 3. Constructorul pentru Uber Fx
func NewVatTaxRepository(db *gorm.DB) VatTaxRepository {
	return &vatTaxRepository{db: db}
}

func (rep *vatTaxRepository) FindVatTaxByID(id uint) (*models.VatTax, error) {
	var vatTax models.VatTax
	err := rep.db.First(&vatTax, id).Error
	return &vatTax, err
}

// 4. Logica pentru dicționar
func (rep *vatTaxRepository) GetVatIDMap() (map[string]uint, error) {
	return loadCodeIDMap(rep.db, &models.VatTax{})
}