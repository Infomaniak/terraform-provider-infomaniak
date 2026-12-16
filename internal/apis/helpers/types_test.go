package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestApiErrorFormatting(t *testing.T) {
	err := ApiError{
		Description: "validation",
		Errors: []*ApiError{
			{
				Description: "required",
				Errors: []*ApiError{
					{
						Description: "missing field",
						Context: ApiErrorContext{
							Values: []any{"tete", "tata"},
						},
					},
				},
			},
			{
				Description: "required",
				Errors: []*ApiError{
					{
						Description: "missing field",
					},
				},
			},
		},
	}

	assert.Contains(t, err.Error(), "tete")
	assert.Contains(t, err.Error(), "tata")
}
