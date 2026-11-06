package repository

import (
	"github.com/victoryus84/gorders/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause" // <-- MAGIC: Obligatoriu pentru salvarea masivă (Upsert)
)

// INTERFAȚA: Asta este exact ce așteaptă ProductService
type ProductRepository interface {
	CreateProduct(product *models.Product) error
	UpsertProductsBatch(items []models.Product, batchSize int) error
	FindProductGroupByID(id uint) (*models.ProductGroup, error)
	FindProductByID(id uint) (*models.Product, error)
	FindProductsByQuery(query string) ([]models.Product, error)
	GetAllProducts() ([]models.Product, error)
	// Group product methods
	CreateProductGroup(group *models.ProductGroup) error
	UpsertProductGroup(group *models.ProductGroup) error
	GetAllProductGroups() ([]models.ProductGroup, error)
	GetGroupIDMap() (map[string]uint, error)
	// Price product methods
	GetProductIDMap() (map[string]uint, error)
	GetPriceTypeIDMap() (map[string]uint, error)
	UpsertPriceType(priceType *models.PriceType) error
	UpsertProductPrice(price *models.PriceProduct) error
}

// STRUCTURA
type productRepository struct {
	db *gorm.DB
}

// CONSTRUCTORUL (Observă că returnează interfața ProductRepository)
func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

// ==========================================
// METODELE
// ==========================================

func (rep *productRepository) CreateProduct(product *models.Product) error {
	return rep.db.Create(product).Error
}

func (rep *productRepository) FindProductGroupByID(id uint) (*models.ProductGroup, error) {
	var group models.ProductGroup
	err := rep.db.First(&group, id).Error
	return &group, err
}

func (rep *productRepository) FindProductByID(id uint) (*models.Product, error) {
	var product models.Product
	err := rep.db.First(&product, id).Error
	return &product, err
}

func (rep *productRepository) FindProductsByQuery(query string) ([]models.Product, error) {
	if len(query) < 3 {
		return []models.Product{}, nil
	}
	var products []models.Product

	// Acum căutăm doar prin câmpurile reale ale produsului!
	err := rep.db.
		Where("name ILIKE ? OR code ILIKE ? OR article ILIKE ?",
			"%"+query+"%", "%"+query+"%", "%"+query+"%").
		Limit(50).Find(&products).Error
	return products, err
}

func (rep *productRepository) UpsertProductsBatch(items []models.Product, batchSize int) error {
	if len(items) == 0 {
		return nil
	}

	// clause.OnConflict spune bazei de date: "Dacă există deja acest cod (Code), fă-i update la restul datelor!"
	return rep.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}}, // Asigură-te că tabela ta are constrângere de unicitate pe coloana 'code'
		UpdateAll: true,
	}).CreateInBatches(items, batchSize).Error
}

func (rep *productRepository) GetAllProducts() ([]models.Product, error) {
	var products []models.Product

	// Preload("ProductGroup") populează structura p.ProductGroup cu datele reale din BD
	err := rep.db.
		Preload("ProductGroup").
		Preload("Unit").   // Opțional: dacă vrei să trimiți și numele unității (ex: "Buc")
		Preload("VatTax"). // Opțional: dacă vrei valoarea TVA-ului
		Find(&products).Error

	return products, err
}

// ==========================================
// METODE SPECIFICE PENTRU GRUPURI
// ==========================================
func (rep *productRepository) CreateProductGroup(group *models.ProductGroup) error {
	return rep.db.Create(group).Error
}

func (rep *productRepository) UpsertProductGroup(group *models.ProductGroup) error {
	return rep.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		DoUpdates: clause.AssignmentColumns([]string{"name"}),
	}).Create(group).Error
}

func (rep *productRepository) GetGroupIDMap() (map[string]uint, error) {
	var groups []models.ProductGroup
	if err := rep.db.Select("id", "code").Find(&groups).Error; err != nil {
		return nil, err
	}

	groupMap := make(map[string]uint)
	for _, g := range groups {
		groupMap[g.Code] = g.ID
	}
	return groupMap, nil
}

func (rep *productRepository) GetAllProductGroups() ([]models.ProductGroup, error) {
	var groups []models.ProductGroup
	err := rep.db.Find(&groups).Error
	return groups, err
}

// ==========================================
// METODE SPECIFICE PENTRU PRETURI
// ==========================================
func (rep *productRepository) UpsertProductPrice(price *models.PriceProduct) error {
	// Aici folosești ProductID și PriceTypeID pentru constrângerea de unicitate dacă vrei
	// Sau Code, dacă tabela ta PriceProduct are un câmp Code unic trimis de 1C.
	// Presupunând că ai un Code unic:
	return rep.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		DoUpdates: clause.AssignmentColumns([]string{"price"}),
	}).Create(price).Error
}

func (rep *productRepository) UpsertPriceType(priceType *models.PriceType) error {
	// Aceasta este funcția lipsă!
	return rep.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "currency_id", "updated_at"}),
	}).Create(priceType).Error
}

func (rep *productRepository) GetProductIDMap() (map[string]uint, error) {
	var products []models.Product
	if err := rep.db.Select("id", "code").Find(&products).Error; err != nil {
		return nil, err
	}

	productMap := make(map[string]uint)
	for _, p := range products {
		productMap[p.Code] = p.ID
	}
	return productMap, nil
}

func (rep *productRepository) GetPriceTypeIDMap() (map[string]uint, error) {
	var priceTypes []models.PriceType
	if err := rep.db.Select("id", "code").Find(&priceTypes).Error; err != nil {
		return nil, err
	}

	priceTypeMap := make(map[string]uint)
	for _, pt := range priceTypes {
		priceTypeMap[pt.Code] = pt.ID
	}
	return priceTypeMap, nil
}