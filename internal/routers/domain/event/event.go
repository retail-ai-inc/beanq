package event

type Record = map[string]any
type Filter struct{ Kind, ID, Status, MoodType, Topic string }

func (f Filter) Fields() map[string]any {
	out := map[string]any{"logType": f.Kind}
	for k, v := range map[string]string{"id": f.ID, "status": f.Status, "moodType": f.MoodType, "topic": f.Topic} {
		if v != "" {
			out[k] = v
		}
	}
	return out
}
