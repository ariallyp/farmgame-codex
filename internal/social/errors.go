package social

import "errors"

var (
	ErrInvalidTarget   = errors.New("invalid target player")
	ErrRequestNotFound = errors.New("friend request not found")
	ErrNotFriends      = errors.New("players are not friends")
)
