package utils_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"terraform-provider-infomaniak/internal/utils"
)

func TestConvertIntsToStrings(t *testing.T) {
	testCases := map[string]struct {
		input    map[string]any
		expected map[string]any
	}{
		"converts top-level numbers to strings": {
			input: map[string]any{
				"max_connections": 100,
				"ratio":           0.5,
				"name":            "test",
			},
			expected: map[string]any{
				"max_connections": "100",
				"ratio":           "0.5",
				"name":            "test",
			},
		},
		"converts numbers inside nested maps": {
			input: map[string]any{
				"mysql": map[string]any{
					"max_connections": 100,
					"slow_query_log":  true,
				},
			},
			expected: map[string]any{
				"mysql": map[string]any{
					"max_connections": "100",
					"slow_query_log":  true,
				},
			},
		},
		"converts numbers in deeply nested maps": {
			input: map[string]any{
				"mysql": map[string]any{
					"options": map[string]any{
						"max_allowed_packet": 67108864,
					},
				},
			},
			expected: map[string]any{
				"mysql": map[string]any{
					"options": map[string]any{
						"max_allowed_packet": "67108864",
					},
				},
			},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, testCase.expected, utils.ConvertIntsToStrings(testCase.input))
		})
	}
}
