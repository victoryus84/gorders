package repository

import (
	"github.com/victoryus84/gorders/internal/models"
	"gorm.io/gorm"
)

// 1. Interfața pe care o va cere ProductService
type UnitRepository interface {
	FindUnitByID(id uint) (*models.Unit, error)
	GetUnitIDMap() (map[string]uint, error)
}

// 2. Structura privată care ține conexiunea
type unitRepository struct {
	db *gorm.DB
}

// 3. Constructorul pentru Uber Fx
func NewUnitRepository(db *gorm.DB) UnitRepository {
	return &unitRepository{db: db}
}

func (rep *unitRepository) FindUnitByID(id uint) (*models.Unit, error) {
	var unit models.Unit
	err := rep.db.First(&unit, id).Error
	return &unit, err
}

// 4. Logica care aduce dicționarul ultra-rapid
func (rep *unitRepository) GetUnitIDMap() (map[string]uint, error) {
	return loadCodeIDMap(rep.db, &models.Unit{})
}
