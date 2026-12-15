package mongostore

import (
	"context"

	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/workflow"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Workflows struct{ Collection *mongo.Collection }

func (s Workflows) List(ctx context.Context, page workflow.Query) ([]map[string]any, int64, error) {
	skip, limit, err := bmongo.PageBounds(page.Page, page.PageSize)
	if err != nil {
		return nil, 0, err
	}
	filter := bson.M{"Channel": page.Channel, "Topic": page.Topic, "Status": page.Status}
	opts := options.Find().SetSkip(skip).SetLimit(limit).SetSort(bson.D{{Key: "CreatedAt", Value: -1}})
	cursor, err := s.Collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)
	var data []map[string]any
	if err := cursor.All(ctx, &data); err != nil {
		return nil, 0, err
	}
	total, err := s.Collection.CountDocuments(ctx, filter)
	return data, total, err
}

func (s Workflows) Delete(ctx context.Context, value string) (int64, error) {
	id, err := bson.ObjectIDFromHex(value)
	if err != nil {
		return 0, err
	}
	result, err := s.Collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}
