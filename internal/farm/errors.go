package farm

import "errors"

var (
	ErrPlotNotFound            = errors.New("plot not found")
	ErrPlotNotEmpty            = errors.New("plot is not empty")
	ErrPlotNotGrowing          = errors.New("plot is not growing")
	ErrPlotNotMature           = errors.New("plot is not mature")
	ErrCropNotPlanted          = errors.New("crop not planted")
	ErrCropLocked              = errors.New("crop is not unlocked")
	ErrFertilizerNotFound      = errors.New("fertilizer not found")
	ErrFertilizerLimitExceeded = errors.New("fertilizer limit exceeded")
	ErrNotFriends              = errors.New("players are not friends")
	ErrCannotStealOwnPlot      = errors.New("cannot steal own plot")
	ErrStealLimitExceeded      = errors.New("steal limit exceeded")
	ErrNothingToSteal          = errors.New("nothing to steal")
	ErrRequestIDMissing        = errors.New("requestId is required")
	ErrRequestPending          = errors.New("request is pending")
)
