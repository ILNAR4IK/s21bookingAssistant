package models

import "time"

type CalendarResponse struct {
	Data Data `json:"data"`
}

// Data структура с данными календаря
type Data struct {
	CalendarEventS21 CalendarEventS21Queries `json:"calendarEventS21"`
}

// CalendarEventS21Queries обертка для запросов календаря
type CalendarEventS21Queries struct {
	GetMyCalendarEvents []CalendarEvent `json:"getMyCalendarEvents"`
	Typename            string          `json:"__typename"`
}

// CalendarEvent основное событие календаря
type CalendarEvent struct {
	ID                string             `json:"id"`
	Start             time.Time          `json:"start"`
	End               time.Time          `json:"end"`
	Description       string             `json:"description"`
	EventType         string             `json:"eventType"`
	EventCode         string             `json:"eventCode"`
	EventSlots        []CalendarTimeSlot `json:"eventSlots"`
	Bookings          []CalendarBooking  `json:"bookings"`
	Exam              interface{}        `json:"exam"`              // null в примере
	StudentCodeReview interface{}        `json:"studentCodeReview"` // null в примере
	Activity          interface{}        `json:"activity"`          // null в примере
	Goals             []interface{}      `json:"goals"`             // пустой массив
	Penalty           interface{}        `json:"penalty"`           // null в примере
	Typename          string             `json:"__typename"`
}

// CalendarTimeSlot временной слот события
type CalendarTimeSlot struct {
	ID       string        `json:"id"`
	Type     TimeSlotType  `json:"type"` // "FREE_TIME" или "BOOKED_TIME"
	Start    time.Time     `json:"start"`
	End      time.Time     `json:"end"`
	Event    TimeSlotEvent `json:"event"`
	School   School        `json:"school"`
	Typename string        `json:"__typename"`
}

// TimeSlotType тип временного слота
type TimeSlotType string

const (
	TimeSlotFreeTime   TimeSlotType = "FREE_TIME"
	TimeSlotBookedTime TimeSlotType = "BOOKED_TIME"
)

// TimeSlotEvent событие внутри временного слота
type TimeSlotEvent struct {
	EventUserRole string `json:"eventUserRole"`
	EventCode     string `json:"eventCode,omitempty"` // присутствует в BOOKED_TIME
	Typename      string `json:"__typename"`
}

// School информация о школе
type School struct {
	ShortName string `json:"shortName"`
	Typename  string `json:"__typename"`
}

// CalendarBooking бронирование (присутствует при BOOKED_TIME)
type CalendarBooking struct {
	ID                  string           `json:"id"`
	AnswerID            string           `json:"answerId"`
	EventSlotID         string           `json:"eventSlotId"`
	Task                Task             `json:"task"`
	EventSlot           BookingEventSlot `json:"eventSlot"`
	VerifierUser        User             `json:"verifierUser"`
	VerifiableInfo      VerifiableInfo   `json:"verifiableInfo"`
	BookingStatus       string           `json:"bookingStatus"`
	IsOnline            bool             `json:"isOnline"`
	VcLinkUrl           *string          `json:"vcLinkUrl"`           // может быть null
	AdditionalChecklist interface{}      `json:"additionalChecklist"` // null в примере
	Typename            string           `json:"__typename"`
}

// Task задача в бронировании
type Task struct {
	ID                              string                          `json:"id"`
	GoalID                          string                          `json:"goalId"`
	GoalName                        string                          `json:"goalName"`
	StudentTaskAdditionalAttributes StudentTaskAdditionalAttributes `json:"studentTaskAdditionalAttributes"`
	AssignmentType                  string                          `json:"assignmentType"`
	Typename                        string                          `json:"__typename"`
}

// StudentTaskAdditionalAttributes дополнительные атрибуты задачи
type StudentTaskAdditionalAttributes struct {
	CookiesCount int    `json:"cookiesCount"`
	Typename     string `json:"__typename"`
}

// BookingEventSlot слот внутри бронирования
type BookingEventSlot struct {
	ID       string           `json:"id"`
	Start    time.Time        `json:"start"`
	End      time.Time        `json:"end"`
	Event    BookingSlotEvent `json:"event"`
	School   School           `json:"school"`
	Typename string           `json:"__typename"`
}

// BookingSlotEvent событие внутри слота бронирования
type BookingSlotEvent struct {
	EventUserRole string `json:"eventUserRole"`
	EventCode     string `json:"eventCode"`
	Typename      string `json:"__typename"`
}

// User пользователь (верификатор)
type User struct {
	ID       string `json:"id"`
	Login    string `json:"login"`
	Typename string `json:"__typename"`
}

// VerifiableInfo верифицируемая информация
type VerifiableInfo struct {
	VerifiableStudents []VerifiableStudent `json:"verifiableStudents"`
	Team               interface{}         `json:"team"` // null в примере
	Typename           string              `json:"__typename"`
}

// VerifiableStudent студент для верификации
type VerifiableStudent struct {
	UserID           string `json:"userId"`
	Login            string `json:"login"`
	AvatarUrl        string `json:"avatarUrl"`
	LevelCode        int    `json:"levelCode"`
	IsTeamLead       *bool  `json:"isTeamLead"` // null в примере
	CookiesCount     int    `json:"cookiesCount"`
	CodeReviewPoints int    `json:"codeReviewPoints"`
	School           School `json:"school"`
	Typename         string `json:"__typename"`
}
