package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"
)

var errSampleNotFound = DomainError{Code: "SAMPLE_NOT_FOUND", Message: "No existe"}

func TestErrorReturnsCodeAndMessageAsJSON(t *testing.T) {
	var decoded DomainError
	if err := json.Unmarshal([]byte(errSampleNotFound.Error()), &decoded); err != nil {
		t.Fatalf("error text is not JSON: %v", err)
	}
	if decoded != errSampleNotFound {
		t.Fatalf("got %+v, want %+v", decoded, errSampleNotFound)
	}
}

func TestWrappedDomainErrorMatchesWithErrorsIs(t *testing.T) {
	wrapped := fmt.Errorf("find sample: %w", errSampleNotFound)
	if !errors.Is(wrapped, errSampleNotFound) {
		t.Fatal("errors.Is did not match the wrapped domain error")
	}
}
