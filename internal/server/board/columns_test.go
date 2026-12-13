package board

import (
	"slices"
	"testing"
)

func TestPlaceAt(t *testing.T) {
	cases := []struct {
		name     string
		ids      []int64
		id       int64
		position int
		want     []int64
	}{
		{"vindo de outra coluna", []int64{1, 2}, 9, 1, []int64{1, 9, 2}},
		{"reordenar na mesma", []int64{1, 2, 3}, 3, 0, []int64{3, 1, 2}},
		{"além do fim", []int64{1}, 9, 99, []int64{1, 9}},
		{"negativa", []int64{1}, 9, -5, []int64{9, 1}},
		{"coluna vazia", nil, 9, 0, []int64{9}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := placeAt(c.ids, c.id, c.position); !slices.Equal(got, c.want) {
				t.Errorf("placeAt = %v, quero %v", got, c.want)
			}
		})
	}
}
