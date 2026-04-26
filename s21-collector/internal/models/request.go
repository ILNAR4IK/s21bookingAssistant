package models

type GraphQLRequest struct {
	OperationName string                `json:"operationName"`
	Variables     CalendarGetEventsVars `json:"variables"`
	Query         string                `json:"query"`
}

type CalendarGetEventsVars struct {
	From     string `json:"from,omitempty"`
	To       string `json:"to,omitempty"`
	TaskId   string `json:"taskId,omitempty"`
	UserId   string `json:"userId,omitempty"`
	ModuleId string `json:"moduleId,omitempty"`
}

const FetchBookedEventsRequest = `
query calendarGetEvents($from: DateTime!, $to: DateTime!) {
  calendarEventS21 {
    getMyCalendarEvents(from: $from, to: $to) {
      ...CalendarEvent
      __typename
    }
    __typename
  }
}

fragment CalendarEvent on CalendarEvent {
  id
  start
  end
  description
  eventType
  eventCode
  eventSlots {
    id
    type
    start
    end
    event {
      eventUserRole
      __typename
    }
    school {
      shortName
      __typename
    }
    __typename
  }
  bookings {
    ...CalendarReviewBooking
    __typename
  }
  exam {
    ...CalendarEventExam
    __typename
  }
  studentCodeReview {
    studentGoalId
    __typename
  }
  activity {
    ...CalendarEventActivity
    studentFeedback {
      id
      rating
      comment
      isEmpty
      __typename
    }
    status
    activityType
    isMandatory
    isWaitListActive
    isVisible
    comments {
      type
      createTs
      comment
      __typename
    }
    organizers {
      id
      login
      __typename
    }
    __typename
  }
  goals {
    goalId
    goalName
    __typename
  }
  penalty {
    ...Penalty
    __typename
  }
  __typename
}

fragment CalendarReviewBooking on CalendarBooking {
  id
  answerId
  eventSlotId
  task {
    id
    goalId
    goalName
    studentTaskAdditionalAttributes {
      cookiesCount
      __typename
    }
    assignmentType
    __typename
  }
  eventSlot {
    id
    start
    end
    event {
      eventUserRole
      eventCode
      __typename
    }
    school {
      shortName
      __typename
    }
    __typename
  }
  verifierUser {
    ...CalendarReviewUser
    __typename
  }
  verifiableInfo {
    verifiableStudents {
      ...VerifiableStudentItem
      __typename
    }
    team {
      name
      __typename
    }
    __typename
  }
  bookingStatus
  isOnline
  vcLinkUrl
  additionalChecklist {
    filledChecklistId
    filledChecklistStatusRecordingEnum
    __typename
  }
  __typename
}

fragment CalendarReviewUser on User {
  id
  login
  __typename
}

fragment VerifiableStudentItem on VerifiableStudent {
  userId
  login
  avatarUrl
  levelCode
  isTeamLead
  cookiesCount
  codeReviewPoints
  school {
    shortName
    __typename
  }
  __typename
}

fragment CalendarEventExam on Exam {
  examId
  eventId
  beginDate
  endDate
  name
  location
  currentStudentsCount
  maxStudentCount
  updateDate
  goalId
  goalName
  isWaitListActive
  isInWaitList
  stopRegisterDate
  __typename
}

fragment CalendarEventActivity on ActivityEvent {
  activityEventId
  eventId
  name
  beginDate
  endDate
  isRegistered
  description
  currentStudentsCount
  maxStudentCount
  location
  updateDate
  isWaitListActive
  isInWaitList
  stopRegisterDate
  __typename
}

fragment Penalty on Penalty {
  comment
  id
  duration
  status
  startTime
  createTime
  penaltySlot {
    currentStudentsCount
    description
    duration
    startTime
    id
    endTime
    __typename
  }
  reasonId
  __typename
}`

const TimeslotsRequest = `query calendarGetNameLessStudentTimeslotsForReview($from: DateTime!, $taskId: ID!, $to: DateTime!) {
student {
getNameLessStudentTimeslotsForReview(from: $from, taskId: $taskId, to: $to) {
checkDuration
projectReviewsInfo {
...ProjectReviewsInfo
__typename
}
timeSlots {
...CalendarNameLessTimeslot
__typename
}
__typename
}
__typename
}
}

fragment ProjectReviewsInfo on ProjectReviewsInfo {
reviewByStudentCount
relevantReviewByStudentsCount
reviewByInspectionStaffCount
relevantReviewByInspectionStaffCount
p2pRequirementStatus
__typename
}

fragment CalendarNameLessTimeslot on CalendarNamelessTimeSlot {
start
end
validStartTimes
staffSlot
__typename
}
`

// Получение userId
const GetUserIdRequest_getCurrentUser = `query getCurrentUser {
  user {
    getCurrentUser {
      ...CurrentUser
      __typename
    }
    __typename
  }
}

fragment CurrentUser on User {
  id
  avatarUrl
  login
  firstName
  middleName
  lastName
  currentSchoolStudentId
  __typename
}`

// Получение goalId проекта (нужно подставить $userId)
const GetGoalId_getStudentCurrentProjects = `query getStudentCurrentProjects($userId: ID!) {
  student {
    getStudentCurrentProjects(userId: $userId) {
      ...StudentProjectItem
      __typename
    }
    __typename
  }
}

fragment StudentProjectItem on StudentItem {
  goalId
  name
  description
  experience
  dateTime
  finalPercentage
  laboriousness
  executionType
  goalStatus
  courseType
  displayedCourseStatus
  amountAnswers
  amountMembers
  amountJoinedMembers
  amountReviewedAnswers
  amountCodeReviewMembers
  amountCurrentCodeReviewMembers
  groupName
  localCourseId
  __typename
}`

// Получение taskId (нужно подставить $moduleId)
const GetTaskIdRequest_calendarGetModule = `query calendarGetModule($moduleId: ID!) {
  student {
    getModuleById(goalId: $moduleId) {
      id
      moduleTitle
      subjectTitle
      goalExecutionType
      currentTask {
        ...CalendarStudentTask
        __typename
      }
      __typename
    }
    __typename
  }
}

fragment CalendarStudentTask on StudentTask {
  id
  taskId
  task {
    id
    studentTaskAdditionalAttributes {
      ...CalendarStudentTaskAdditionalAttributes
      __typename
    }
    assignmentType
    __typename
  }
  lastAnswer {
    id
    __typename
  }
  __typename
}

fragment CalendarStudentTaskAdditionalAttributes on StudentTaskAdditionalAttributes {
  cookiesCount
  __typename
}`
