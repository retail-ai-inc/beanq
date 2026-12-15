package mongostore

import (
	"context"

	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
)

type Monitoring struct{ DB *bmongo.BMongo }

func (m Monitoring) Collections(ctx context.Context) (any, error) { return m.DB.MongoDetail(ctx) }
func (m Monitoring) Operations(ctx context.Context, page, size int64) ([]map[string]any, int64, error) {
	rows, total, err := m.DB.OptLogs(ctx, page, size)
	return documents(rows), total, err
}

func (m Monitoring) DeleteOperation(ctx context.Context, id string) (int64, error) {
	return m.DB.DeleteOptLog(ctx, id)
}

func (m Monitoring) Workflows(ctx context.Context, page, size int64) ([]map[string]any, int64, error) {
	rows, total, err := m.DB.WorkFlowLogs(ctx, nil, page, size)
	return documents(rows), total, err
}
