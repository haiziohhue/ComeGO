package cron

import (
	"ComeGO/pkg/logger/l"

	"github.com/go-co-op/gocron/v2"
	"go.uber.org/zap"
)

func New(logger *zap.Logger) gocron.Scheduler {
	s, err := gocron.NewScheduler(gocron.WithLogger(l.NewDefaultLogger(logger)))
	if err != nil {
		panic(err)
	}
	return s
}
