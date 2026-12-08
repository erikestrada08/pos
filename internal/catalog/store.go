package catalog

import (
	"context"
	"database/sql"
	"fmt"

	"pos/internal/database"
)

const (
	selectActiveCategories = `
		SELECT id, name
		FROM category
		WHERE deleted_at IS NULL
		ORDER BY sort_order, name`

	selectProductColumns = `
		SELECT id, category_id, barcode, name, short_name, price, icon, tone, image_path
		FROM product
		WHERE deleted_at IS NULL`

	selectActiveProducts = selectProductColumns + `
		ORDER BY id`

	selectActiveProductsByIDs = selectProductColumns + `
		AND id IN (%s)`

	selectSuggestionsByProductIDs = `
		SELECT product_suggestion.product_id, product_suggestion.suggested_product_id
		FROM product_suggestion
		JOIN product ON product.id = product_suggestion.suggested_product_id AND product.deleted_at IS NULL
		WHERE product_suggestion.product_id IN (%s)
		ORDER BY product_suggestion.product_id, product_suggestion.sort_order`
)

type Store struct {
	database *sql.DB
}

func NewStore(database *sql.DB) *Store {
	return &Store{database: database}
}

func (store *Store) FindActiveCategories(ctx context.Context) ([]Category, error) {
	rows, err := store.database.QueryContext(ctx, selectActiveCategories)
	if err != nil {
		return nil, fmt.Errorf("find active categories: %w", err)
	}
	defer rows.Close()
	return scanCategories(rows)
}

func (store *Store) FindActiveProducts(ctx context.Context) ([]Product, error) {
	rows, err := store.database.QueryContext(ctx, selectActiveProducts)
	if err != nil {
		return nil, fmt.Errorf("find active products: %w", err)
	}
	defer rows.Close()
	return scanProducts(rows)
}

func (store *Store) FindActiveProductsByIDs(ctx context.Context, productIDs []ProductID) ([]Product, error) {
	if len(productIDs) == 0 {
		return []Product{}, nil
	}
	query := fmt.Sprintf(selectActiveProductsByIDs, database.Placeholders(len(productIDs)))
	rows, err := store.database.QueryContext(ctx, query, database.Arguments(productIDs)...)
	if err != nil {
		return nil, fmt.Errorf("find active products by ids: %w", err)
	}
	defer rows.Close()
	return scanProducts(rows)
}

func (store *Store) FindSuggestionsByProductIDs(ctx context.Context, productIDs []ProductID) ([]ProductSuggestion, error) {
	if len(productIDs) == 0 {
		return []ProductSuggestion{}, nil
	}
	query := fmt.Sprintf(selectSuggestionsByProductIDs, database.Placeholders(len(productIDs)))
	rows, err := store.database.QueryContext(ctx, query, database.Arguments(productIDs)...)
	if err != nil {
		return nil, fmt.Errorf("find product suggestions: %w", err)
	}
	defer rows.Close()
	return scanSuggestions(rows)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanCategories(rows *sql.Rows) ([]Category, error) {
	categories := []Category{}
	for rows.Next() {
		var category Category
		if err := rows.Scan(&category.ID, &category.Name); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		categories = append(categories, category)
	}
	return categories, rows.Err()
}

func scanProduct(row rowScanner) (Product, error) {
	var product Product
	err := row.Scan(
		&product.ID, &product.CategoryID, &product.Barcode, &product.Name, &product.ShortName,
		&product.Price, &product.Icon, &product.Tone, &product.ImagePath,
	)
	return product, err
}

func scanProducts(rows *sql.Rows) ([]Product, error) {
	products := []Product{}
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, product)
	}
	return products, rows.Err()
}

func scanSuggestions(rows *sql.Rows) ([]ProductSuggestion, error) {
	suggestions := []ProductSuggestion{}
	for rows.Next() {
		var suggestion ProductSuggestion
		if err := rows.Scan(&suggestion.ProductID, &suggestion.SuggestedProductID); err != nil {
			return nil, fmt.Errorf("scan product suggestion: %w", err)
		}
		suggestions = append(suggestions, suggestion)
	}
	return suggestions, rows.Err()
}
