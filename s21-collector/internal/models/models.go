package models

import "time"

type AvailableProject struct {
	SchoolLogin string
	ProjectName string
	SlotsCount  int
	ClosestSlot time.Time
	ProjectId   int64
	UpdatedAt   time.Time
}

type ActiveRegistration struct {
	ProjectName      string
	StartTime        time.Time
	SchoolLogin      string
	ReviewerLogin    string
	ReviewerLocation string
	ProjectId        int64
	UpdatedAt        time.Time
}
