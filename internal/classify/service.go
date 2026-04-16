package classify

import (
	"context"
	"net/http"
	"strings"
	"time"
)

type Service struct {
	client GenderizeClient
}

func NewService(client GenderizeClient) *Service {
	return &Service{client: client}
}

func (s *Service) Classify(ctx context.Context, name string) (Data, *AppError) {
	normalized := strings.ToLower(strings.TrimSpace(name))
	prediction, err := s.client.Predict(ctx, normalized)
	if err != nil {
		return Data{}, err
	}

	if prediction.Gender == nil || prediction.Count == 0 {
		return Data{}, &AppError{Code: http.StatusUnprocessableEntity, Message: "No prediction available for the provided name"}
	}

	return Data{
		Name:        prediction.Name,
		Gender:      *prediction.Gender,
		Probability: prediction.Probability,
		SampleSize:  prediction.Count,
		IsConfident: prediction.Probability >= 0.7 && prediction.Count >= 100,
		ProcessedAt: time.Now().UTC().Format(time.RFC3339),
	}, nil
}
