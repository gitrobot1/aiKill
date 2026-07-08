package skill

import "aiKill/backend/engine"

func (r *Registry) registerAll() {
	r.registerLordSkills()
	r.registerStandardSkills()
}

// registerLordSkills 主公技
// 当前所有主公技都暂时禁用（Trigger/Steps 不正确会导致 panic）
func (r *Registry) registerLordSkills() {
	// 全部禁用，避免触发器配置错误导致 panic
	_ = engine.EventUseCard
}

// registerStandardSkills 标准武将技能
// 全部暂时禁用，避免 Steps 系统不完整导致 panic
func (r *Registry) registerStandardSkills() {
	// 全部禁用
	_ = engine.EventDamageEnd
}
