package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/vukit/dacose/internal/server/config"
	"github.com/vukit/dacose/internal/server/controller"
	"github.com/vukit/dacose/internal/server/infrastructure/kafka"
	"github.com/vukit/dacose/internal/server/infrastructure/logger"
	"github.com/vukit/dacose/internal/server/usecase"
)

func Run(mConfig *config.Config) {
	mLogger := logger.NewLogger(os.Stdout)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT)
	defer cancel()

	mKafka := kafka.NewKafka(mConfig.Kafka)
	defer mKafka.Close()

	useCase := usecase.New(mKafka)

	mRouter := controller.NewRouter(ctx, mConfig, mLogger, useCase)

	mServer := &http.Server{Addr: mConfig.Server.Address, Handler: mRouter, ReadHeaderTimeout: time.Second}

	errGroup, errGroupCtx := errgroup.WithContext(ctx)

	errGroup.Go(func() error {
		switch mConfig.GetServerProtocol() {
		case "http", "ws":
			return mServer.ListenAndServe()
		case "https", "wss":
			return mServer.ListenAndServeTLS(mConfig.Server.TLSCertificate, mConfig.Server.TLSPrivateKey)
		default:
			return func() error {
				return fmt.Errorf("unknown protocol: %s", mConfig.Server.Protocol)
			}()
		}
	})

	errGroup.Go(func() error {
		<-errGroupCtx.Done()

		return mServer.Shutdown(context.Background())
	})

	mLogger.Info("Data Collector Server started", nil)

	if err := errGroup.Wait(); err != nil {
		mLogger.Info(err.Error(), nil)
	}
}
