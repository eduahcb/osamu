package board

import (
	"fmt"
	"strings"
)

// PerPage é o tamanho de uma página em todas as listas.
const PerPage = 10

// Com isto o deslocamento cabe em um int32.
const maxPage = 1_000_000

// Page é uma página de uma lista, com o total que a busca encontrou.
type Page[T any] struct {
	Items    []T   `json:"items"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

// Sem isto, "%" e "_" digitados na busca seriam curingas do ILIKE.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// PageArgs prepara a busca e o deslocamento de uma página, que começa em 1.
func PageArgs(search string, page int) (escaped string, skip int32, err error) {
	if page < 1 || page > maxPage {
		return "", 0, fmt.Errorf("%w: invalid page", ErrInvalid)
	}
	return likeEscaper.Replace(strings.TrimSpace(search)), int32((page - 1) * PerPage), nil
}
