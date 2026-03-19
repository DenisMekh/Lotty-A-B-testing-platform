package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lotty-org/lotty/internal/config"
	"github.com/lotty-org/lotty/internal/domain"
	"github.com/lotty-org/lotty/internal/handler"
	"github.com/lotty-org/lotty/internal/migrate"
	"github.com/lotty-org/lotty/internal/repository/postgres"
	"github.com/lotty-org/lotty/internal/usecase"
)

type Server struct {
	cfg         *config.Config
	logger      *slog.Logger
	pool        *pgxpool.Pool
	http        *http.Server
	guardrailUC *usecase.GuardrailUseCase
}

func NewServer(cfg *config.Config, logger *slog.Logger) (*Server, error) {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	logger.Info("connected to database")

	if err := migrate.Run(cfg.DatabaseURL, logger); err != nil {
		pool.Close()
		return nil, err
	}

	healthRepo := postgres.NewHealthRepo(pool)
	userRepo := postgres.NewUserRepo(pool)
	flagRepo := postgres.NewFlagRepo(pool)
	experimentRepo := postgres.NewExperimentRepo(pool)
	reviewRepo := postgres.NewReviewRepo(pool)
	approverRepo := postgres.NewApproverGroupRepo(pool)
	auditRepo := postgres.NewAuditRepo(pool)
	decisionRepo := postgres.NewDecisionRepo(pool)
	conflictAuditRepo := postgres.NewConflictAuditRepo(pool)
	eventTypeRepo := postgres.NewEventTypeRepo(pool)
	eventRepo := postgres.NewEventRepo(pool)
	guardrailRepo := postgres.NewGuardrailRepo(pool)
	reportRepo := postgres.NewReportRepo(pool)
	metricRepo := postgres.NewMetricRepo(pool)

	userUC := usecase.NewUserUsecase(userRepo)
	flagUC := usecase.NewFlagUsecase(flagRepo, experimentRepo)
	experimentUC := usecase.NewExperimentUsecase(experimentRepo, flagRepo)
	lifecycleUC := usecase.NewExperimentLifecycleUseCase(experimentRepo, reviewRepo, approverRepo, userRepo, auditRepo)
	approverGroupUC := usecase.NewApproverGroupUsecase(approverRepo, userRepo)
	decideUC := usecase.NewDecideUseCase(flagRepo, experimentRepo, decisionRepo, conflictAuditRepo, domain.ParticipationPolicy{
		MaxActiveExperiments: cfg.MaxExperimentsPerSubject,
		CooldownHours:        cfg.CooldownHours,
	}, usecase.ConflictConfig{Secret: cfg.ConflictSecret})
	eventTypeUC := usecase.NewEventTypeUsecase(eventTypeRepo)
	eventUC := usecase.NewEventUsecase(eventTypeRepo, eventRepo)
	guardrailUC := usecase.NewGuardrailUseCase(guardrailRepo, eventRepo, experimentRepo, auditRepo, metricRepo)
	reportUC := usecase.NewReportUsecase(reportRepo, experimentRepo, metricRepo)
	metricUC := usecase.NewMetricUsecase(metricRepo)

	learningRepo := postgres.NewLearningRepo(pool)
	learningUC := usecase.NewLearningUsecase(learningRepo, experimentRepo, auditRepo)

	router := handler.NewRouter(logger, healthRepo, userUC, flagUC, experimentUC, lifecycleUC, approverGroupUC, decideUC, eventTypeUC, eventUC, guardrailUC, reportUC, metricUC, learningUC, auditRepo, reviewRepo)

	return &Server{
		cfg:    cfg,
		logger: logger,
		pool:   pool,
		http: &http.Server{
			Addr:    ":" + cfg.Port,
			Handler: router,
		},
		guardrailUC: guardrailUC,
	}, nil
}

func runGuardrailChecker(ctx context.Context, uc *usecase.GuardrailUseCase, logger *slog.Logger) {
	_ = uc.Check(ctx)
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := uc.Check(ctx); err != nil {
				logger.Error("guardrail check", slog.String("error", err.Error()))
			}
		}
	}
}

func (s *Server) Run() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go func() {
		s.logger.Info("server starting", slog.String("port", s.cfg.Port))
		if err := s.http.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.logger.Error("server error", slog.String("error", err.Error()))
			cancel()
		}
	}()
	go runGuardrailChecker(ctx, s.guardrailUC, s.logger)

	<-ctx.Done()
	s.Shutdown()
}

func (s *Server) Shutdown() {
	s.logger.Info("shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.http.Shutdown(ctx); err != nil {
		s.logger.Error("server shutdown error", slog.String("error", err.Error()))
	}

	s.pool.Close()
	s.logger.Info("server stopped")
}
