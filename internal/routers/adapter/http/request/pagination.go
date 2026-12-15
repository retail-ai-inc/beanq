package request

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
)

type pageParams struct {
	Page     int64
	PageSize int64
}

func ParsePage(r *http.Request) (pageParams, error) {
	p := pageParams{Page: 1, PageSize: 20}
	for _, field := range []struct {
		name  string
		value *int64
	}{{"page", &p.Page}, {"pageSize", &p.PageSize}} {
		values, present := r.URL.Query()[field.name]
		if !present {
			continue
		}
		if len(values) != 1 {
			return p, fmt.Errorf("%s must occur once", field.name)
		}
		n, err := strconv.ParseInt(values[0], 10, 64)
		if err != nil || n < 1 {
			return p, fmt.Errorf("%s must be a positive integer", field.name)
		}
		*field.value = n
	}
	if _, _, err := bmongo.PageBounds(p.Page, p.PageSize); err != nil {
		return p, err
	}
	return p, nil
}
