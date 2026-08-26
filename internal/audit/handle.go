package audit

import "github.com/google/uuid"

func (l *Logger) NewHandle() string {
	return uuid.NewString()
}
