package pipe_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-generator-psql-go/internal/pipe"
)

func TestNewPipe(t *testing.T) {
	t.Parallel()

	t.Run("zero string value", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, "", pipe.NewPipe("").Unwrap())
	})

	t.Run("zero int value", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, 0, pipe.NewPipe(0).Unwrap())
	})

	t.Run("nil slice value", func(t *testing.T) {
		t.Parallel()
		var items []string
		assert.Nil(t, pipe.NewPipe(items).Unwrap())
	})
}

func TestPipe_Do(t *testing.T) {
	t.Parallel()

	t.Run("trim prefix and suffix", func(t *testing.T) {
		t.Parallel()
		const input = "prefix_value_suffix"
		const expected = "value"

		orig := pipe.NewPipe(input)
		p := orig.
			Do(strings.TrimPrefix, "prefix_").
			Do(strings.TrimSuffix, "_suffix")

		assert.Equal(t, expected, p.Unwrap())
		assert.Equal(t, input, orig.Unwrap())
	})

	t.Run("arithmetic operations", func(t *testing.T) {
		t.Parallel()
		const input = 10
		const expected = 25

		add := func(a int, b int) int {
			return a + b
		}
		mul := func(a int, b int) int {
			return a * b
		}

		p := pipe.NewPipe(input).
			Do(add, 5).
			Do(mul, 2).
			Do(add, -5)

		assert.Equal(t, expected, p.Unwrap())
	})
}

func TestPipe_DoUnary(t *testing.T) {
	t.Parallel()

	t.Run("unary string transformation", func(t *testing.T) {
		t.Parallel()
		p := pipe.NewPipe("hello").DoUnary(strings.ToUpper)

		assert.Equal(t, "HELLO", p.Unwrap())
	})

	t.Run("unary int transformation", func(t *testing.T) {
		t.Parallel()
		double := func(v int) int {
			return v * 2
		}

		p := pipe.NewPipe(5).DoUnary(double)

		assert.Equal(t, 10, p.Unwrap())
	})
}
