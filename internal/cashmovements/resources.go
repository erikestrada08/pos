package cashmovements

type CategoryResource struct {
	ID   CategoryID `json:"id"`
	Type string     `json:"type"`
	Name string     `json:"name"`
}

type CashMovementResource struct {
	ID           CashMovementID `json:"id"`
	CreatedAt    string         `json:"createdAt"`
	Type         string         `json:"type"`
	CategoryID   CategoryID     `json:"categoryId"`
	CategoryName string         `json:"categoryName"`
	Amount       int64          `json:"amount"`
	Note         string         `json:"note"`
}

func toCategoryResources(categories []Category) []CategoryResource {
	resources := make([]CategoryResource, 0, len(categories))
	for _, category := range categories {
		resources = append(resources, CategoryResource(category))
	}
	return resources
}

func toCashMovementResource(cashMovement CashMovement) CashMovementResource {
	return CashMovementResource{
		ID:           cashMovement.ID,
		CreatedAt:    cashMovement.CreatedAt,
		Type:         cashMovement.Category.Type,
		CategoryID:   cashMovement.Category.ID,
		CategoryName: cashMovement.Category.Name,
		Amount:       cashMovement.Amount,
		Note:         cashMovement.Note,
	}
}

func toCashMovementResources(cashMovements []CashMovement) []CashMovementResource {
	resources := make([]CashMovementResource, 0, len(cashMovements))
	for _, cashMovement := range cashMovements {
		resources = append(resources, toCashMovementResource(cashMovement))
	}
	return resources
}
