package base62

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomString(t *testing.T) {
	str1, err := GenerateRandomString(7)
	assert.NoError(t, err)
	assert.Len(t, str1, 7)

	str2, err := GenerateRandomString(7)
	assert.NoError(t, err)
	assert.Len(t, str2, 7)

	assert.NotEqual(t, str1, str2, "Two randomly generated strings should be unique")

	// Test a larger length
	str3, err := GenerateRandomString(12)
	assert.NoError(t, err)
	assert.Len(t, str3, 12)
}
