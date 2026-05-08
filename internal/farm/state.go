package farm

import (
	"time"

	"farmgame/internal/domain"
)

const (
	PlotStateEmpty   = 0
	PlotStateGrowing = 1
	PlotStateMature  = 2
	PlotStateWither  = 3
)

func VisibleState(plot domain.FarmPlot, now time.Time) int {
	if plot.CropID == nil || plot.MatureAt == nil || plot.WitherAt == nil {
		return PlotStateEmpty
	}
	if now.Before(*plot.MatureAt) {
		return PlotStateGrowing
	}
	if now.Before(*plot.WitherAt) {
		return PlotStateMature
	}
	return PlotStateWither
}

func PlotView(plot domain.FarmPlot, now time.Time) domain.FarmPlot {
	plot.PlotState = VisibleState(plot, now)
	return plot
}
