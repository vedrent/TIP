package mathx

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestSum(t *testing.T) {
	for _, c := range []struct {
		name    string
		a, b, w int
	}{{"positive", 1, 2, 3}, {"zero", 0, 0, 0}, {"negative", -3, 1, -2}} {
		t.Run(c.name, func(t *testing.T) { require.Equal(t, c.w, Sum(c.a, c.b)) })
	}
}
func TestDivide(t *testing.T) {
	n, e := Divide(9, 2)
	require.NoError(t, e)
	require.Equal(t, 4, n)
	_, e = Divide(1, 0)
	require.Error(t, e)
}
func BenchmarkSum(b *testing.B) {
	for b.Loop() {
		Sum(2, 3)
	}
}
