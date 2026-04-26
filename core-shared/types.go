package shared

// Собыите от Collector -> Manager (Обнаружен новый проект для сдачи)
type ProjectReadyEvent struct {
	UserID      string `json:"user_id"`
	ProjectID   string `json:"project_id"`
	ProjectName string `json:"project_name"`
}

// Команда от Manager -> Notifier (Спросить пользователя)
type AskUserCommande struct {
	UserID  string   `json:"user_id"`
	Text    string   `json:"text"`
	Options []string `json:"options"`
}

// Команда от Manager -> Collector (Начать запись)
type BookSlotCommand struct {
	UserID    string `json:"user_id"`
	SlotID    string `json:"slot_id"`
	ProjectID string `json:"project_id"`
}
