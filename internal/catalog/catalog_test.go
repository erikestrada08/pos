package catalog

import (
	"context"
	"errors"
	"slices"
	"testing"

	"pos/internal/database/databasetest"
)

const catalogFixtures = `
	INSERT INTO category (id, name, sort_order, deleted_at) VALUES
		(101, 'Zeta prueba', 1, NULL),
		(102, 'Alfa prueba', 1, NULL),
		(103, 'Primera prueba', 0, NULL),
		(104, 'Eliminada prueba', 0, '2026-01-01T00:00:00.000Z');
	INSERT INTO product (id, category_id, barcode, name, short_name, price, icon, tone, image_path, deleted_at) VALUES
		(101, 101, 'T101', 'Producto 101', 'P101', 12000, 'bottle', 'amber', NULL, NULL),
		(104, 101, 'T104', 'Producto 104', 'P104', 18000, 'box', 'sky', NULL, NULL),
		(105, 101, 'T105', 'Producto 105', 'P105', 4500, 'lid', 'sky', NULL, NULL),
		(106, 101, 'T106', 'Producto 106', 'P106', 9500, 'bag', 'slate', NULL, NULL),
		(107, 101, 'T107', 'Producto 107', 'P107', 6000, 'cup', 'teal', NULL, NULL),
		(108, 101, 'T108', 'Producto 108', 'P108', 8500, 'glove', 'violet', NULL, NULL),
		(109, 101, 'T109', 'Producto 109', 'P109', 4000, 'snow', 'cyan', 'images/hielo.png', NULL),
		(110, 101, 'T110', 'Producto 110', 'P110', 32000, 'drop', 'amber', NULL, NULL),
		(111, 101, 'T111', 'Producto 111', 'P111', 2500, 'shaker', 'stone', NULL, NULL),
		(112, 101, 'T112', 'Producto 112', 'P112', 9800, 'shaker', 'lime', NULL, NULL),
		(113, 101, 'T113', 'Producto eliminado', 'P113', 1000, 'box', 'sky', NULL, '2026-01-01T00:00:00.000Z');
	INSERT INTO product_suggestion (product_id, suggested_product_id, sort_order) VALUES
		(101, 105, 0), (101, 104, 1), (101, 108, 2),
		(109, 106, 0), (109, 107, 1), (109, 113, 2),
		(110, 111, 0), (110, 112, 1);`

func openCatalog(t *testing.T) *Store {
	t.Helper()
	testDatabase := databasetest.OpenMigrated(t)
	databasetest.Exec(t, testDatabase, catalogFixtures)
	return NewStore(testDatabase)
}

func TestSchemaRejectsNegativePriceAndSelfSuggestion(t *testing.T) {
	testDatabase := databasetest.OpenMigrated(t)
	databasetest.Exec(t, testDatabase, catalogFixtures)
	databasetest.ExecExpectingFailure(t, testDatabase,
		`INSERT INTO product (category_id, barcode, name, short_name, price, icon, tone) VALUES (101, 'NEG', 'N', 'N', -1, 'box', 'sky')`)
	databasetest.ExecExpectingFailure(t, testDatabase,
		`INSERT INTO product_suggestion (product_id, suggested_product_id) VALUES (101, 101)`)
}

func TestCategoryIndexSkipsDeletedAndRespectsOrder(t *testing.T) {
	service := NewCategoryService(openCatalog(t))
	service.SetContext(context.Background())
	categories, err := service.Index()
	if err != nil {
		t.Fatalf("index: %v", err)
	}
	fixtureNames := namesOfFixtureCategories(categories)
	expectedNames := []string{"Primera prueba", "Alfa prueba", "Zeta prueba"}
	if !slices.Equal(fixtureNames, expectedNames) {
		t.Fatalf("got %v, want %v", fixtureNames, expectedNames)
	}
}

func namesOfFixtureCategories(categories []CategoryResource) []string {
	names := []string{}
	for _, category := range categories {
		if category.ID < 100 {
			continue
		}
		names = append(names, category.Name)
	}
	return names
}

func TestProductIndexSkipsDeletedAndKeepsImagePath(t *testing.T) {
	service := NewProductService(openCatalog(t))
	service.SetContext(context.Background())
	products, err := service.Index()
	if err != nil {
		t.Fatalf("index: %v", err)
	}
	productByID := map[ProductID]ProductResource{}
	for _, product := range products {
		productByID[product.ID] = product
	}
	if _, isListed := productByID[113]; isListed {
		t.Fatal("deleted product was listed")
	}
	if productByID[101].ImagePath != nil || productByID[109].ImagePath == nil {
		t.Fatalf("unexpected image paths: %v / %v", productByID[101].ImagePath, productByID[109].ImagePath)
	}
	if productByID[101].Price != 12000 || productByID[101].ShortName != "P101" {
		t.Fatalf("unexpected product: %+v", productByID[101])
	}
}

func suggest(t *testing.T, store *Store, productIDsInCart []ProductID) ([]ProductID, error) {
	t.Helper()
	service := NewProductSuggestionService(store)
	service.SetContext(context.Background())
	products, err := service.Index(SuggestProductsRequest{ProductIDsInCart: productIDsInCart})
	suggestedIDs := []ProductID{}
	for _, product := range products {
		suggestedIDs = append(suggestedIDs, product.ID)
	}
	return suggestedIDs, err
}

func TestSuggestionsPrioritizeLastAddedProduct(t *testing.T) {
	suggestedIDs, err := suggest(t, openCatalog(t), []ProductID{110, 109})
	if err != nil {
		t.Fatalf("suggest: %v", err)
	}
	if expected := []ProductID{106, 107, 111}; !slices.Equal(suggestedIDs, expected) {
		t.Fatalf("got %v, want %v", suggestedIDs, expected)
	}
}

func TestSuggestionsExcludeProductsInCart(t *testing.T) {
	suggestedIDs, err := suggest(t, openCatalog(t), []ProductID{101, 105})
	if err != nil {
		t.Fatalf("suggest: %v", err)
	}
	if slices.Contains(suggestedIDs, 105) {
		t.Fatalf("suggested a product already in the cart: %v", suggestedIDs)
	}
}

func TestSuggestionsSkipDeletedProducts(t *testing.T) {
	suggestedIDs, err := suggest(t, openCatalog(t), []ProductID{109})
	if err != nil {
		t.Fatalf("suggest: %v", err)
	}
	if expected := []ProductID{106, 107}; !slices.Equal(suggestedIDs, expected) {
		t.Fatalf("got %v, want %v", suggestedIDs, expected)
	}
}

func TestSuggestionsForEmptyCartAreEmpty(t *testing.T) {
	suggestedIDs, err := suggest(t, openCatalog(t), []ProductID{})
	if err != nil || len(suggestedIDs) != 0 {
		t.Fatalf("got %v, %v", suggestedIDs, err)
	}
}

func TestSuggestionsReturnAtMostThree(t *testing.T) {
	suggestedIDs, err := suggest(t, openCatalog(t), []ProductID{101, 110})
	if err != nil {
		t.Fatalf("suggest: %v", err)
	}
	if len(suggestedIDs) != maxSuggestions {
		t.Fatalf("got %d suggestions: %v", len(suggestedIDs), suggestedIDs)
	}
}

func TestSuggestionsRejectInvalidProductIDs(t *testing.T) {
	_, err := suggest(t, openCatalog(t), []ProductID{0})
	if !errors.Is(err, ErrProductSuggestionCartInvalid) {
		t.Fatalf("got %v", err)
	}
}

func TestProductReaderFindsOnlyActiveProducts(t *testing.T) {
	reader := NewProductReader(openCatalog(t))
	products, err := reader.FindByIDs(context.Background(), []ProductID{101, 113, 999})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if len(products) != 1 || products[0].ID != 101 {
		t.Fatalf("got %+v", products)
	}
}
