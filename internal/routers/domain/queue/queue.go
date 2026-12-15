package queue

type Stream struct {
	Prefix     string `json:"prefix"`
	Channel    string `json:"channel"`
	Topic      string `json:"topic"`
	MoodType   string `json:"moodType"`
	State      string `json:"state"`
	Size       int    `json:"size"`
	Idle       int    `json:"idle"`
	Partitions int    `json:"partitions,omitempty"`
	Legacy     bool   `json:"legacy,omitempty"`
}

type List = map[string][]Stream
