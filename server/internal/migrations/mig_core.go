package migrations

import (
	"github.com/victoryus84/gorders/internal/models"
)

// GetAllModels returns all models that need to be migrated
func GetAllModels() []interface{} {
	return []interface{}{
		// Reference data
		&models.ClientType{},
		&models.PriceType{},
		&models.Currency{},
		// Main entities
		&models.User{},
		// Client 
		&models.Client{},
		&models.ClientAddress{},
		&models.ClientBankAccount{},
		&models.PartnerProfile{},
		// Contract
		&models.Contract{},
		&models.ContractAddress{},
		// Product
		&models.Product{},
		&models.ProductGroup{},
		&models.VatTax{},
		&models.IncomeTax{},
		&models.Unit{},
		&models.PriceProduct{},
		// Voucher
    	&models.VoucherTheme{},
    	&models.VoucherSettings{},
	    &models.Voucher{},
    	&models.VoucherTransaction{},
    	&models.VoucherAuditLog{},
		// Documents
		&models.Order{},
		&models.OrderItem{},
		// Payment
		&models.Payment{},
	}
}

// TableNameToModel maps database table names to model struct names
func TableNameToModel(tableName string) string {
	tableMap := map[string]string{
		"client_types":       "ClientType",
		"price_types":        "PriceType",
		"currencys":            "Currency",
		"users":              "User",
		"clients":            "Client",
		"client_addresses":   "ClientAddress",
		"contracts":          "Contract",
		"contract_addresses": "ContractAddress",
		"products":           "Product",
		"vat_taxes":          "VatTax",
		"income_taxes":       "IncomeTax",
		"units":              "Unit",
		"price_products":     "PriceProduct",
		"orders":             "Order",
		"order_items":        "OrderItem",
		// Extensii Client
		"client_bank_accounts": "ClientBankAccount",
		"partner_profiles":     "PartnerProfile",
		// Modul Vouchere Cadou
		"voucher_themes":       "VoucherTheme",
		"voucher_settings":     "VoucherSettings",
		"vouchers":             "Voucher",
		"voucher_transactions": "VoucherTransaction",
		"voucher_audit_logs":   "VoucherAuditLog",
	}

	if v, ok := tableMap[tableName]; ok {
		return v
	}
	return tableName
}
