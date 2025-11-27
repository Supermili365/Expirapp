package catalog

import (
	"testing"
	"time"

	"github.com/mordmora/expirapp/internal/domain"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupCatalogTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	if err := db.AutoMigrate(&domain.Product{}); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	return db
}

func TestUpdateStock_PreventsNegativeInventory(t *testing.T) {
	db := setupCatalogTestDB(t)
	repo := NewRepository(db)

	product := domain.Product{
		Name:           "Test Product",
		Price:          10.0,
		ExpirationDate: time.Now().Add(24 * time.Hour),
		Stock:          1,
	}

	assert.NoError(t, db.Create(&product).Error)

	err := repo.UpdateStock(product.ID, -2)

	assert.Error(t, err)

	var stored domain.Product
	assert.NoError(t, db.First(&stored, product.ID).Error)
	assert.Equal(t, 1, stored.Stock)
}

func TestUpdateStock_AllowsExactDepletion(t *testing.T) {
	db := setupCatalogTestDB(t)
	repo := NewRepository(db)

	product := domain.Product{
		Name:           "Test Product",
		Price:          10.0,
		ExpirationDate: time.Now().Add(24 * time.Hour),
		Stock:          2,
	}

	assert.NoError(t, db.Create(&product).Error)

	err := repo.UpdateStock(product.ID, -2)

	assert.NoError(t, err)

	var stored domain.Product
	assert.NoError(t, db.First(&stored, product.ID).Error)
	assert.Equal(t, 0, stored.Stock)
}
