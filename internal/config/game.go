package config

import (
	"fmt"
	"os"
	"sort"

	"gopkg.in/yaml.v3"
)

type GameConfig struct {
	Crops       CropConfigFile
	Levels      LevelConfigFile
	Fertilizers FertilizerConfigFile
}

type CropConfigFile struct {
	Version int                   `yaml:"version"`
	Crops   map[string]CropConfig `yaml:"crops"`
}

type CropConfig struct {
	Name                string `yaml:"name"`
	SeedItemID          string `yaml:"seedItemId"`
	UnlockLevel         int    `yaml:"unlockLevel"`
	GrowSeconds         int    `yaml:"growSeconds"`
	WitherSeconds       int    `yaml:"witherSeconds"`
	BaseYield           int    `yaml:"baseYield"`
	HarvestGoldPerYield int    `yaml:"harvestGoldPerYield"`
	HarvestExp          int    `yaml:"harvestExp"`
	MaxStealCount       int    `yaml:"maxStealCount"`
	MaxStealRatioBP     int    `yaml:"maxStealRatioBp"`
	StealRatioPerTimeBP int    `yaml:"stealRatioPerTimeBp"`
}

type LevelConfigFile struct {
	Version int           `yaml:"version"`
	Levels  []LevelConfig `yaml:"levels"`
}

type LevelConfig struct {
	Level           int   `yaml:"level"`
	ExpRequired     int64 `yaml:"expRequired"`
	MaxPlots        int   `yaml:"maxPlots"`
	DailyStealLimit int   `yaml:"dailyStealLimit"`
	MaxFriends      int   `yaml:"maxFriends"`
}

type FertilizerConfigFile struct {
	Version     int                         `yaml:"version"`
	Fertilizers map[string]FertilizerConfig `yaml:"fertilizers"`
}

type FertilizerConfig struct {
	Name          string `yaml:"name"`
	ReduceSeconds int    `yaml:"reduceSeconds"`
	MaxPerCrop    int    `yaml:"maxPerCrop"`
}

func LoadGameConfig(cropsPath string, levelsPath string, fertilizersPath string) (*GameConfig, error) {
	crops, err := loadYAML[CropConfigFile](cropsPath)
	if err != nil {
		return nil, err
	}
	levels, err := loadYAML[LevelConfigFile](levelsPath)
	if err != nil {
		return nil, err
	}
	fertilizers, err := loadYAML[FertilizerConfigFile](fertilizersPath)
	if err != nil {
		return nil, err
	}
	sort.Slice(levels.Levels, func(i, j int) bool {
		return levels.Levels[i].Level < levels.Levels[j].Level
	})
	return &GameConfig{Crops: crops, Levels: levels, Fertilizers: fertilizers}, nil
}

func (g *GameConfig) Crop(cropID string) (CropConfig, bool) {
	crop, ok := g.Crops.Crops[cropID]
	return crop, ok
}

func (g *GameConfig) Fertilizer(itemID string) (FertilizerConfig, bool) {
	fertilizer, ok := g.Fertilizers.Fertilizers[itemID]
	return fertilizer, ok
}

func (g *GameConfig) LevelForExp(exp int64) LevelConfig {
	if len(g.Levels.Levels) == 0 {
		return LevelConfig{Level: 1, MaxPlots: 6, DailyStealLimit: 20, MaxFriends: 50}
	}
	current := g.Levels.Levels[0]
	for _, level := range g.Levels.Levels {
		if exp >= level.ExpRequired {
			current = level
			continue
		}
		break
	}
	return current
}

func loadYAML[T any](path string) (T, error) {
	var out T
	content, err := os.ReadFile(path)
	if err != nil {
		return out, fmt.Errorf("read %s: %w", path, err)
	}
	if err := yaml.Unmarshal(content, &out); err != nil {
		return out, fmt.Errorf("parse %s: %w", path, err)
	}
	return out, nil
}
