package transcription

import (
	"context"
	"time"

	"github.com/google/uuid"

	"H13Transcriber/internal/audio"
	"H13Transcriber/internal/domain"
	"H13Transcriber/internal/engine"
	"H13Transcriber/internal/session"
)

type Request struct {
	Source  domain.AudioSource
	Model   domain.ModelInfo
	Options engine.TranscriptionOptions
}

type Service struct {
	decoder    audio.Decoder
	engine     engine.TranscriptionEngine
	engineSlot chan struct{}
	store      *session.Store
}

func NewService(decoder audio.Decoder, engine engine.TranscriptionEngine, store *session.Store) *Service {
	return &Service{
		decoder:    decoder,
		engine:     engine,
		engineSlot: make(chan struct{}, 1),
		store:      store,
	}
}

func (service *Service) Transcribe(ctx context.Context, request Request, progress func(domain.ProgressEvent)) (domain.TranscriptSession, error) {
	input, err := service.decoder.Decode(request.Source.Path)
	if err != nil {
		return domain.TranscriptSession{}, err
	}

	release, err := service.acquireEngine(ctx)
	if err != nil {
		return domain.TranscriptSession{}, err
	}
	defer release()

	if err := service.engine.LoadModel(ctx, request.Model); err != nil {
		return domain.TranscriptSession{}, err
	}

	segments, err := service.engine.Transcribe(ctx, input, request.Options, progress)
	if err != nil {
		return domain.TranscriptSession{}, err
	}
	engineID := service.engine.ID()

	now := time.Now().UTC()
	original := append([]domain.TranscriptSegment(nil), segments...)
	edited := append([]domain.TranscriptSegment(nil), segments...)
	session := domain.TranscriptSession{
		ID:         uuid.NewString(),
		SourcePath: request.Source.Path,
		SourceName: request.Source.Name,
		CreatedAt:  now,
		UpdatedAt:  now,
		ModelID:    request.Model.ID,
		ModelName:  request.Model.Name,
		EngineID:   engineID,
		Original:   original,
		Edited:     edited,
	}

	if err := service.store.Save(session); err != nil {
		return domain.TranscriptSession{}, err
	}
	return session, nil
}

func (service *Service) Close(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	release, err := service.acquireEngine(ctx)
	if err != nil {
		return err
	}
	defer release()

	return service.engine.Close()
}

func (service *Service) acquireEngine(ctx context.Context) (func(), error) {
	select {
	case service.engineSlot <- struct{}{}:
		return func() {
			<-service.engineSlot
		}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
