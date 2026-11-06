package seeds

import (
	"fmt"
	"sync"

	"github.com/victoryus84/gorders/internal/logger"
	"github.com/victoryus84/gorders/internal/models"
	"gorm.io/gorm"
)

func RunAllSeeds(db *gorm.DB) {
	seeders := []struct {
		name string
		fn   func(*gorm.DB) error
	}{
		{"ClientTypes", SeedClientTypes},
		{"VatTaxes", SeedVatTaxes},
		{"IncomeTaxes", SeedIncomeTaxes},
		{"Units", SeedUnits},
		{"Channels", SeedChannels},
		{"Currencies", SeedCurrencies},
	}

	var wg sync.WaitGroup
	for _, s := range seeders {
		wg.Add(1)
		go func(name string, f func(*gorm.DB) error) {
			defer wg.Done()
			if err := f(db); err != nil {
				logger.LogError(fmt.Sprintf("Error seeding %s:", name), err)
			}
		}(s.name, s.fn)
	}
	wg.Wait()
}

// SeedClientTypes populates the ClientType table with initial data
func SeedClientTypes(db *gorm.DB) error {
	clientTypes := []models.ClientType{
		{Name: "individual"},
		{Name: "company"},
		{Name: "government"},
		{Name: "ngo"},
		{Name: "other"},
	}

	for _, ct := range clientTypes {
		// Check if it already exists
		var existing models.ClientType
		if err := db.Where("name = ?", ct.Name).First(&existing).Error; err == gorm.ErrRecordNotFound {
			// Insert if not found
			if err := db.Create(&ct).Error; err != nil {
				logger.LogError(fmt.Sprintf("❌ Failed to seed ClientType '%s':", ct.Name), err)
				return err
			}
			logger.LogInfo(fmt.Sprintf("✅ Seeded ClientType: %s\n", ct.Name))
		} else if err != nil {
			return err
		} else {
			logger.LogInfo(fmt.Sprintf("⏭️ ClientType '%s' already exists\n", ct.Name))
		}
	}

	return nil
}

func SeedVatTaxes(db *gorm.DB) error {
	vatTaxes := []models.VatTax{
		{Code: "VAT_20", Name: "VAT 20%", Rate: 20.0, Description: "20-00"},
		{Code: "VAT_10", Name: "VAT 10%", Rate: 10.0, Description: "10-00"},
		{Code: "VAT_8", Name: "VAT 8%", Rate: 8.0, Description: "8-00"},
		{Code: "VAT_6", Name: "VAT 6%", Rate: 6.0, Description: "6-00"},
		{Code: "VAT_5", Name: "VAT 5%", Rate: 5.0, Description: "5-00"},
		{Code: "VAT_0", Name: "VAT 0%", Rate: 0.0, Description: "0-00"},
		{Code: "VAT_EXEMPT", Name: "VAT Exempt", Rate: 0.0, Description: "exempt"},
	}

	for _, vatTax := range vatTaxes {
		// Check if it already exists
		var existing models.VatTax
		if err := db.Where("name = ?", vatTax.Name).First(&existing).Error; err == gorm.ErrRecordNotFound {
			// Insert if not found
			if err := db.Create(&vatTax).Error; err != nil {
				logger.LogError(fmt.Sprintf("❌ Failed to seed VatTax '%s':", vatTax.Name), err)
				return err
			}
			logger.LogInfo(fmt.Sprintf("✅ Seeded VatTax: %s\n", vatTax.Name))
		} else if err != nil {
			return err
		} else {
			logger.LogInfo(fmt.Sprintf("⏭️ VatTax '%s' already exists\n", vatTax.Name))
		}
	}
	return nil
}

func SeedIncomeTaxes(db *gorm.DB) error {
	incomeTaxes := []models.IncomeTax{
		{Code: "INCOME_12", Name: "Income 12%", Rate: 12.0, Description: "12-00"},
		{Code: "INCOME_EXEMPT", Name: "Income Exempt", Rate: 0.0, Description: "exempt"},
	}

	for _, incomeTax := range incomeTaxes {
		// Check if it already exists
		var existing models.IncomeTax
		if err := db.Where("name = ?", incomeTax.Name).First(&existing).Error; err == gorm.ErrRecordNotFound {
			// Insert if not found
			if err := db.Create(&incomeTax).Error; err != nil {
				logger.LogError(fmt.Sprintf("❌ Failed to seed IncomeTax '%s':", incomeTax.Name), err)
				return err
			}
			logger.LogInfo(fmt.Sprintf("✅ Seeded IncomeTax: %s\n", incomeTax.Name))
		} else if err != nil {
			return err
		} else {
			logger.LogInfo(fmt.Sprintf("⏭️ IncomeTax '%s' already exists\n", incomeTax.Name))
		}
	}
	return nil
}

func SeedUnits(db *gorm.DB) error {
	units := []models.Unit{
		{Code: "BUC", Name: "buc", Description: "bucată"},
		{Code: "KG", Name: "kg", Description: "kilogram"},
		{Code: "M", Name: "m", Description: "metru"},
		{Code: "L", Name: "l", Description: "litru"},
		{Code: "SET", Name: "set", Description: "set"},
		{Code: "PET", Name: "pet", Description: "plastic"},
		{Code: "T", Name: "t", Description: "tonă"},
	}

	for _, unit := range units {
		// Check if it already exists
		var existing models.Unit
		if err := db.Where("name = ?", unit.Name).First(&existing).Error; err == gorm.ErrRecordNotFound {
			// Insert if not found
			if err := db.Create(&unit).Error; err != nil {
				logger.LogError(fmt.Sprintf("❌ Failed to seed Unit '%s':", unit.Name), err)
				return err
			}
			logger.LogInfo(fmt.Sprintf("✅ Seeded Unit: %s\n", unit.Name))
		} else if err != nil {
			return err
		} else {
			logger.LogInfo(fmt.Sprintf("⏭️ Unit '%s' already exists\n", unit.Name))
		}
	}
	return nil
}

func SeedChannels(db *gorm.DB) error {
	channels := []models.Channel{
		{Name: "online", Description: "Online sales channel"},
		{Name: "retail", Description: "Retail store sales channel"},
		{Name: "wholesale", Description: "Wholesale sales channel"},
		{Name: "direct", Description: "Direct sales channel"},
	}

	for _, channel := range channels {
		// Check if it already exists
		var existing models.Channel
		if err := db.Where("name = ?", channel.Name).First(&existing).Error; err == gorm.ErrRecordNotFound {
			// Insert if not found
			if err := db.Create(&channel).Error; err != nil {
				logger.LogError(fmt.Sprintf("❌ Failed to seed Channel '%s':", channel.Name), err)
				return err
			}
			logger.LogInfo(fmt.Sprintf("✅ Seeded Channel: %s\n", channel.Name))
		} else if err != nil {
			return err
		} else {
			logger.LogInfo(fmt.Sprintf("⏭️ Channel '%s' already exists\n", channel.Name))
		}
	}
	return nil
}


func SeedCurrencies(db *gorm.DB) error {
	currencies := []models.Currency{
		{Code: "MDL", Name: "Leu moldovenesc", Description: "Moldovan Leu", Symbol: "L", IsBase: true},
		{Code: "USD", Name: "Dollar american", Description: "United States Dollar", Symbol: "$"},
		{Code: "EUR", Name: "Euro", Description: "European Union Euro", Symbol: "€"},
		{Code: "RON", Name: "Leu românesc", Description: "Romanian Leu", Symbol: "L"},
	}

	for _, currency := range currencies {
		// Check if it already exists
		var existing models.Currency
		if err := db.Where("name = ?", currency.Name).First(&existing).Error; err == gorm.ErrRecordNotFound {
			// Insert if not found
			if err := db.Create(&currency).Error; err != nil {
				logger.LogError(fmt.Sprintf("❌ Failed to seed Currency '%s':", currency.Name), err)
				return err
			}
			logger.LogInfo(fmt.Sprintf("✅ Seeded Currency: %s\n", currency.Name))
		} else if err != nil {
			return err
		} else {
			logger.LogInfo(fmt.Sprintf("⏭️ Currency '%s' already exists\n", currency.Name))
		}
	}
	return nil
}