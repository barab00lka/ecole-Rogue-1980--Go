package domain

type Message struct { // Message queue
	Note   string // message
	Prompt bool
}

type MessageQueue struct {
	q []Message
}

func NewMsgQueue() *MessageQueue {
	return &MessageQueue{q: make([]Message, 0, 3)}
}

func (m *MessageQueue) Len() int {
	if m != nil {
		return len(m.q)
	}
	return 0
}

// Receive message from the Message queue. Returns msg string and remaining length of the queue. If queue is empty returns empty msg and 0
func (m *MessageQueue) GetMsg() (Message, int) {
	if len(m.q) > 0 {
		msg := m.q[0]
		m.q = m.q[1:]
		return msg, len(m.q)
	} else {
		return Message{}, 0
	}
}

// Send regular message to the Message queue
func (m *MessageQueue) SendMsg(s string) {
	m.q = append(m.q, Message{Note: s, Prompt: false})
}

// Send prompt to the Message queue
func (m *MessageQueue) SendPrompt(s string) {
	m.q = append(m.q, Message{Note: s, Prompt: true})
}
