package models

import "time"

type TimeslotsResponse struct {
	Data TimeslotsForReviewData `json:"data"`
}

type TimeslotsForReviewData struct {
	Student StudentQueries `json:"student"`
}

type StudentQueries struct {
	GetNameLessStudentTimeslotsForReview CalendarNamelessTimeSlotResponse `json:"getNameLessStudentTimeslotsForReview"`
}

type CalendarNamelessTimeSlotResponse struct {
	CheckDuration      int                        `json:"checkDuration"`
	ProjectReviewsInfo ProjectReviewsInfo         `json:"projectReviewsInfo"`
	TimeSlots          []CalendarNamelessTimeSlot `json:"timeSlots"`
	Typename           string                     `json:"__typename"`
}

type ProjectReviewsInfo struct {
	ReviewByStudentCount                 int    `json:"reviewByStudentCount"`
	RelevantReviewByStudentsCount        int    `json:"relevantReviewByStudentsCount"`
	ReviewByInspectionStaffCount         int    `json:"reviewByInspectionStaffCount"`
	RelevantReviewByInspectionStaffCount int    `json:"relevantReviewByInspectionStaffCount"`
	P2pRequirementStatus                 string `json:"p2pRequirementStatus"`
	Typename                             string `json:"__typename"`
}

type CalendarNamelessTimeSlot struct {
	Start           time.Time   `json:"start"`
	End             time.Time   `json:"end"`
	ValidStartTimes []time.Time `json:"validStartTimes"`
	StaffSlot       bool        `json:"staffSlot"`
	Typename        string      `json:"__typename"`
}
