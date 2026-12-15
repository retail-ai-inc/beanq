package event

import "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/event"

type Page struct {
	Records []event.Record
	Total   float64
}
