package catalog

type CategoryID int64

type ProductID int64

type Category struct {
	ID   CategoryID
	Name string
}

type Product struct {
	ID         ProductID
	CategoryID CategoryID
	Barcode    string
	Name       string
	ShortName  string
	Price      int64
	Icon       string
	Tone       string
	ImagePath  *string
}

type ProductSuggestion struct {
	ProductID          ProductID
	SuggestedProductID ProductID
}
