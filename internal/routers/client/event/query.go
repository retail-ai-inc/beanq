package event

type Query struct {
	Id       string `json:"id" form:"id" validate:"omitempty"`
	Status   string `json:"status" form:"status" validate:"omitempty,oneof=failed published success"`
	MoodType string `json:"moodType" form:"moodType" validate:"omitempty"`
	Topic    string `json:"topicName" form:"topicName" validate:"omitempty"`
	Page     int64  `json:"page" form:"page" validate:"omitempty,gte=1"`
	PageSize int64  `json:"pageSize" form:"pageSize" validate:"omitempty,gte=1,lte=100"`
}

type DeadLetterQuery struct {
	Id       string `json:"id" form:"id" validate:"omitempty"`
	Status   string `json:"status" form:"status" validate:"omitempty"`
	MoodType string `json:"moodType" form:"moodType" validate:"omitempty"`
	Topic    string `json:"topicName" form:"topicName" validate:"omitempty"`
	Page     int64  `json:"page" form:"page" validate:"omitempty,gte=1"`
	PageSize int64  `json:"pageSize" form:"pageSize" validate:"omitempty,gte=1,lte=100"`
}
