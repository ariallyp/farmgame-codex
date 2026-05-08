package domain

import "time"

type PlayerProfile struct {
	PlayerID  int64     `db:"player_id" json:"playerId"`
	OpenID    string    `db:"open_id" json:"openId"`
	Nickname  string    `db:"nickname" json:"nickname"`
	AvatarURL string    `db:"avatar_url" json:"avatarUrl"`
	Status    int       `db:"status" json:"status"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

type PlayerProgression struct {
	PlayerID          int64     `db:"player_id" json:"playerId"`
	Level             int       `db:"level" json:"level"`
	Exp               int64     `db:"exp" json:"exp"`
	UnlockedPlotCount int       `db:"unlocked_plot_count" json:"unlockedPlotCount"`
	DailyStealLimit   int       `db:"daily_steal_limit" json:"dailyStealLimit"`
	FriendLimit       int       `db:"friend_limit" json:"friendLimit"`
	CreatedAt         time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt         time.Time `db:"updated_at" json:"updatedAt"`
}

type PlayerWallet struct {
	PlayerID  int64     `db:"player_id" json:"playerId"`
	Gold      int64     `db:"gold" json:"gold"`
	Version   int64     `db:"version" json:"version"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

type PlayerItem struct {
	PlayerID  int64     `db:"player_id" json:"playerId"`
	ItemID    string    `db:"item_id" json:"itemId"`
	Quantity  int64     `db:"quantity" json:"quantity"`
	Version   int64     `db:"version" json:"version"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

type FarmPlot struct {
	PlayerID            int64      `db:"player_id" json:"playerId"`
	PlotIndex           int        `db:"plot_index" json:"plotIndex"`
	PlotInstanceID      *string    `db:"plot_instance_id" json:"plotInstanceId,omitempty"`
	CropID              *string    `db:"crop_id" json:"cropId,omitempty"`
	CropConfigVersion   *int       `db:"crop_config_version" json:"cropConfigVersion,omitempty"`
	PlotState           int        `db:"plot_state" json:"plotState"`
	PlantedAt           *time.Time `db:"planted_at" json:"plantedAt,omitempty"`
	MatureAt            *time.Time `db:"mature_at" json:"matureAt,omitempty"`
	WitherAt            *time.Time `db:"wither_at" json:"witherAt,omitempty"`
	BaseYield           *int       `db:"base_yield" json:"baseYield,omitempty"`
	RemainingYield      *int       `db:"remaining_yield" json:"remainingYield,omitempty"`
	HarvestGoldPerYield *int       `db:"harvest_gold_per_yield" json:"harvestGoldPerYield,omitempty"`
	HarvestExp          *int       `db:"harvest_exp" json:"harvestExp,omitempty"`
	MaxStealCount       *int       `db:"max_steal_count" json:"maxStealCount,omitempty"`
	MaxStealRatioBP     *int       `db:"max_steal_ratio_bp" json:"maxStealRatioBp,omitempty"`
	StealRatioPerTimeBP *int       `db:"steal_ratio_per_time_bp" json:"stealRatioPerTimeBp,omitempty"`
	FertilizerCount     int        `db:"fertilizer_count" json:"fertilizerCount"`
	HarvestRequestID    *string    `db:"harvest_request_id" json:"harvestRequestId,omitempty"`
	Version             int64      `db:"version" json:"version"`
	UpdatedAt           time.Time  `db:"updated_at" json:"updatedAt"`
}
