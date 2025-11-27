package services

import (
	"fmt"
	"time"

	"inventory-mgt-system/dto"
	"inventory-mgt-system/models"
	"inventory-mgt-system/repositories"
)

type ProductService struct {
	repo *repositories.ProductRepository
}

func NewProductService(repo *repositories.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (ps *ProductService) CreateProduct(createDTO *dto.CreateProductDTO) (*models.Product, error) {
	if createDTO.Name == "" || createDTO.SKU == "" {
		return nil, fmt.Errorf("name and sku are required")
	}

	if createDTO.Price <= 0 {
		return nil, fmt.Errorf("price must be greater than 0")
	}

	productData := map[string]interface{}{
		"name":       createDTO.Name,
		"sku":        createDTO.SKU,
		"price":      createDTO.Price,
		"created_at": time.Now().UTC(),
	}

	return ps.repo.CreateProduct(productData)
}

func (ps *ProductService) GetAllProducts() ([]models.Product, error) {
	return ps.repo.GetAllProducts()
}

func (ps *ProductService) GetProductByID(id string) (*models.Product, error) {
	if id == "" {
		return nil, fmt.Errorf("product id is required")
	}

	return ps.repo.GetProductByID(id)
}

func (ps *ProductService) UpdateProduct(id string, updateDTO *dto.UpdateProductDTO) (*models.Product, error) {
	if id == "" {
		return nil, fmt.Errorf("product id is required")
	}

	_, err := ps.repo.GetProductByID(id)
	if err != nil {
		return nil, fmt.Errorf("product not found")
	}

	updates := make(map[string]interface{})
	if updateDTO.Name != "" {
		updates["name"] = updateDTO.Name
	}
	if updateDTO.SKU != "" {
		updates["sku"] = updateDTO.SKU
	}
	if updateDTO.Price > 0 {
		updates["price"] = updateDTO.Price
	}
	updates["updated_at"] = time.Now().UTC()

	return ps.repo.UpdateProduct(id, updates)
}

func (ps *ProductService) DeleteProduct(id string) error {
	if id == "" {
		return fmt.Errorf("product id is required")
	}

	return ps.repo.DeleteProduct(id)
}
