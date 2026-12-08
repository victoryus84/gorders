package service

import (
	"github.com/victoryus84/gorders/internal/models"
	"github.com/victoryus84/gorders/internal/repository"
)

// 1. INTERFAȚA PUBLICĂ
type CurrencyService interface {
	FindAll() ([]models.Currency, error)
}

// 2. STRUCTURA PRIVATĂ
type crySvc struct {
	rep repository.CurrencyRepository
}

func NewCurrencyService(rep repository.CurrencyRepository) CurrencyService {
	return &crySvc{rep: rep}
}

func (svc *crySvc) FindAll() ([]models.Currency, error) {
	return svc.rep.FindAll()
}
