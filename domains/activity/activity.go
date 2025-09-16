package activity

// The activity log for tracking user actions and changes within the system.

import "time"

type Activity struct {
	ID string

	CreatedAt time.Time
}

// ###################################################
// #                 Constructors
// ###################################################

func NewActivity() *Activity {
	return &Activity{}
}

func NewEmptyActivity() *Activity {
	return &Activity{}
}

// ###################################################
// #                   Activity Funcs
// ###################################################
