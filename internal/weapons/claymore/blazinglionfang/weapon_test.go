package blazinglionfang

import (
	"math"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/beidou"
	_ "github.com/genshinsim/gcsim/internal/characters/kaeya"
	_ "github.com/genshinsim/gcsim/internal/weapons/sword/dullblade"
	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func TestOffFieldBuffSwapDamageAndExpiry(t *testing.T) {
	for _, tt := range []struct {
		name   string
		refine int
		atk    float64
		damage float64
	}{
		{"R1", 1, 0.2, 2.8},
		{"R5", 5, 0.4, 5.6},
	} {
		t.Run(tt.name, func(t *testing.T) {
			testOffFieldBuffSwapDamageAndExpiry(t, tt.refine, tt.atk, tt.damage)
		})
	}
}

func testOffFieldBuffSwapDamageAndExpiry(t *testing.T, refine int, atkBonus, damage float64) {
	t.Helper()
	c, err := core.New(core.Opt{})
	if err != nil {
		t.Fatal(err)
	}
	c.Combat.SetPlayer(avatar.New(c, info.Point{}, 1))
	c.Combat.AddEnemy(enemy.New(c, info.EnemyProfile{Level: 100, Resist: make(map[attributes.Element]float64)}))
	for _, spec := range []struct {
		char   keys.Char
		weapon keys.Weapon
	}{{keys.Kaeya, keys.DullBlade}, {keys.Beidou, keys.BlazingLionfang}} {
		p := testhelper.DefaultProfile(spec.char, spec.weapon)
		p.Weapon.Refine = refine
		if _, err := c.AddChar(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Player.InitializeTeam(); err != nil {
		t.Fatal(err)
	}
	char := c.Player.ByIndex(1)
	baseATK := char.Stat(attributes.ATKP)
	check := func(label string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-8 {
			t.Errorf("%s = %v, want %v", label, got, want)
		}
	}
	hits := 0
	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		hit := args[1].(*info.AttackEvent)
		if hit.Info.Abil == "Blazing Lionfang" {
			hits++
			check("damage multiplier", hit.Info.Mult, damage)
			if hit.Info.Element != attributes.Physical {
				t.Error("expected assumed Physical damage")
			}
		}
	}, "lionfang-test")
	c.F = 299
	c.Tasks.Run()
	check("before 5s", char.Stat(attributes.ATKP)-baseATK, 0)
	c.F = 300
	c.Tasks.Run()
	check("after 5s", char.Stat(attributes.ATKP)-baseATK, atkBonus)
	c.Player.SetActive(1)
	c.Events.Emit(event.OnCharacterSwap, 0, 1)
	c.F = 301
	c.Tasks.Run()
	if hits != 1 {
		t.Fatalf("swap hits = %d, want 1", hits)
	}
	c.F = 310
	c.Player.SetActive(0)
	c.Events.Emit(event.OnCharacterSwap, 1, 0)
	c.F = 610
	c.Tasks.Run()
	c.Player.SetActive(1)
	c.Events.Emit(event.OnCharacterSwap, 0, 1)
	c.F = 611
	c.Tasks.Run()
	if hits != 1 {
		t.Fatalf("hits during cooldown = %d, want 1", hits)
	}
	c.F = 1209
	c.Tasks.Run()
	check("before 10s on-field", char.Stat(attributes.ATKP)-baseATK, atkBonus)
	c.F = 1210
	c.Tasks.Run()
	check("after 10s on-field", char.Stat(attributes.ATKP)-baseATK, 0)
	c.F = 1211
	c.Player.SetActive(0)
	c.Events.Emit(event.OnCharacterSwap, 1, 0)
	c.F = 1511
	c.Tasks.Run()
	c.Player.SetActive(1)
	c.Events.Emit(event.OnCharacterSwap, 0, 1)
	c.F = 1512
	c.Tasks.Run()
	if hits != 2 {
		t.Fatalf("hits after cooldown = %d, want 2", hits)
	}
}
