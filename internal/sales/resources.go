package sales

type StoredSaleResource struct {
	InvoiceNumber     string `json:"invoiceNumber"`
	Total             int64  `json:"total"`
	ChangeGiven       int64  `json:"changeGiven"`
	NextInvoiceNumber string `json:"nextInvoiceNumber"`
}

func toStoredSaleResource(sale Sale, nextInvoiceNumber string) StoredSaleResource {
	return StoredSaleResource{
		InvoiceNumber:     sale.InvoiceNumber,
		Total:             sale.Total,
		ChangeGiven:       sale.ChangeGiven,
		NextInvoiceNumber: nextInvoiceNumber,
	}
}
