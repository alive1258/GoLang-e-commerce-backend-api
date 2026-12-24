package main

import (
	"context"
	"log"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/alive1258/commercecore/internal/config"
	"github.com/alive1258/commercecore/internal/database"
	"github.com/alive1258/commercecore/internal/modules/auth"
	"github.com/alive1258/commercecore/internal/modules/categories"
	"github.com/alive1258/commercecore/internal/modules/inventory"
	"github.com/alive1258/commercecore/internal/modules/products"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	db, err := database.NewPostgres(cfg.DB)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	ctx := context.Background()

	// Seed admin user.
	hash, _ := bcrypt.GenerateFromPassword([]byte("Admin@12345"), bcrypt.DefaultCost)
	admin := &auth.User{
		ID:           uuid.New(),
		Name:         "Admin",
		Email:        "admin@commercecore.local",
		PasswordHash: string(hash),
		Role:         auth.RoleAdmin,
		Status:       "active",
	}
	if err := db.WithContext(ctx).Create(admin).Error; err != nil {
		log.Printf("admin seed skipped: %v", err)
	}

	// Seed category.
	catRepo := categories.NewRepository(db, nil)
	cat, err := catRepo.FindBySlug(ctx, "electronics")
	if err != nil {
		c := &categories.Category{
			ID:   uuid.New(),
			Name: "Electronics",
			Slug: "electronics",
		}
		if err := catRepo.Create(ctx, c); err != nil {
			log.Fatalf("category seed: %v", err)
		}
		cat = c
	}

	// Seed product with a variant and inventory.
	prodRepo := products.NewRepository(db, nil)
	p, err := prodRepo.FindBySlug(ctx, "wireless-headphones")
	if err != nil {
		np := &products.Product{
			ID:          uuid.New(),
			CategoryID:  &cat.ID,
			Name:        "Wireless Headphones",
			Slug:        "wireless-headphones",
			Description: "High-quality wireless headphones",
			Status:      "active",
		}
		if err := prodRepo.Create(ctx, np); err != nil {
			log.Fatalf("product seed: %v", err)
		}
		v := &products.ProductVariant{
			ID:        uuid.New(),
			ProductID: np.ID,
			SKU:       "WH-001",
			Price:     89.99,
		}
		if err := prodRepo.CreateVariant(ctx, v); err != nil {
			log.Fatalf("variant seed: %v", err)
		}
		invRepo := inventory.NewRepository(db)
		if _, err := invRepo.Adjust(ctx, v.ID.String(), 100, "initial stock"); err != nil {
			log.Printf("inventory seed: %v", err)
		}
	}

	log.Println("Seed complete.")
}