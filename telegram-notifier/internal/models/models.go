package models

import "time"

type StatusUpdate struct {
	Projects      []AvailableProject
	Registrations []ActiveRegistration
}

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
