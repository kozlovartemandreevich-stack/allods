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
			ID:        1,
			Owner:     SelfSlot,
			X:         4,
			Y:         4,
			HP:        100,
			MaxHP:     100,
			ScanRange: 8,
			Reach:     4,
			AutoSpell: 1, // включён автокаст заклинания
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
	mageID := EntityID(1)

	w.stepAutoAttackVisible()
	i := indexOfEntity(w.entities, mageID)
	if i < 0 {
		t.Fatal("mage entity not found")
	}
	if w.entities[i].HasAttackTarget {
		t.Fatalf("auto-attack must not override unit with AutoSpell != 0")
	}
}
