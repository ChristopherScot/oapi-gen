package api

import (
	"errors"
	"net/http"
	"testing"

	"github.com/ogen-go/ogen/validate"
)

type countingTransport struct{ calls int }

func (c *countingTransport) Do(r *http.Request) (*http.Response, error) {
	c.calls++
	return &http.Response{StatusCode: 204, Header: make(http.Header), Body: http.NoBody, Request: r}, nil
}

func TestBodyValidationPrecedesTransport(t *testing.T) {
	for _, name := range []string{"", "abcd", "a", "abc"} {
		t.Run(name, func(t *testing.T) {
			transport := &countingTransport{}
			c, err := NewClient("http://example.invalid", WithClient(transport))
			if err != nil {
				t.Fatal(err)
			}
			err = c.CreateItem(t.Context(), &CreateItemReq{Name: name})
			if wantValidation && (len(name) < 1 || len(name) > 3) {
				var validationErr *validate.Error
				if !errors.As(err, &validationErr) || len(validationErr.Fields) != 1 || validationErr.Fields[0].Name != "name" {
					t.Fatalf("expected a validation error naming the field, got %v", err)
				}
				if transport.calls != 0 {
					t.Fatalf("invalid body reached transport %d times", transport.calls)
				}
			} else if err != nil || transport.calls != 1 {
				t.Fatalf("body should reach transport once: calls=%d, err=%v", transport.calls, err)
			}
		})
	}
}

// The native switch covers bodies only. Keep this limitation explicit
// until a future ogen version provides parameter validation too.
func TestQueryParametersRemainServerValidated(t *testing.T) {
	transport := &countingTransport{}
	c, err := NewClient("http://example.invalid", WithClient(transport))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.ListItems(t.Context(), ListItemsParams{Limit: 51}); err != nil {
		t.Fatal(err)
	}
	if transport.calls != 1 {
		t.Fatalf("expected query to reach transport once, got %d calls", transport.calls)
	}
}
