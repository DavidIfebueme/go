package classify

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

type fakeClient struct {
	response genderizeResponse
	err      *AppError
}

func (f fakeClient) Predict(ctx context.Context, name string) (genderizeResponse, *AppError) {
	if f.err != nil {
		return genderizeResponse{}, f.err
	}
	return f.response, nil
}

func TestClassifySuccessConfident(t *testing.T) {
	gender := "male"
	svc := NewService(fakeClient{response: genderizeResponse{Name: "john", Gender: &gender, Probability: 0.99, Count: 1234}})

	data, err := svc.Classify(context.Background(), " John ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if data.Name != "john" {
		t.Fatalf("expected name john, got %s", data.Name)
	}
	if !data.IsConfident {
		t.Fatal("expected is_confident to be true")
	}
	if _, parseErr := time.Parse(time.RFC3339, data.ProcessedAt); parseErr != nil {
		t.Fatalf("processed_at must be RFC3339: %v", parseErr)
	}
}

func TestClassifyNoPrediction(t *testing.T) {
	svc := NewService(fakeClient{response: genderizeResponse{Name: "x", Gender: nil, Probability: 0, Count: 0}})

	_, err := svc.Classify(context.Background(), "x")
	if err == nil {
		t.Fatal("expected error")
	}
	if err.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", err.Code)
	}
	if err.Message != "No prediction available for the provided name" {
		t.Fatalf("unexpected message: %s", err.Message)
	}
}

func TestClassifyNotConfident(t *testing.T) {
	gender := "female"
	svc := NewService(fakeClient{response: genderizeResponse{Name: "jane", Gender: &gender, Probability: 0.8, Count: 99}})

	data, err := svc.Classify(context.Background(), "jane")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if data.IsConfident {
		t.Fatal("expected is_confident to be false")
	}
}

func TestClassifyPassThroughAppError(t *testing.T) {
	expected := &AppError{Code: http.StatusBadGateway, Message: "upstream API request failed"}
	svc := NewService(fakeClient{err: expected})

	_, err := svc.Classify(context.Background(), "john")
	if !errors.Is(err, expected) {
		t.Fatalf("expected same app error instance")
	}
}
