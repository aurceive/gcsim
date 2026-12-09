package main

import (
	"math"
	"os"
	"testing"

	"github.com/genshinsim/gcsim/pkg/catalog"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	excel "github.com/shizukayuki/excel-hk4e"
	"go.yaml.in/yaml/v4"
	"google.golang.org/protobuf/proto"
)

func TestLocalWeaponFallback(t *testing.T) {
	root, err := os.OpenRoot("..")
	if err != nil {
		t.Fatal(err)
	}

	oldRoot := projectRoot
	oldWeapons := excel.WeaponExcelConfigData
	projectRoot = root
	t.Cleanup(func() {
		projectRoot = oldRoot
		excel.WeaponExcelConfigData = oldWeapons
		root.Close()
	})

	for _, tt := range []struct {
		path, key, name string
		russian         string
		id              uint32
		weapon          keys.Weapon
	}{
		{"internal/weapons/claymore/blazinglionfang/config.yml", "blazinglionfang", "Blazing Lionfang", "Пламенный клык льва", 12438, keys.BlazingLionfang},
		{"internal/weapons/claymore/torrentsofspring/config.yml", "torrentsofspring", "Torrents of Spring", "Вешнее половодье", 12517, keys.TorrentsOfSpring},
		{"internal/weapons/bow/breezebornerefrain/config.yml", "breezebornerefrain", "Breezeborne Refrain", "Напевы нежного ветра", 15437, keys.BreezeborneRefrain},
		{"internal/weapons/catalyst/hymnofthemaelstrom/config.yml", "hymnofthemaelstrom", "Hymn of the Maelstrom", "Ода водоворота", 14524, keys.HymnOfTheMaelstrom},
		{"internal/weapons/sword/hereticsmoltenblade/config.yml", "hereticsmoltenblade", "Heretic's Molten Blade", "Расплавленный клинок еретика", 11435, keys.HereticsMoltenBlade},
		{"internal/weapons/catalyst/starsealededict/config.yml", "starsealededict", "Starsealed Edict", "", 14525, keys.StarsealedEdict},
		{"internal/weapons/catalyst/wintersheavyheart/config.yml", "wintersheavyheart", "Winter's Heavy Heart", "", 14437, keys.WintersHeavyHeart},
		{"internal/weapons/sword/newbough/config.yml", "newbough", "New Bough", "", 11437, keys.NewBough},
		{"internal/weapons/sword/beyondthechrysalis/config.yml", "beyondthechrysalis", "Beyond the Chrysalis", "За пределами кокона", 11522, keys.BeyondTheChrysalis},
		{"internal/weapons/sword/silverlight/config.yml", "silverlight", "Silver Light", "Серебряный свет", 11438, keys.SilverLight},
		{"internal/weapons/sword/whitelakefrostfeather/config.yml", "whitelakefrostfeather", "Whitelake Frostfeather", "Морозное перо белого озера", 11520, keys.WhitelakeFrostfeather},
	} {
		t.Run(tt.key, func(t *testing.T) {
			data, err := projectRoot.ReadFile(tt.path)
			if err != nil {
				t.Fatal(err)
			}
			cfg := &Config{}
			if err := yaml.Load(data, cfg, yaml.WithV4Defaults(), yaml.WithKnownFields()); err != nil {
				t.Fatal(err)
			}
			cfg.Path = tt.path
			compiled := &Compiled{
				Localization: map[string]Localization{
					"English": {WeaponNames: make(map[string]string)},
					"Russian": {WeaponNames: make(map[string]string)},
				},
			}
			excel.WeaponExcelConfigData = nil
			if err := compiled.build(cfg); err != nil {
				t.Fatal(err)
			}
			if cfg.Weapon.ref != nil {
				t.Fatal("expected local fallback")
			}
			if !proto.Equal(cfg.Weapon.Model, catalog.WeaponMap[tt.weapon]) {
				t.Fatalf("local and runtime weapon data differ: %v", cfg.Weapon.Model)
			}
			if got := compiled.Localization["English"].WeaponNames[cfg.Name]; got != tt.name {
				t.Fatalf("English name = %q", got)
			}
			if got := compiled.Localization["Russian"].WeaponNames[cfg.Name]; got != tt.russian {
				t.Fatalf("Russian name = %q, want %q", got, tt.russian)
			}
			excel.WeaponExcelConfigData = []*excel.Weapon{{Item: excel.Item{Id: tt.id}}}
			if spec, err := buildWeaponSpec(cfg); err != nil || spec.ref != nil {
				t.Fatalf("expected fallback for missing upstream name: %v, %v", spec, err)
			}
		})
	}

	cfg := &Config{
		Path:        "internal/weapons/catalyst/starsealededict/config.yml",
		Name:        "starsealededict",
		Override:    Override{Id: 14525},
		LocalWeapon: &LocalWeapon{Name: "Starsealed Edict", Data: "data.textproto"},
	}
	cfg.Override.Id = 1
	if _, err := buildLocalWeaponSpec(cfg); err == nil {
		t.Fatal("expected an error for a mismatched weapon ID")
	}
	cfg.Override.Id = 14525
	cfg.LocalWeapon.Data = "missing.textproto"
	if _, err := buildLocalWeaponSpec(cfg); err == nil {
		t.Fatal("expected an error for a missing data file")
	}
}

func TestNewLocalWeaponLevel90Stats(t *testing.T) {
	for _, tt := range []struct {
		key       keys.Weapon
		baseATK   float64
		stat      attributes.Stat
		secondary float64
	}{
		{keys.BlazingLionfang, 510, attributes.ER, 0.459},
		{keys.TorrentsOfSpring, 741, attributes.ATKP, 0.165},
	} {
		t.Run(tt.key.String(), func(t *testing.T) {
			stats, err := character.WeaponBaseStat(info.WeaponProfile{Level: 90, MaxLevel: 90}, catalog.WeaponMap[tt.key])
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(stats[attributes.BaseATK]-tt.baseATK) > 0.6 || math.Abs(stats[tt.stat]-tt.secondary) > 0.001 {
				t.Fatalf("level 90 base ATK = %v, secondary = %v; want %v and %v",
					stats[attributes.BaseATK], stats[tt.stat], tt.baseATK, tt.secondary)
			}
		})
	}
}
