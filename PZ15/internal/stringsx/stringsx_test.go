package stringsx

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestClip(t *testing.T) {
	for _, c := range []struct {
		name, s string
		n       int
		want    string
	}{{"empty", "", 1, ""}, {"zero", "abc", 0, ""}, {"negative", "abc", -1, ""}, {"equal", "abc", 3, "abc"}, {"large", "abc", 4, "abc"}, {"prefix", "abc", 2, "ab"}} {
		t.Run(c.name, func(t *testing.T) { assert.Equal(t, c.want, Clip(c.s, c.n)) })
	}
}
