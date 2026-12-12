package casbin

import (
	"fmt"
	"log"
	"os"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	etcdwatcher "github.com/casbin/etcd-watcher/v2"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/authentication/models"
)

const rbacRoutingPermissionModel = `[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && r.obj == p.obj && (regexMatch(r.act, p.act) || p.act == "*") || r.sub == "1"`

var RBACEnforcer *casbin.Enforcer

func NewCasbinEnforcer(endpoints []string) {

	w, err := etcdwatcher.NewWatcher(endpoints, fmt.Sprintf("%s_auth_api_rule", os.Getenv("NAMESPACE")))
	if err != nil {
		log.Fatalln("msg", "casbin NewWatcher failed", "err", err.Error())
	}

	a, err := gormadapter.NewAdapterByDBWithCustomTable(fit.DB, &models.ApiRule{}, models.ApiRule{}.TableName())
	if err != nil {
		log.Fatalln("msg", "casbin NewAdapterByDBWithCustomTable failed", "err", err.Error())
	}

	m, err := model.NewModelFromString(rbacRoutingPermissionModel)
	if err != nil {
		log.Fatalln("msg", "casbin NewModelFromString failed", "err", err.Error())
	}

	RBACEnforcer, err = casbin.NewEnforcer(m, a)
	if err != nil {
		log.Fatalln("msg", "casbin NewEnforcer failed", "err", err.Error())
	}

	if err = RBACEnforcer.SetWatcher(w); err != nil {
		flog.Error("", zap.Error(err))
	}
}
