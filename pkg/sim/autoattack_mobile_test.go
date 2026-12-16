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
