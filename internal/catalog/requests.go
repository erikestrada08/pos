package catalog

type SuggestProductsRequest struct {
	ProductIDsInCart []ProductID `json:"productIdsInCart"`
}

func (request SuggestProductsRequest) validate() error {
	for _, productID := range request.ProductIDsInCart {
		if productID <= 0 {
			return ErrProductSuggestionCartInvalid
		}
	}
	return nil
}
