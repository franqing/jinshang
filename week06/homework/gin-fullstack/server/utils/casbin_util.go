package utils

import (
	"sync"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"go.uber.org/zap"
)

// 注意：原实现使用 sync.Once，导致进程启动时若 DB 还没初始化完就触发缓存，
// 之后即使 /init/initdb 写入了 casbin_rule 也无法刷新，统一表现为「权限不足」。
// 这里改成「按需懒加载 + 可重置」：
//   - GetCasbin() 在 enforcer 为 nil 时尝试构建；构建失败（如 GVA_DB 还没好）不会污染状态
//   - ResetCasbin() 用于初始化数据库后重置 enforcer，下次访问会重新读最新策略
var (
	enforcerMu           sync.Mutex
	syncedCachedEnforcer *casbin.SyncedCachedEnforcer
)

// GetCasbin 获取casbin实例
func GetCasbin() *casbin.SyncedCachedEnforcer {
	enforcerMu.Lock()
	defer enforcerMu.Unlock()
	if syncedCachedEnforcer != nil {
		return syncedCachedEnforcer
	}
	if global.GVA_DB == nil {
		return nil
	}
	a, err := gormadapter.NewAdapterByDB(global.GVA_DB)
	if err != nil {
		zap.L().Error("适配数据库失败请检查casbin表是否为InnoDB引擎!", zap.Error(err))
		return nil
	}
	text := `
		[request_definition]
		r = sub, obj, act
		
		[policy_definition]
		p = sub, obj, act
		
		[role_definition]
		g = _, _
		
		[policy_effect]
		e = some(where (p.eft == allow))
		
		[matchers]
		m = r.sub == p.sub && keyMatch2(r.obj,p.obj) && r.act == p.act
		`
	m, err := model.NewModelFromString(text)
	if err != nil {
		zap.L().Error("字符串加载模型失败!", zap.Error(err))
		return nil
	}
	enforcer, err := casbin.NewSyncedCachedEnforcer(m, a)
	if err != nil {
		zap.L().Error("Casbin Enforcer 创建失败", zap.Error(err))
		return nil
	}
	enforcer.SetExpireTime(60 * 60)
	if err = enforcer.LoadPolicy(); err != nil {
		zap.L().Error("Casbin LoadPolicy 失败", zap.Error(err))
		return nil
	}
	syncedCachedEnforcer = enforcer
	return syncedCachedEnforcer
}

// ResetCasbin 重置 Casbin enforcer 缓存。
// 初始化数据库 / 重新初始化数据库后调用，让下次 GetCasbin() 基于最新 GVA_DB 重新加载策略。
func ResetCasbin() {
	enforcerMu.Lock()
	defer enforcerMu.Unlock()
	syncedCachedEnforcer = nil
}
