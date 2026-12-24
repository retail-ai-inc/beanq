package bmongo

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"math"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/bstatus"
	"github.com/retail-ai-inc/beanq/v4/internal/capture"
	"github.com/retail-ai-inc/beanq/v4/internal/driver/btls"
	"github.com/spf13/cast"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var (
	mongoOnce sync.Once
	mgo       *BMongo
)

type MongoSSLConfig struct {
	On     bool
	CAFile string
	Verify bool
}

type BMongo struct {
	database           *mongo.Database
	eventCollection    string
	workflowCollection string
	managerCollection  string
	optCollection      string
	roleCollection     string
	configCollection   string
	tenantCollection   string
	detailCollections  []string
}

// EventRuntimePercentiles returns approximate runtime percentiles for successful
// and failed message events in the requested window. Runtime is stored in seconds.
func (t *BMongo) EventRuntimePercentiles(ctx context.Context, since time.Time, limit int64) (map[string]float64, error) {
	if limit <= 0 {
		limit = 10000
	}
	opts := options.Find().SetProjection(bson.M{"runTime": 1}).SetSort(bson.D{{Key: "addTime", Value: -1}}).SetLimit(limit)
	filter := bson.M{
		// Older records use "failed" while newer integrations may emit "fail".
		"status":  bson.M{"$in": []string{"success", "fail", "failed"}},
		"runTime": bson.M{"$exists": true, "$nin": []any{"", nil}},
	}
	if !since.IsZero() {
		// Event logs created by older schema versions store addTime as an
		// ISO-8601 string; newer records may use BSON Date.
		filter["$or"] = []bson.M{
			{"addTime": bson.M{"$gte": since}},
			{"addTime": bson.M{"$gte": since.UTC().Format(time.RFC3339Nano)}},
		}
	}
	cur, err := t.database.Collection(t.eventCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	values := make([]float64, 0)
	for cur.Next(ctx) {
		var row struct {
			RunTime any `bson:"runTime"`
		}
		if cur.Decode(&row) == nil {
			runTime, err := cast.ToFloat64E(row.RunTime)
			if err == nil && runTime >= 0 {
				values = append(values, runTime)
			}
		}
	}
	if err := cur.Err(); err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return map[string]float64{}, nil
	}
	sort.Float64s(values)
	quantile := func(p float64) float64 {
		idx := int(math.Ceil(p*float64(len(values)))) - 1
		if idx < 0 {
			idx = 0
		}
		if idx >= len(values) {
			idx = len(values) - 1
		}
		return values[idx]
	}
	return map[string]float64{"p50": quantile(.50), "p95": quantile(.95), "p99": quantile(.99)}, nil
}

func createCollection(ctx context.Context) error {

	// event log
	event := Collection(mgo.eventCollection)
	if err := event.Create(ctx, mgo.database, EventType); err != nil {
		return err
	}
	if err := event.CreateIndex(ctx, mgo.database, "id", 1); err != nil {
		return err
	}

	// work flow
	workflow := Collection(mgo.workflowCollection)
	if err := workflow.Create(ctx, mgo.database, WorkFLowType); err != nil {
		return err
	}

	// administrator for UI
	manager := Collection(mgo.managerCollection)
	if err := manager.Create(ctx, mgo.database, ManagerType); err != nil {
		return err
	}
	if err := mgo.EnsureAccountIndex(ctx); err != nil {
		return err
	}

	if err := mgo.MigrateCredentials(ctx); err != nil {
		return err
	}

	// administrator operation log
	optLog := Collection(mgo.optCollection)
	if err := optLog.Create(ctx, mgo.database, OptType); err != nil {
		return err
	}
	if err := optLog.CreateTTLIndex(ctx, mgo.database, 14*24*time.Hour); err != nil {
		return err
	}

	// role for UI
	role := Collection(mgo.roleCollection)
	if err := role.Create(ctx, mgo.database, RoleType); err != nil {
		return err
	}
	if err := role.CreateIndex(ctx, mgo.database, "name", 1); err != nil {
		return err
	}
	return nil
}

func NewMongo(host, port string,
	username, password string,
	database string,
	collections map[string]string,
	connectTimeOut time.Duration, maxConnectionPoolSize uint64,
	maxConnectionLifeTime time.Duration,
	sslConfig ...MongoSSLConfig) *BMongo {
	mongoOnce.Do(func() {

		port = strings.TrimLeft(port, ":")
		port = fmt.Sprintf(":%s", port)
		uri := strings.Join([]string{"mongodb://", host, port}, "")

		opts := options.Client().SetBSONOptions(&options.BSONOptions{DefaultDocumentM: true}).ApplyURI(uri).
			SetConnectTimeout(connectTimeOut).
			SetMaxPoolSize(maxConnectionPoolSize).
			SetMaxConnIdleTime(maxConnectionLifeTime)

		if username != "" && password != "" {
			auth := options.Credential{
				AuthSource: database,
				Username:   username,
				Password:   password,
			}
			opts.SetAuth(auth)
		}

		var ssl MongoSSLConfig
		if len(sslConfig) > 0 {
			ssl = sslConfig[0]
		}

		if ssl.On {
			tlsConfig, err := btls.LoadTLSConfigFromCA(ssl.CAFile, ssl.Verify)
			if err != nil {
				log.Fatal(err)
			}
			opts.SetTLSConfig(tlsConfig)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		client, err := mongo.Connect(opts)
		if err != nil {
			log.Fatal(err)
		}
		if err := client.Ping(ctx, nil); err != nil {
			log.Fatal(err)
		}

		mgo = &BMongo{
			database:           client.Database(database),
			eventCollection:    "event_logs",
			workflowCollection: "workflow_logs",
			managerCollection:  "managers",
			optCollection:      "opt_logs",
			roleCollection:     "roles",
			tenantCollection:   "tenants",
			detailCollections:  configuredCollectionNames(collections),
		}
		if v, ok := collections["event"]; ok {
			mgo.eventCollection = v
		}
		if v, ok := collections["workflow"]; ok {
			mgo.workflowCollection = v
		}
		if v, ok := collections["manager"]; ok {
			mgo.managerCollection = v
		}
		if v, ok := collections["opt"]; ok {
			mgo.optCollection = v
		}
		if v, ok := collections["roles"]; ok {
			mgo.roleCollection = v
		}
		if v, ok := collections["tenant"]; ok {
			mgo.tenantCollection = v
		}
		mgo.configCollection = "config"
		migrationCtx, stopMigration := context.WithTimeout(context.Background(), 10*time.Minute)
		defer stopMigration()
		if err := createCollection(migrationCtx); err != nil {
			log.Fatal(err)
		}
	})
	return mgo
}

func (t *BMongo) DocumentCount(ctx context.Context, status string) (int64, error) {

	filter := bson.M{}
	filter["status"] = status
	filter["logType"] = bstatus.Logic
	total, err := t.database.Collection(t.eventCollection).CountDocuments(ctx, filter)
	if err != nil {
		return 0, err
	}
	return total, nil
}

func (t *BMongo) WorkFlowLogs(ctx context.Context, filter bson.M, page, pageSize int64) ([]bson.M, int64, error) {
	skip, limit, err := PageBounds(page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	pageSize = limit
	opts := options.Find()
	opts.SetSkip(skip)
	opts.SetLimit(pageSize)
	opts.SetSort(bson.D{{Key: "CreatedAt", Value: 1}})

	cursor, err := t.database.Collection(t.workflowCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()
	var data []bson.M
	if err := cursor.All(ctx, &data); err != nil {
		return nil, 0, err
	}
	total, err := t.database.Collection(t.workflowCollection).CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return data, total, nil
}

func (t *BMongo) EventLogs(ctx context.Context, filter bson.M, page, pageSize int64) ([]bson.M, float64, error) {
	skip, limit, err := PageBounds(page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	pageSize = limit
	opts := options.Find()
	opts.SetSkip(skip)
	opts.SetLimit(pageSize)
	opts.SetSort(bson.D{{Key: "_id", Value: -1}})

	cursor, err := t.database.Collection(t.eventCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()
	var data []bson.M
	if err := cursor.All(ctx, &data); err != nil {
		return nil, 0, err
	}
	total, err := t.database.Collection(t.eventCollection).CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return data, math.Ceil(float64(total) / float64(pageSize)), nil
}

func (t *BMongo) DetailEventLog(ctx context.Context, id string) (bson.M, error) {

	filter := bson.M{}
	if id != "" {
		if objectId, err := bson.ObjectIDFromHex(id); err != nil {
			return nil, err
		} else {
			filter["_id"] = objectId
		}
	}

	single := t.database.Collection(t.eventCollection).FindOne(ctx, filter)
	if err := single.Err(); err != nil {
		return nil, err
	}
	var data bson.M
	if err := single.Decode(&data); err != nil {
		return nil, err
	}
	return data, nil
}

func (t *BMongo) EventRetryCheck(ctx context.Context, id string) (bool, error) {
	if id == "" {
		return false, errors.New("id is required")
	}
	filter := bson.M{}
	if id != "" {
		filter["id"] = id
	}
	filter["status"] = bstatus.StatusSuccess
	if err := t.database.Collection(t.eventCollection).FindOne(ctx, filter).Err(); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return true, nil
		}
		return false, err
	}
	return false, nil
}

func (t *BMongo) Delete(ctx context.Context, id string) (int64, error) {
	if id == "" {
		return 0, errors.New("id is required")
	}
	filter := bson.M{}
	if id != "" {
		nid, err := bson.ObjectIDFromHex(id)
		if err != nil {
			return 0, err
		}
		filter["_id"] = nid
	}

	result, err := t.database.Collection(t.eventCollection).DeleteOne(ctx, filter)
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

func (t *BMongo) Edit(ctx context.Context, id string, payload any) (int64, error) {
	if id == "" {
		return 0, errors.New("id is required")
	}
	filter := bson.M{}
	if id != "" {
		nid, err := bson.ObjectIDFromHex(id)
		if err != nil {
			return 0, err
		}
		filter["_id"] = nid
	}
	update := bson.D{
		{Key: "$set", Value: bson.D{{Key: "payload", Value: payload}}},
	}
	result, err := t.database.Collection(t.eventCollection).UpdateOne(ctx, filter, update)
	if err != nil {
		return 0, err
	}
	return result.ModifiedCount, nil
}

func (t *BMongo) AddOptLog(ctx context.Context, data map[string]any) error {

	_, err := t.database.Collection(t.optCollection).InsertOne(ctx, data)
	return err
}

func (t *BMongo) OptLogs(ctx context.Context, page, pageSize int64) ([]bson.M, int64, error) {

	skip, limit, err := PageBounds(page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	pageSize = limit
	opts := options.Find()
	opts.SetSkip(skip)
	opts.SetLimit(pageSize)
	opts.SetSort(bson.D{{Key: "addTime", Value: 1}})

	filter := bson.M{}

	cursor, err := t.database.Collection(t.optCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()
	var data []bson.M
	if err := cursor.All(ctx, &data); err != nil {
		return nil, 0, err
	}
	total, err := t.database.Collection(t.optCollection).CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return data, total, nil
}

func (t *BMongo) DeleteOptLog(ctx context.Context, id string) (int64, error) {
	if id == "" {
		return 0, errors.New("id is required")
	}
	filter := bson.M{}
	if id != "" {
		nid, err := bson.ObjectIDFromHex(id)
		if err != nil {
			return 0, err
		}
		filter["_id"] = nid
	}
	result, err := t.database.Collection(t.optCollection).DeleteOne(ctx, filter)
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

type User struct {
	CreateAt          time.Time     `bson:"createAt" json:"createAt"`
	UpdateAt          time.Time     `bson:"updateAt" json:"updateAt"`
	Account           string        `bson:"account" json:"account"`
	Password          string        `bson:"password" json:"-"`
	PasswordHash      string        `bson:"passwordHash,omitempty" json:"-"`
	CredentialVersion string        `bson:"credentialVersion" json:"-"`
	GoogleID          string        `bson:"googleId,omitempty" json:"googleId,omitempty"`
	ID                bson.ObjectID `bson:"_id,omitempty" json:"-"`
	Type              string        `bson:"type" json:"type"`
	Detail            string        `bson:"detail" json:"detail"`
	Active            int32         `bson:"active" json:"active"`
	RoleId            string        `bson:"roleId" json:"roleId"`
	Roles             []int         `bson:"roles" json:"roles"`
}

func (t *BMongo) AddUser(ctx context.Context, user *User) error {

	if err := ValidateNewUser(user.Account, user.Password, user.Type); err != nil {
		return err
	}
	var hash string
	var err error
	if user.Type != "google" {
		hash, err = hashPassword(user.Password)
		if err != nil {
			return err
		}
	}
	record := *user
	record.Password, record.PasswordHash, record.CredentialVersion = "", hash, rand.Text()
	if record.Type == "" {
		record.Type = "normal"
	}
	record.CreateAt = time.Now()
	_, err = t.database.Collection(t.managerCollection).InsertOne(ctx, &record)
	return err
}

func (t *BMongo) DeleteUser(ctx context.Context, id string) (int64, error) {
	if id == "" {
		return 0, errors.New("id is required")
	}

	filter := bson.M{}
	if id != "" {
		nid, err := bson.ObjectIDFromHex(id)
		if err != nil {
			return 0, err
		}
		filter["_id"] = nid
	}
	result, err := t.database.Collection(t.managerCollection).DeleteOne(ctx, filter)
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

var ErrInactiveAccount = errors.New("account is disabled or does not exist")
var ErrRoleUnavailable = errors.New("role is missing or invalid")

// ActiveAccount deliberately excludes credentials from the authorization snapshot.
func (t *BMongo) ActiveAccount(ctx context.Context, username string) (*User, error) {
	if !isValidEmail(username) {
		return nil, ErrInactiveAccount
	}
	var user User
	err := t.database.Collection(t.managerCollection).FindOne(ctx,
		bson.M{"account": username, "active": 1},
		options.FindOne().SetProjection(bson.M{"account": 1, "active": 1, "roleId": 1, "credentialVersion": 1}),
	).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrInactiveAccount
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (t *BMongo) RolePermissions(ctx context.Context, roleID string) ([]int, error) {
	id, err := bson.ObjectIDFromHex(roleID)
	if err != nil {
		return nil, ErrRoleUnavailable
	}
	var role Role
	err = t.database.Collection(t.roleCollection).FindOne(ctx, bson.M{"_id": id},
		options.FindOne().SetProjection(bson.M{"roles": 1})).Decode(&role)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrRoleUnavailable
	}
	if err != nil {
		return nil, err
	}
	return role.Roles, nil
}

func (t *BMongo) CheckRole(ctx context.Context, username string, roleID int) error {
	user, err := t.ActiveAccount(ctx, username)
	if err != nil {
		return err
	}
	permissions, err := t.RolePermissions(ctx, user.RoleId)
	if err != nil {
		return err
	}
	for _, permission := range permissions {
		if permission == roleID {
			return nil
		}
	}
	return errors.New("no permission")
}

func isValidEmail(email string) bool {
	// Regular expression for validating an email address
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return re.MatchString(email)
}

func (t *BMongo) CheckUser(ctx context.Context, account, password string) (*User, error) {

	if !isValidEmail(account) || password == "" || len(password) > 72 {
		return nil, nil
	}
	filter := bson.M{"account": account, "active": 1, "type": "normal"}

	var user User
	userCollection := t.database.Collection(t.managerCollection)
	result := userCollection.FindOne(ctx, filter)
	if err := result.Err(); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	if err := result.Decode(&user); err != nil {
		return nil, err
	}

	if !passwordMatches(user.PasswordHash, password) {
		return nil, nil
	}
	user.Password, user.PasswordHash = "", ""
	objId, err := bson.ObjectIDFromHex(user.RoleId)
	if err != nil {
		return nil, err
	}
	roleCollection := t.database.Collection(t.roleCollection)
	roleResult := roleCollection.FindOne(ctx, bson.M{"_id": objId}, options.FindOne().SetProjection(bson.D{{Key: "roles", Value: 1}, {Key: "name", Value: 1}}))
	if err := roleResult.Err(); err != nil {
		if !errors.Is(err, mongo.ErrNoDocuments) {
			return nil, err
		}
	}

	var role Role
	if err := roleResult.Decode(&role); err != nil {
		return nil, err
	}
	user.Roles = role.Roles

	return &user, nil
}

func (t *BMongo) CheckGoogleUser(ctx context.Context, account, providerID string) (*User, error) {
	if !isValidEmail(account) || providerID == "" {
		return nil, nil
	}
	filter := bson.M{
		"account":  account,
		"type":     "google",
		"googleId": providerID,
		"active":   1,
	}

	var user User
	result := t.database.Collection(t.managerCollection).FindOne(ctx, filter)
	if err := result.Err(); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	if err := result.Decode(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (t *BMongo) EditUser(ctx context.Context, id string, data map[string]any) (int64, error) {
	if id == "" {
		return 0, errors.New("id is required")
	}
	filter := bson.M{}
	if id != "" {
		nid, err := bson.ObjectIDFromHex(id)
		if err != nil {
			return 0, err
		}
		filter["_id"] = nid
	}

	var values bson.D
	if v, ok := stringPointerValue(data["password"]); ok && v != "" {
		if err := ValidatePassword(v); err != nil {
			return 0, err
		}
		hash, err := hashPassword(v)
		if err != nil {
			return 0, err
		}
		values = append(values, bson.E{Key: "password", Value: ""}, bson.E{Key: "passwordHash", Value: hash})
	}
	if v, ok := stringPointerValue(data["googleId"]); ok {
		values = append(values, bson.E{Key: "googleId", Value: v})
	}
	if v, ok := stringPointerValue(data["type"]); ok && v != "" {
		values = append(values, bson.E{Key: "type", Value: v})
	}
	if v, ok := int32PointerValue(data["active"]); ok {
		values = append(values, bson.E{Key: "active", Value: v})
	}
	if v, ok := stringPointerValue(data["detail"]); ok {
		values = append(values, bson.E{Key: "detail", Value: v})
	}
	if v, ok := stringPointerValue(data["roleId"]); ok {
		values = append(values, bson.E{Key: "roleId", Value: v})
	}
	for _, key := range []string{"password", "type", "active", "roleId", "googleId"} {
		if value, ok := data[key]; ok && value != nil {
			switch v := value.(type) {
			case *string:
				if v == nil || (*v == "" && key != "googleId" && key != "roleId") {
					continue
				}
			case *int32:
				if v == nil {
					continue
				}
			}
			values = append(values, bson.E{Key: "credentialVersion", Value: rand.Text()})
			break
		}
	}
	values = append(values, bson.E{Key: "updateAt", Value: time.Now()})

	update := bson.D{
		{Key: "$set", Value: values},
	}

	result, err := t.database.Collection(t.managerCollection).UpdateOne(ctx, filter, update)
	if err != nil {
		return 0, err
	}
	return result.ModifiedCount, nil
}

func (t *BMongo) UserLogs(ctx context.Context, filter bson.M, page, pageSize int64) ([]bson.M, int64, error) {
	skip, limit, err := PageBounds(page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	pageSize = limit
	opts := options.Find()
	opts.SetSkip(skip)
	opts.SetLimit(pageSize)
	opts.SetSort(bson.D{{Key: "addTime", Value: 1}})
	opts.SetProjection(bson.M{"password": 0, "passwordHash": 0, "credentialVersion": 0})

	cursor, err := t.database.Collection(t.managerCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()
	var data []bson.M
	if err := cursor.All(ctx, &data); err != nil {
		return nil, 0, err
	}
	total, err := t.database.Collection(t.managerCollection).CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return data, total, nil
}

func stringPointerValue(value any) (string, bool) {
	pointer, ok := value.(*string)
	if !ok || pointer == nil {
		return "", false
	}
	return *pointer, true
}

func int32PointerValue(value any) (int32, bool) {
	pointer, ok := value.(*int32)
	if !ok || pointer == nil {
		return 0, false
	}
	return *pointer, true
}

type Role struct {
	CreateAt time.Time `bson:"createAt" json:"createAt"`
	UpdateAt time.Time `bson:"updateAt" json:"updateAt"`
	Name     string    `bson:"name" json:"name"`
	Roles    []int     `bson:"roles" json:"roles"`
}

func (t *BMongo) Roles(ctx context.Context, m bson.M, page, pageSize int64) ([]bson.M, int64, error) {
	skip, limit, err := PageBounds(page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	pageSize = limit
	opts := options.Find()
	opts.SetSkip(skip)
	opts.SetLimit(pageSize)
	opts.SetSort(bson.D{{Key: "createAt", Value: 1}})

	cursor, err := t.database.Collection(t.roleCollection).Find(ctx, m, opts)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()
	var data []bson.M
	if err := cursor.All(ctx, &data); err != nil {
		return nil, 0, err
	}
	total, err := t.database.Collection(t.roleCollection).CountDocuments(ctx, m)
	if err != nil {
		return nil, 0, err
	}
	return data, total, nil
}

func (t *BMongo) AddRole(ctx context.Context, role *Role) error {

	role.CreateAt = time.Now()
	_, err := t.database.Collection(t.roleCollection).InsertOne(ctx, role)
	return err
}

func (t *BMongo) DeleteRole(ctx context.Context, id string) (int64, error) {
	if id == "" {
		return 0, errors.New("id is required")
	}

	filter := bson.M{}
	if id != "" {
		nid, err := bson.ObjectIDFromHex(id)
		if err != nil {
			return 0, err
		}
		filter["_id"] = nid
	}
	result, err := t.database.Collection(t.roleCollection).DeleteOne(ctx, filter)
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

func (t *BMongo) EditRole(ctx context.Context, id string, data map[string]any) (int64, error) {
	if id == "" {
		return 0, errors.New("id is required")
	}
	filter := bson.M{}
	if id != "" {
		nid, err := bson.ObjectIDFromHex(id)
		if err != nil {
			return 0, err
		}
		filter["_id"] = nid
	}

	var values bson.D

	if v, ok := data["roles"]; ok {
		values = append(values, bson.E{Key: "roles", Value: v})
	}
	if v, ok := data["detail"]; ok {
		if cast.ToString(v) != "" {
			values = append(values, bson.E{Key: "detail", Value: v})
		}
	}
	values = append(values, bson.E{Key: "updateAt", Value: time.Now()})

	update := bson.D{
		{Key: "$set", Value: values},
	}

	result, err := t.database.Collection(t.roleCollection).UpdateOne(ctx, filter, update)
	if err != nil {
		return 0, err
	}
	return result.ModifiedCount, nil
}

func (t *BMongo) LogsByPod(ctx context.Context, hostname string) ([]bson.M, error) {

	filter := bson.M{}
	if hostname != "" {
		filter["hostName"] = hostname
	}
	opts := options.Find()
	opts.SetSkip(0)
	opts.SetLimit(10)
	opts.SetSort(bson.D{{Key: "addTime", Value: -1}})

	cursor, err := t.database.Collection(t.eventCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()
	var data []bson.M
	if err := cursor.All(ctx, &data); err != nil {
		return nil, err
	}
	return data, nil
}

func (t *BMongo) AddConfig(ctx context.Context, config *capture.Config) error {

	var data = struct {
		Id     string         `bson:"_id"`
		Config capture.Config `bson:"config"`
	}{
		Id:     "config",
		Config: *config,
	}

	_, err := t.database.Collection(t.configCollection).UpdateOne(ctx,
		bson.M{"_id": "config"},
		bson.M{"$set": bson.M{"config": data.Config}}, options.UpdateOne().SetUpsert(true))
	return err
}

// IndexSize preserves the API's Key/Value array representation across driver versions.
type IndexSize struct {
	Key   string `json:"Key"`
	Value any    `json:"Value"`
}

type CollectionState struct {
	Name             string      `json:"name" bson:"ns"`
	Count            int32       `json:"count" bson:"count"`
	Size             int32       `json:"size" bson:"size"`
	Indexes          int32       `json:"indexes" bson:"nindexes"`
	IndexSizes       bson.D      `json:"-" bson:"indexSizes"`
	IndexSizeDetails []IndexSize `json:"indexSizes" bson:"-"`
	StorageSize      int32       `json:"storageSize" bson:"storageSize"`
	TotalIndexSize   int32       `json:"totalIndexSize" bson:"totalIndexSize"`
	Sharded          bool        `json:"sharded" bson:"sharded"`
}

// configuredCollectionNames snapshots the configured physical collection names.
// Empty names are excluded and aliases pointing to the same collection are deduplicated.
func configuredCollectionNames(collections map[string]string) []string {
	names := make([]string, 0, len(collections))
	seen := make(map[string]struct{}, len(collections))
	for _, name := range collections {
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (t *BMongo) MongoDetail(ctx context.Context) ([]CollectionState, error) {

	var err error

	// An empty allowlist must not fall back to listing the entire database.
	if len(t.detailCollections) == 0 {
		return []CollectionState{}, nil
	}
	filter := bson.D{{Key: "name", Value: bson.D{{Key: "$in", Value: t.detailCollections}}}}
	collections, err := t.database.ListCollectionNames(ctx, filter)
	if err != nil {
		return nil, err
	}

	collectionStates := make([]CollectionState, 0, len(collections))
	for _, collection := range collections {

		var colState CollectionState
		cmd := bson.D{
			{Key: "collStats", Value: collection},
		}
		if cmderr := t.database.RunCommand(ctx, cmd).Decode(&colState); cmderr != nil {
			err = errors.Join(err, fmt.Errorf("error getting stats for %s: %w", collection, cmderr))
			continue
		}
		colState.IndexSizeDetails = make([]IndexSize, 0, len(colState.IndexSizes))
		for _, index := range colState.IndexSizes {
			colState.IndexSizeDetails = append(colState.IndexSizeDetails, IndexSize{Key: index.Key, Value: index.Value})
		}
		colState.Name = collection
		collectionStates = append(collectionStates, colState)
	}
	if err != nil {
		return nil, err
	}
	return collectionStates, nil
}

func (t *BMongo) ConfigInfo(ctx context.Context) (*capture.Config, error) {

	filter := bson.M{
		"_id": "config",
	}

	var data struct {
		Id     string         `bson:"_id"`
		Config capture.Config `bson:"config"`
	}
	if err := t.database.Collection(t.configCollection).FindOne(ctx, filter).Decode(&data); err != nil {
		return nil, err
	}
	return &data.Config, nil
}

type Tenants struct {
	Id       string    `bson:"_id" json:"id"`
	CreateAt time.Time `bson:"createAt" json:"createAt"`
	Code     string    `bson:"code" json:"code"`
	UpdateAt time.Time `bson:"updateAt" json:"updateAt"`
	Mongo    Mongo     `bson:"mongo" json:"mongo"`
	Redis    Redis     `bson:"redis" json:"redis"`
}
type Mongo struct {
	Host       string    `bson:"host" json:"host"`
	GCPHost    string    `bson:"gcpHost" json:"gcpHost"`
	Port       string    `bson:"port" json:"port"`
	DbName     string    `bson:"dbName" json:"dbName"`
	DbUsername string    `bson:"dbUsername" json:"dbUsername"`
	DbPassword string    `bson:"dbPassword" json:"dbPassword"`
	SSL        TenantSSL `bson:"ssl" json:"ssl"`
}
type Redis struct {
	Host     string    `bson:"host" json:"host"`
	GCPHost  string    `bson:"gcpHost" json:"gcpHost"`
	Port     string    `bson:"port" json:"port"`
	Password string    `bson:"password" json:"password"`
	SSL      TenantSSL `bson:"ssl" json:"ssl"`
}

type TenantSSL struct {
	On                bool   `bson:"on" json:"on"`
	VerifyCertificate bool   `bson:"verifyCertificate" json:"verifyCertificate"`
	HotReload         bool   `bson:"hotReload" json:"hotReload"`
	CertFile          string `bson:"certFile" json:"certFile"`
}

func (t *BMongo) TenantsAdd(ctx context.Context, tenant *Tenants) (string, error) {

	lastId := tenant.Id
	if lastId == "" {
		lastId = bson.NewObjectID().Hex()
		tenant.Id = lastId
	}

	_, err := t.database.Collection(t.tenantCollection).InsertOne(ctx, tenant)
	if err != nil {
		return "", err
	}

	return lastId, err
}

func (t *BMongo) TenantsDelete(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("id is required")
	}

	_, err := t.database.Collection(t.tenantCollection).DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (t *BMongo) TenantsEdit(ctx context.Context, id string, tenants *Tenants) error {
	if id == "" {
		return errors.New("id is required")
	}

	data := bson.M{
		"$set": bson.M{
			"mongo":    tenants.Mongo,
			"redis":    tenants.Redis,
			"code":     tenants.Code,
			"updateAt": time.Now(),
		},
	}
	_, err := t.database.Collection(t.tenantCollection).UpdateOne(ctx, bson.M{"_id": id}, data)
	return err
}

func (t *BMongo) TenantsList(ctx context.Context, page, pageSize int64) ([]Tenants, int64, error) {

	skip, limit, err := PageBounds(page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	pageSize = limit
	opts := options.Find()
	opts.SetSkip(skip)
	opts.SetLimit(pageSize)
	opts.SetSort(bson.D{{Key: "createAt", Value: 1}})

	filter := bson.M{}

	cursor, err := t.database.Collection(t.tenantCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()
	var data []Tenants
	if err := cursor.All(ctx, &data); err != nil {
		return nil, 0, err
	}
	total, err := t.database.Collection(t.tenantCollection).CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return data, total, nil

}

func (t *BMongo) TenantsInfo(ctx context.Context, id string) (*Tenants, error) {

	var tenant Tenants
	if err := t.database.Collection(t.tenantCollection).FindOne(ctx, bson.M{"_id": id}).Decode(&tenant); err != nil {
		return nil, err
	}
	return &tenant, nil
}
