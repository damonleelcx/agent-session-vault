package model

// Session is the unified record stored after a raw blob is parsed.
type Session struct {
	NativeID string
	Title    string
	Project  string
	Model    string
	Version  string
	Started  string
	Status   string // ok, partial, failed
	Messages []Message
}

type Message struct {
	Role  string
	Parts []Part
}

type Part struct {
	Kind string // text, thinking, tool_call, tool_result, image, file_ref
	Tool string
	Text string
	JSON string
}

func (s Session) Text() string {
	var b []byte
	for _, m := range s.Messages {
		for _, p := range m.Parts {
			b = append(b, p.Text...)
			b = append(b, '\n')
		}
	}
	return string(b)
}
