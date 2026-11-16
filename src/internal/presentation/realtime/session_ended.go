package realtime

const (
	EventSessionEnded = "session_ended"

	SessionEndedReasonLogout          = "logout"
	SessionEndedReasonPasswordChanged = "password_changed"
)

type SessionEnded struct {
	Reason string `json:"reason"`
}
