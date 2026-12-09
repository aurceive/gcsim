package blazinglionfang

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const icdKey = "blazing-lionfang-icd"

type Weapon struct {
	Index      int
	core       *core.Core
	char       *character.CharWrapper
	buff       bool
	generation int
	offSince   int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }

func (w *Weapon) Init() error {
	if w.core.Player.Active() != w.char.Index() {
		w.startOffField()
	}
	return nil
}

func (w *Weapon) startOffField() {
	w.offSince = w.core.F
	w.generation++
	generation := w.generation
	w.core.Tasks.Add(func() {
		if generation == w.generation && w.core.Player.Active() != w.char.Index() {
			w.buff = true
		}
	}, 5*60)
}

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{core: c, char: char}
	atk := make([]float64, attributes.EndStatType)
	atk[attributes.ATKP] = 0.15 + 0.05*float64(p.Refine)
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("blazing-lionfang-atk", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			if !w.buff {
				return nil
			}
			return atk
		},
	})
	c.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev, next := args[0].(int), args[1].(int)
		if prev == char.Index() && next != char.Index() {
			w.startOffField()
			return
		}
		if next != char.Index() || prev == char.Index() {
			return
		}
		if c.F-w.offSince >= 5*60 {
			w.buff = true
		}
		w.generation++
		generation := w.generation
		c.Tasks.Add(func() {
			if w.generation == generation && c.Player.Active() == char.Index() {
				w.buff = false
			}
		}, 10*60)
		if !w.buff || char.StatusDuration(icdKey) > 0 {
			return
		}
		char.AddStatus(icdKey, 14*60, true)
		c.QueueAttack(info.AttackInfo{
			ActorIndex: char.Index(),
			Abil:       "Blazing Lionfang",
			AttackTag:  attacks.AttackTagWeaponSkill,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Physical,
			Mult:       2.1 + 0.7*float64(p.Refine),
		}, combat.NewCircleHitOnTarget(c.Combat.Player(), nil, 3), 0, 1)
	}, fmt.Sprintf("blazing-lionfang-swap-%s", char.Base.Key.String()))
	return w, nil
}
