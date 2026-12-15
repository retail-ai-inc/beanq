package bmongo

import (
	"context"
	"errors"
	"github.com/retail-ai-inc/beanq/v4/helper/bstatus"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"time"
)

var ErrInvalidEventID = errors.New("invalid event ID or resource type")

func eventFilter(id, logType string) (bson.M, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil || (logType != bstatus.Logic && logType != bstatus.Dlq) {
		return nil, ErrInvalidEventID
	}
	return bson.M{"_id": objectID, "logType": logType}, nil
}

func (t *BMongo) ScopedEvent(ctx context.Context, id, logType string) (bson.M, error) {
	filter, err := eventFilter(id, logType)
	if err != nil {
		return nil, err
	}
	var record bson.M
	err = t.database.Collection(t.eventCollection).FindOne(ctx, filter).Decode(&record)
	return record, err
}

func (t *BMongo) DeleteScopedEvent(ctx context.Context, id, logType string) (int64, error) {
	filter, err := eventFilter(id, logType)
	if err != nil {
		return 0, err
	}
	// A claimed retry must not be removed while its publication is unresolved.
	filter["uiRetry"] = bson.M{"$exists": false}
	result, err := t.database.Collection(t.eventCollection).DeleteOne(ctx, filter)
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

func (t *BMongo) EditScopedEvent(ctx context.Context, id, logType string, payload any) (int64, error) {
	filter, err := eventFilter(id, logType)
	if err != nil {
		return 0, err
	}
	filter["uiRetry"] = bson.M{"$exists": false}
	result, err := t.database.Collection(t.eventCollection).UpdateOne(ctx, filter, bson.M{"$set": bson.M{"payload": payload}})
	if err != nil {
		return 0, err
	}
	return result.MatchedCount, nil
}

// ClaimEventRetry atomically returns and reserves the authoritative failed record.
// Claims intentionally do not expire: a timeout can occur after Redis accepted a publish.
func (t *BMongo) ClaimEventRetry(ctx context.Context, id, logType, token string) (bson.M, error) {
	filter, err := eventFilter(id, logType)
	if err != nil {
		return nil, err
	}
	filter["status"] = bstatus.StatusFailed
	filter["uiRetry"] = bson.M{"$exists": false}
	var record bson.M
	err = t.database.Collection(t.eventCollection).FindOneAndUpdate(ctx, filter,
		bson.M{"$set": bson.M{"uiRetry": bson.M{"token": token, "state": "claimed", "at": time.Now()}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&record)
	return record, err
}

// ReleaseEventRetry is used only for local validation failures before Publish is called.
func (t *BMongo) ReleaseEventRetry(ctx context.Context, id, logType, token string) error {
	filter, err := eventFilter(id, logType)
	if err != nil {
		return err
	}
	filter["uiRetry.token"], filter["uiRetry.state"] = token, "claimed"
	_, err = t.database.Collection(t.eventCollection).UpdateOne(ctx, filter, bson.M{"$unset": bson.M{"uiRetry": ""}})
	return err
}

func (t *BMongo) CompleteEventRetry(ctx context.Context, id, logType, token string) error {
	filter, err := eventFilter(id, logType)
	if err != nil {
		return err
	}
	filter["uiRetry.token"], filter["uiRetry.state"] = token, "claimed"
	result, err := t.database.Collection(t.eventCollection).UpdateOne(ctx, filter,
		bson.M{"$set": bson.M{"uiRetry.state": "published", "uiRetry.publishedAt": time.Now()}})
	if err != nil {
		return err
	}
	if result.MatchedCount != 1 {
		return errors.New("retry claim is no longer available")
	}
	if logType == bstatus.Dlq {
		delete(filter, "uiRetry.state")
		filter["uiRetry.state"] = "published"
		_, err = t.database.Collection(t.eventCollection).DeleteOne(ctx, filter)
	}
	return err
}
