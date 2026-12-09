package torrentsofspring

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	measureKey = "torrents-of-spring-measure"
	boostKey   = "torrents-of-spring-enhanced"
)

type Weapon struct {
	Index  int
	core   *core.Core
	char   *character.CharWrapper
	refine int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }

func (w *Weapon) Init() error {
	for _, member := range w.core.Player.Chars() {
		if other, ok := member.Equip.Weapon.(*Weapon); ok && other.char.Index() < w.char.Index() {
			return nil
		}
	}
	for _, member := range w.core.Player.Chars() {
		ch := member
		ch.AddReactBonusMod(character.ReactBonusMod{
			Base: modifier.NewBase("torrents-of-spring-team", -1),
			Amount: func(ai info.AttackInfo) float64 {
				if ch.Index() != w.core.Player.Active() || ai.AttackTag != attacks.AttackTagDirectStellarConduct {
					return 0
				}
				best := 0.0
				for _, member := range w.core.Player.Chars() {
					other, ok := member.Equip.Weapon.(*Weapon)
					if !ok || other.char.StatusDuration(measureKey) == 0 {
						continue
					}
					bonus := 0.15 + 0.05*float64(other.refine)
					if other.char.StatusDuration(boostKey) > 0 {
						bonus *= 2
					}
					best = max(best, bonus)
				}
				return best
			},
		})
	}
	return nil
}

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{core: c, char: char, refine: p.Refine}
	atk := make([]float64, attributes.EndStatType)
	baseATK := 0.12 + 0.04*float64(p.Refine)
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("torrents-of-spring-atk", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			atk[attributes.ATKP] = baseATK
			if char.StatusDuration(measureKey) > 0 && char.StatusDuration(boostKey) > 0 {
				atk[attributes.ATKP] += baseATK
			}
			return atk
		},
	})
	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		hit, ok := args[1].(*info.AttackEvent)
		if !ok || hit.Info.ActorIndex != char.Index() {
			return
		}
		if hit.Info.Element == attributes.Electro {
			enhanced := char.StatusDuration(measureKey) > 0 && char.StatusDuration(boostKey) > 0
			char.AddStatus(measureKey, 15*60, true)
			if enhanced {
				char.AddStatus(boostKey, 15*60, true)
			}
		}
		if char.StatusDuration(measureKey) > 0 && hit.Info.AttackTag == attacks.AttackTagDirectStellarConduct {
			char.AddStatus(boostKey, char.StatusDuration(measureKey), true)
		}
	}, fmt.Sprintf("torrents-of-spring-hit-%s", char.Base.Key.String()))
	c.Events.Subscribe(event.OnStellarConduct, func(args ...any) {
		hit, ok := args[1].(*info.AttackEvent)
		if ok && hit.Info.ActorIndex == char.Index() && char.StatusDuration(measureKey) > 0 {
			char.AddStatus(boostKey, char.StatusDuration(measureKey), true)
		}
	}, fmt.Sprintf("torrents-of-spring-reaction-%s", char.Base.Key.String()))
	return w, nil
}
