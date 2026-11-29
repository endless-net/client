// Package performance connects measured Client operations to the daemon's
// metrics provider. Profile identifiers are used for local consent checks.
package performance

import (
	"context"
	"time"
)

type Stage string

const (
	Connect Stage = "connection"
	Sync    Stage = "sync"
	Login   Stage = "login"
)

type Recorder interface {
	Start(profile string, stage Stage) func(time.Duration)
}

type recorderKey struct{}

func WithRecorder(ctx context.Context, recorder Recorder) context.Context {
	return context.WithValue(ctx, recorderKey{}, recorder)
}

func Begin(ctx context.Context, profile string, stage Stage) func() {
	recorder, _ := ctx.Value(recorderKey{}).(Recorder)
	if recorder == nil {
		return func() {}
	}
	save := recorder.Start(profile, stage)
	start := time.Now()
	return func() { save(time.Since(start)) }
}
