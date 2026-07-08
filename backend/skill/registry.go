package skill

import (
	"aiKill/backend/engine"
	"log"
	"sort"
)

// Registry 技能注册表 — 数据驱动
type Registry struct {
	specs map[string]*engine.SkillSpec
}

func NewRegistry() *Registry {
	r := &Registry{specs: make(map[string]*engine.SkillSpec)}
	r.registerAll()
	return r
}

func (r *Registry) Get(name string) *engine.SkillSpec {
	return r.specs[name]
}

func (r *Registry) List() []string {
	names := make([]string, 0, len(r.specs))
	for name := range r.specs {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// RegisterAllTriggers 将玩家的所有技能注册到引擎
func (r *Registry) RegisterAllTriggers(eng *engine.Engine, player *engine.Player) {
	for _, skillName := range player.Skills {
		spec := r.Get(skillName)
		if spec == nil {
			continue
		}
		eng.RegisterSkillSpec(player, spec)
		log.Printf("[Skill:Register] player=%s skill=%s trigger=%s", player.Name, spec.Name, spec.Trigger)
	}
}
