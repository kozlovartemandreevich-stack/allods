package sim

import "testing"

func TestAutoAttackVisibleFlag(t *testing.T) {
	prev := AutoAttackVisible()
	defer SetAutoAttackVisible(prev)

	SetAutoAttackVisible(true)
	if !AutoAttackVisible() {
		t.Fatal("expected AutoAttackVisible() == true")
	}
	SetAutoAttackVisible(false)
	if AutoAttackVisible() {
		t.Fatal("expected AutoAttackVisible() == false")
	}
}

func TestAutoAttackVisibleSkipsAutoSpellCaster(t *testing.T) {
	prev := AutoAttackVisible()
	SetAutoAttackVisible(true)
	defer SetAutoAttackVisible(prev)

	w, err := NewWorld(1, Bounds{Width: 16, Height: 16}, Mode(0), nil, []Entity{
		{
			ID:          1,
			Owner:       SelfSlot,
			X:           4,
			Y:           4,
			HP:          100,
			MaxHP:       100,
			Mana:        50,
			MaxMana:     50,
			ScanRange:   8,
			Reach:       4,
			KnownSpells: 1 << 1,
			AutoSpell:   1, // включён автокаст заклинания 1
		},
		{
			ID:        2,
			Owner:     1,
			X:         6,
			Y:         4,
			HP:        50,
			MaxHP:     50,
			ScanRange: 5,
			Reach:     1,
		},
	})
	if err != nil {
		t.Fatalf("NewWorld: %v", err)
	}
	w.spells = []SpellRule{{ID: 1, ManaCost: 15, Damaging: true}}
	w.relations.turnHostile(SelfSlot, 1)
	mageID := EntityID(1)

	// 1. Маны хватает (50 >= 15) -> автоатака НЕ перебивает автокаст
	w.stepAutoAttackVisible()
	i := indexOfEntity(w.entities, mageID)
	if i < 0 {
		t.Fatal("mage entity not found")
	}
	if w.entities[i].HasAttackTarget {
		t.Fatalf("auto-attack must not override unit with AutoSpell when Mana >= ManaCost")
	}

	// 2. Мана закончилась (5 < 15) -> маг автоматически переходит на автоатаку посохом/оружием
	w.entities[i].Mana = 5
	w.stepAutoAttackVisible()
	if !w.entities[i].HasAttackTarget {
		t.Fatalf("expected mage to fall back to auto-attack when Mana < ManaCost")
	}
}
