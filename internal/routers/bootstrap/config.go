package bootstrap

import (
	"io/fs"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/helper/security"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Dependencies struct {
	Assets   fs.FS
	Modified map[string]time.Time
	Redis    redis.UniversalClient
	History  *bmongo.BMongo
	Workflow *mongo.Collection
	Prefix   string
	UI       ui.Ui
	Security security.HTTP
}
