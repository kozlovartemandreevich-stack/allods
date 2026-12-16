package sim

import "sync/atomic"

var autoAttackVisible atomic.Bool

// SetAutoAttackVisible включает или выключает автоатаку для юнитов игрока:
// когда герой стоит без приказа и в его зоне видимости появляется живой враг,
// герой автоматически атакует ближайшего видимого противника.
// По умолчанию выключено (на ПК и в тестах поведение оригинала не меняется).
func SetAutoAttackVisible(on bool) { autoAttackVisible.Store(on) }

// AutoAttackVisible возвращает текущее состояние автоатаки видимых врагов.
func AutoAttackVisible() bool { return autoAttackVisible.Load() }

// stepAutoAttackVisible запускает автоатаку для свободных юнитов игрока,
// не перебивая ручное движение, отступление, каст заклинаний или подбор лута.
func (w *World) stepAutoAttackVisible() {
	if !autoAttackVisible.Load() || w.tick%4 != 0 {
		return
	}
	for i := range w.entities {
		e := &w.entities[i]
		if e.Owner != SelfSlot || !e.Alive() || e.OffMap {
			continue
		}
		if e.HasTarget || (e.HasAttackTarget && !e.PursuitIdle) {
			continue
		}
		// Автокаст заклинаний имеет приоритет над автоатакой оружием, ПОКА ХВАТАЕТ МАНЫ:
		// если у мага выбрано автозаклинание (AutoSpell) и маны достаточно для его каста —
		// даём магу кастовать; когда мана закончилась — переходим на обычную автоатаку оружием/посохом!
		if e.CastWait > 0 || e.AdmittedBookSpell != 0 {
			continue
		}
		if e.AutoSpell != 0 {
			if rule, ok := w.bookSpell(*e, uint32(e.AutoSpell)); ok && e.Mana >= rule.ManaCost {
				continue
			}
		}
		if w.shortRangeMage(i) {
			continue
		}
		if e.PendingOrder.Kind != PendingNone || w.castHolds(i, waitCastAction) || w.stoneCursed(i) {
			continue
		}
		if e.ActorState == actorStateRetreat || e.ActorState == actorStateFollow {
			continue
		}
		if _, using := w.structureUseIndex(e.ID); using {
			continue
		}

		live, _ := w.actorCandidates(i)
		if len(live) == 0 {
			continue
		}
		best := -1
		var bestDist int64 = 1 << 30
		selfCell := cellOf(e)
		for _, ci := range live {
			if ci == i {
				continue
			}
			c := &w.entities[ci]
			if !c.Alive() || c.OffMap || !w.hostileTo(e, c) || w.invisibleToActor(i, ci) {
				continue
			}
			d := selfCell.chebyshevTo(cellOf(c))
			if d < bestDist {
				bestDist = d
				best = ci
			}
		}
		if best >= 0 {
			w.orderAttack(i, w.entities[best].ID)
		}
	}
}
