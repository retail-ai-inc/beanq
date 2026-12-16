package mongostore

import (
	"reflect"
	"testing"

	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestLiteralAccountFilter(t *testing.T) {
	if len(accountFilter("")) != 0 {
		t.Fatal("empty account should match all accounts")
	}
	want := bson.M{"account": bson.M{"$regex": `a\.\*\+b`, "$options": "i"}}
	if !reflect.DeepEqual(accountFilter("a.*+b"), want) {
		t.Fatal("search must be literal")
	}
}

func TestTenantConversion(t *testing.T) {
	v := identity.Tenant{Id: "shop-01", Code: "one", Mongo: identity.Mongo{DbName: "db", SSL: identity.TenantSSL{VerifyCertificate: true}}, Redis: identity.Redis{Port: "6379", SSL: identity.TenantSSL{On: true}}}
	if decodeTenant(encodeTenant(v)) != v {
		t.Fatal("tenant conversion changed settings")
	}
}
