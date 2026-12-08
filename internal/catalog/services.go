package catalog

import "context"

const maxSuggestions = 3

type CategoryService struct {
	ctx   context.Context
	store *Store
}

func NewCategoryService(store *Store) *CategoryService {
	return &CategoryService{store: store}
}

func (service *CategoryService) SetContext(ctx context.Context) {
	service.ctx = ctx
}

func (service *CategoryService) Index() ([]CategoryResource, error) {
	categories, err := service.store.FindActiveCategories(service.ctx)
	if err != nil {
		return nil, err
	}
	return toCategoryResources(categories), nil
}

type ProductService struct {
	ctx   context.Context
	store *Store
}

func NewProductService(store *Store) *ProductService {
	return &ProductService{store: store}
}

func (service *ProductService) SetContext(ctx context.Context) {
	service.ctx = ctx
}

func (service *ProductService) Index() ([]ProductResource, error) {
	products, err := service.store.FindActiveProducts(service.ctx)
	if err != nil {
		return nil, err
	}
	return toProductResources(products), nil
}

type ProductSuggestionService struct {
	ctx   context.Context
	store *Store
}

func NewProductSuggestionService(store *Store) *ProductSuggestionService {
	return &ProductSuggestionService{store: store}
}

func (service *ProductSuggestionService) SetContext(ctx context.Context) {
	service.ctx = ctx
}

func (service *ProductSuggestionService) Index(request SuggestProductsRequest) ([]ProductResource, error) {
	if err := request.validate(); err != nil {
		return nil, err
	}
	suggestedProducts, err := service.findSuggestedProducts(service.ctx, request.ProductIDsInCart)
	if err != nil {
		return nil, err
	}
	return toProductResources(suggestedProducts), nil
}

func (service *ProductSuggestionService) findSuggestedProducts(ctx context.Context, productIDsInCart []ProductID) ([]Product, error) {
	suggestions, err := service.store.FindSuggestionsByProductIDs(ctx, productIDsInCart)
	if err != nil {
		return nil, err
	}
	suggestedProductIDs := rankSuggestedProductIDs(productIDsInCart, suggestions)
	products, err := service.store.FindActiveProductsByIDs(ctx, suggestedProductIDs)
	if err != nil {
		return nil, err
	}
	return orderProductsByIDs(products, suggestedProductIDs), nil
}

func rankSuggestedProductIDs(productIDsInCart []ProductID, suggestions []ProductSuggestion) []ProductID {
	suggestedIDsByProductID := groupSuggestedIDsByProductID(suggestions)
	ranking := newSuggestionRanking(productIDsInCart)
	for position := len(productIDsInCart) - 1; position >= 0; position-- {
		ranking.addAll(suggestedIDsByProductID[productIDsInCart[position]])
	}
	return ranking.first(maxSuggestions)
}

func groupSuggestedIDsByProductID(suggestions []ProductSuggestion) map[ProductID][]ProductID {
	suggestedIDsByProductID := map[ProductID][]ProductID{}
	for _, suggestion := range suggestions {
		suggestedIDsByProductID[suggestion.ProductID] = append(suggestedIDsByProductID[suggestion.ProductID], suggestion.SuggestedProductID)
	}
	return suggestedIDsByProductID
}

type suggestionRanking struct {
	isInCartByProductID map[ProductID]bool
	isRankedByProductID map[ProductID]bool
	rankedProductIDs    []ProductID
}

func newSuggestionRanking(productIDsInCart []ProductID) *suggestionRanking {
	isInCartByProductID := map[ProductID]bool{}
	for _, productID := range productIDsInCart {
		isInCartByProductID[productID] = true
	}
	return &suggestionRanking{isInCartByProductID: isInCartByProductID, isRankedByProductID: map[ProductID]bool{}}
}

func (ranking *suggestionRanking) addAll(suggestedProductIDs []ProductID) {
	for _, suggestedProductID := range suggestedProductIDs {
		ranking.add(suggestedProductID)
	}
}

func (ranking *suggestionRanking) add(suggestedProductID ProductID) {
	if ranking.isInCartByProductID[suggestedProductID] || ranking.isRankedByProductID[suggestedProductID] {
		return
	}
	ranking.isRankedByProductID[suggestedProductID] = true
	ranking.rankedProductIDs = append(ranking.rankedProductIDs, suggestedProductID)
}

func (ranking *suggestionRanking) first(limit int) []ProductID {
	if len(ranking.rankedProductIDs) <= limit {
		return ranking.rankedProductIDs
	}
	return ranking.rankedProductIDs[:limit]
}

func orderProductsByIDs(products []Product, orderedProductIDs []ProductID) []Product {
	productByID := map[ProductID]Product{}
	for _, product := range products {
		productByID[product.ID] = product
	}
	orderedProducts := make([]Product, 0, len(orderedProductIDs))
	for _, productID := range orderedProductIDs {
		product, isFound := productByID[productID]
		if !isFound {
			continue
		}
		orderedProducts = append(orderedProducts, product)
	}
	return orderedProducts
}
