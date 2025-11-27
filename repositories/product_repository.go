package repositories

import (
	"bytes"
	"encoding/json"
	"fmt"
	"inventory-mgt-system/models"
	"io"
	"net/http"
)

type ProductRepository struct {
	supabaseURL    string
	anonKey        string
	serviceRoleKey string
	httpClient     *http.Client
}

func NewProductRepository(supabaseURL, anonKey, serviceRoleKey string) *ProductRepository {
	return &ProductRepository{
		supabaseURL:    supabaseURL,
		anonKey:        anonKey,
		serviceRoleKey: serviceRoleKey,
		httpClient:     &http.Client{},
	}
}

func (pr *ProductRepository) CreateProduct(product map[string]interface{}) (*models.Product, error) {
	url := fmt.Sprintf("%s/rest/v1/products", pr.supabaseURL)

	body, err := json.Marshal(product)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", pr.serviceRoleKey))
	req.Header.Set("apikey", pr.serviceRoleKey)
	req.Header.Set("Prefer", "return=representation")

	resp, err := pr.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to create product: %s", string(body))
	}

	var createdProducts []models.Product
	if err := json.NewDecoder(resp.Body).Decode(&createdProducts); err != nil {
		return nil, err
	}

	if len(createdProducts) > 0 {
		return &createdProducts[0], nil
	}

	return nil, fmt.Errorf("no product returned from server")
}

func (pr *ProductRepository) GetAllProducts() ([]models.Product, error) {
	url := fmt.Sprintf("%s/rest/v1/products", pr.supabaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", pr.anonKey))
	req.Header.Set("apikey", pr.anonKey)

	resp, err := pr.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch products: %d", resp.StatusCode)
	}

	var products []models.Product
	if err := json.NewDecoder(resp.Body).Decode(&products); err != nil {
		return nil, err
	}

	return products, nil
}

func (pr *ProductRepository) GetProductByID(id string) (*models.Product, error) {
	url := fmt.Sprintf("%s/rest/v1/products?id=eq.%s", pr.supabaseURL, id)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", pr.anonKey))
	req.Header.Set("apikey", pr.anonKey)

	resp, err := pr.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("product not found")
	}

	var products []models.Product
	if err := json.NewDecoder(resp.Body).Decode(&products); err != nil {
		return nil, err
	}

	if len(products) == 0 {
		return nil, fmt.Errorf("product not found")
	}

	return &products[0], nil
}

func (pr *ProductRepository) UpdateProduct(id string, updates map[string]interface{}) (*models.Product, error) {
	url := fmt.Sprintf("%s/rest/v1/products?id=eq.%s", pr.supabaseURL, id)

	body, err := json.Marshal(updates)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("PATCH", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", pr.serviceRoleKey))
	req.Header.Set("apikey", pr.serviceRoleKey)
	req.Header.Set("Prefer", "return=representation")

	resp, err := pr.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to update product: %s", string(body))
	}

	var updatedProducts []models.Product
	if err := json.NewDecoder(resp.Body).Decode(&updatedProducts); err != nil {
		return nil, err
	}

	if len(updatedProducts) > 0 {
		return &updatedProducts[0], nil
	}

	return nil, fmt.Errorf("no product returned from server")
}

func (pr *ProductRepository) DeleteProduct(id string) error {
	url := fmt.Sprintf("%s/rest/v1/products?id=eq.%s", pr.supabaseURL, id)

	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", pr.serviceRoleKey))
	req.Header.Set("apikey", pr.serviceRoleKey)

	resp, err := pr.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete product: %s", string(body))
	}

	return nil
}
