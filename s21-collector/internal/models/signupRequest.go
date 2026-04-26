package models

// ========== 1. GetCurrentUser ==========
type GetCurrentUserResponse struct {
	Data struct {
		User struct {
			GetCurrentUser UserData `json:"getCurrentUser"`
			Typename       string   `json:"__typename"`
		} `json:"user"`
	} `json:"data"`
}

type UserData struct {
	ID                     string `json:"id"`
	AvatarUrl              string `json:"avatarUrl"`
	Login                  string `json:"login"`
	FirstName              string `json:"firstName"`
	MiddleName             string `json:"middleName"`
	LastName               string `json:"lastName"`
	CurrentSchoolStudentId string `json:"currentSchoolStudentId"`
	Typename               string `json:"__typename"`
}

// ========== 2. GetStudentCurrentProjects ==========
type GetStudentCurrentProjectsResponse struct {
	Data struct {
		Student struct {
			GetStudentCurrentProjects []StudentProjectItem `json:"getStudentCurrentProjects"`
			Typename                  string               `json:"__typename"`
		} `json:"student"`
	} `json:"data"`
}

type StudentProjectItem struct {
	GoalId                         *int    `json:"goalId"`
	Name                           string  `json:"name"`
	Description                    string  `json:"description"`
	Experience                     int     `json:"experience"`
	DateTime                       *string `json:"dateTime"`
	FinalPercentage                *int    `json:"finalPercentage"`
	Laboriousness                  int     `json:"laboriousness"`
	ExecutionType                  *string `json:"executionType"`
	GoalStatus                     string  `json:"goalStatus"`
	CourseType                     *string `json:"courseType"`
	DisplayedCourseStatus          *string `json:"displayedCourseStatus"`
	AmountAnswers                  *int    `json:"amountAnswers"`
	AmountMembers                  *int    `json:"amountMembers"`
	AmountJoinedMembers            *int    `json:"amountJoinedMembers"`
	AmountReviewedAnswers          *int    `json:"amountReviewedAnswers"`
	AmountCodeReviewMembers        *int    `json:"amountCodeReviewMembers"`
	AmountCurrentCodeReviewMembers *int    `json:"amountCurrentCodeReviewMembers"`
	GroupName                      string  `json:"groupName"`
	LocalCourseId                  *int    `json:"localCourseId"`
	Typename                       string  `json:"__typename"`
}

// ========== 3. CalendarGetModule ==========
type CalendarGetModuleResponse struct {
	Data struct {
		Student struct {
			GetModuleById ModuleData `json:"getModuleById"`
			Typename      string     `json:"__typename"`
		} `json:"student"`
	} `json:"data"`
}

type ModuleData struct {
	Id                string      `json:"id"`
	ModuleTitle       string      `json:"moduleTitle"`
	SubjectTitle      string      `json:"subjectTitle"`
	GoalExecutionType string      `json:"goalExecutionType"`
	CurrentTask       StudentTask `json:"currentTask"`
	Typename          string      `json:"__typename"`
}

type StudentTask struct {
	Id         string     `json:"id"`
	TaskId     string     `json:"taskId"`
	Task       Task       `json:"task"`
	LastAnswer LastAnswer `json:"lastAnswer"`
	Typename   string     `json:"__typename"`
}

type LastAnswer struct {
	Id       string `json:"id"`
	Typename string `json:"__typename"`
}
