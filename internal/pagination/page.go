package pagination

import (
	"fmt"
	"strconv"
	"strings"
)

type Request struct {
	Limit, Offset   int
	Sort, Direction string
}
type Result[T any] struct {
	Items         []T
	Total         int
	Limit, Offset int
}

func Parse(limit, offset, sort, direction string, allowed map[string]bool) (Request, error) {
	l := 50
	o := 0
	var err error
	if limit != "" {
		l, err = strconv.Atoi(limit)
		if err != nil || l < 1 || l > 100 {
			return Request{}, fmt.Errorf("invalid limit")
		}
	}
	if offset != "" {
		o, err = strconv.Atoi(offset)
		if err != nil || o < 0 {
			return Request{}, fmt.Errorf("invalid offset")
		}
	}
	if sort == "" {
		sort = "created_at"
	}
	if !allowed[sort] {
		return Request{}, fmt.Errorf("invalid sort")
	}
	direction = strings.ToLower(direction)
	if direction != "asc" && direction != "desc" {
		direction = "desc"
	}
	return Request{Limit: l, Offset: o, Sort: sort, Direction: direction}, nil
}
func Clamp(r Request) Request {
	if r.Limit < 1 {
		r.Limit = 50
	}
	if r.Limit > 100 {
		r.Limit = 100
	}
	if r.Offset < 0 {
		r.Offset = 0
	}
	return r
}
