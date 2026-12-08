package catalog

type CategoryResource struct {
	ID   CategoryID `json:"id"`
	Name string     `json:"name"`
}

type ProductResource struct {
	ID         ProductID  `json:"id"`
	CategoryID CategoryID `json:"categoryId"`
	Barcode    string     `json:"barcode"`
	Name       string     `json:"name"`
	ShortName  string     `json:"shortName"`
	Price      int64      `json:"price"`
	Icon       string     `json:"icon"`
	Tone       string     `json:"tone"`
	ImagePath  *string    `json:"imagePath"`
}

func toCategoryResources(categories []Category) []CategoryResource {
	resources := make([]CategoryResource, 0, len(categories))
	for _, category := range categories {
		resources = append(resources, CategoryResource{ID: category.ID, Name: category.Name})
	}
	return resources
}

func toProductResource(product Product) ProductResource {
	return ProductResource{
		ID:         product.ID,
		CategoryID: product.CategoryID,
		Barcode:    product.Barcode,
		Name:       product.Name,
		ShortName:  product.ShortName,
		Price:      product.Price,
		Icon:       product.Icon,
		Tone:       product.Tone,
		ImagePath:  product.ImagePath,
	}
}

func toProductResources(products []Product) []ProductResource {
	resources := make([]ProductResource, 0, len(products))
	for _, product := range products {
		resources = append(resources, toProductResource(product))
	}
	return resources
}
