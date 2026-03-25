package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// StubConferenceService — заглушка внешнего conference-сервиса.
// В production заменяется реальным HTTP-клиентом.
type StubConferenceService struct{}

func (m *StubConferenceService) CreateLink(_ context.Context, bookingID uuid.UUID) (string, error) {
	return fmt.Sprintf("https://meet.example.com/%s", bookingID), nil
}
