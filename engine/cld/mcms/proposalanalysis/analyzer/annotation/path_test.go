package annotation

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewAtPath(t *testing.T) {
	t.Parallel()

	ann := NewAtPath("address", "string", "[0].OnRamp", "OnRamp 2.0.0")
	assert.Equal(t, "address", ann.Name())
	assert.Equal(t, "string", ann.Type())
	assert.Equal(t, PathValue{Path: "[0].OnRamp", Value: "OnRamp 2.0.0"}, ann.Value())
}
