package queue

type Message struct {
	ID     string
	Values map[string]any
}

type Route struct{ Channel, Topic string }
