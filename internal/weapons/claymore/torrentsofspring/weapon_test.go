package torrentsofspring

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/beidou"
	_ "github.com/genshinsim/gcsim/internal/characters/diluc"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func TestActiveBonusAndIndependentWielders(t *testing.T) {
	c, err := core.New(core.Opt{})
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range []struct {
		char   keys.Char
		refine int
	}{{keys.Beidou, 1}, {keys.Diluc, 5}} {
		p := testhelper.DefaultProfile(spec.char, keys.TorrentsOfSpring)
		p.Weapon.Refine = spec.refine
		if _, err := c.AddChar(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Player.InitializeTeam(); err != nil {
		t.Fatal(err)
	}
	check := func(label string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-8 {
			t.Errorf("%s = %v, want %v", label, got, want)
		}
	}
	reaction := info.AttackInfo{AttackTag: attacks.AttackTagDirectStellarConduct}
	check("base ATK R1", c.Player.ByIndex(0).Stat(attributes.ATKP)-c.Player.ByIndex(0).BaseStats[attributes.ATKP], 0.16)
	check("base ATK R5", c.Player.ByIndex(1).Stat(attributes.ATKP)-c.Player.ByIndex(1).BaseStats[attributes.ATKP], 0.32)
	check("no buff before hit", c.Player.ByIndex(0).ReactBonus(reaction), 0)
	hit := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: 1, Element: attributes.Electro}}
	c.Events.Emit(event.OnEnemyHit, nil, hit)
	check("active character bonus", c.Player.ByIndex(0).ReactBonus(reaction), 0.4)
	check("off-field character has no bonus", c.Player.ByIndex(1).ReactBonus(reaction), 0)
	c.Events.Emit(event.OnStellarConduct, nil, hit)
	check("enhanced R5 ATK", c.Player.ByIndex(1).Stat(attributes.ATKP)-c.Player.ByIndex(1).BaseStats[attributes.ATKP], 0.64)
	check("enhanced reaction", c.Player.ByIndex(0).ReactBonus(reaction), 0.8)
	c.F = 300
	c.Events.Emit(event.OnEnemyHit, nil, &info.AttackEvent{Info: info.AttackInfo{ActorIndex: 0, Element: attributes.Electro}})
	c.Events.Emit(event.OnEnemyHit, nil, hit)
	c.Player.SetActive(1)
	check("bonus follows active character", c.Player.ByIndex(1).ReactBonus(reaction), 0.8)
	c.F = 900
	check("refresh preserves enhanced effect", c.Player.ByIndex(1).ReactBonus(reaction), 0.8)
	c.F = 1200
	check("buff expires", c.Player.ByIndex(1).ReactBonus(reaction), 0)
	check("enhanced ATK expires", c.Player.ByIndex(1).Stat(attributes.ATKP)-c.Player.ByIndex(1).BaseStats[attributes.ATKP], 0.32)
}
