package handler

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/lotty-org/lotty/docs"
	"github.com/lotty-org/lotty/internal/middleware"
	"github.com/lotty-org/lotty/internal/repository"
	"github.com/lotty-org/lotty/internal/usecase"
)

func NewRouter(
	logger *slog.Logger,
	health repository.HealthChecker,
	userUC *usecase.UserUsecase,
	flagUC *usecase.FlagUsecase,
	experimentUC *usecase.ExperimentUsecase,
	lifecycleUC *usecase.ExperimentLifecycleUseCase,
	approverGroupUC *usecase.ApproverGroupUsecase,
	decideUC *usecase.DecideUseCase,
	eventTypeUC *usecase.EventTypeUsecase,
	eventUC *usecase.EventUsecase,
	guardrailUC *usecase.GuardrailUseCase,
	reportUC *usecase.ReportUsecase,
	metricUC *usecase.MetricUsecase,
	learningUC *usecase.LearningUsecase,
	auditRepo repository.AuditLogRepository,
	reviewRepo repository.ReviewRepository,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	r.Use(gin.Recovery(), middleware.RequestID(), middleware.StructuredLogger(logger), middleware.Auth(), middleware.Metrics())

	system := NewSystemHandler(health)
	r.GET("/health", system.Health)
	r.GET("/ready", system.Ready)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	docs.SwaggerInfo.BasePath = "/api/v1"
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	{
		users := NewUserHandler(userUC)
		ug := v1.Group("/users")
		ug.GET("", users.List)
		ug.GET("/:id", users.GetByID)
		ug.POST("", middleware.RequireRole("admin"), users.Create)
		ug.PATCH("/:id/role", middleware.RequireRole("admin"), users.UpdateRole)
	}
	{
		flags := NewFlagHandler(flagUC)
		fg := v1.Group("/flags")
		fg.GET("", flags.List)
		fg.GET("/:key", flags.GetByKey)
		fg.POST("", flags.Create)
		fg.PUT("/:key", flags.UpdateFlag)
		fg.PATCH("/:key/default", flags.UpdateDefault)
		fg.DELETE("/:key", flags.DeleteFlag)
	}
	{
		guardrails := NewGuardrailHandler(guardrailUC)
		experiments := NewExperimentHandler(experimentUC, lifecycleUC)
		eg := v1.Group("/experiments")
		eg.GET("", experiments.List)
		eg.GET("/:id", experiments.GetByID)
		eg.POST("", middleware.RequireRole("admin", "experimenter"), experiments.Create)
		eg.PUT("/:id", middleware.RequireRole("admin", "experimenter"), experiments.Update)
		eg.POST("/:id/submit-review", middleware.RequireRole("admin", "experimenter"), experiments.SubmitForReview)
		eg.POST("/:id/review", middleware.RequireRole("admin", "approver"), experiments.Review)
		eg.POST("/:id/start", middleware.RequireRole("admin", "experimenter"), experiments.Start)
		eg.POST("/:id/pause", middleware.RequireRole("admin", "experimenter"), experiments.Pause)
		eg.POST("/:id/resume", middleware.RequireRole("admin", "experimenter"), experiments.Resume)
		eg.POST("/:id/complete", middleware.RequireRole("admin", "experimenter"), experiments.Complete)
		eg.POST("/:id/archive", middleware.RequireRole("admin", "experimenter"), experiments.Archive)
		eg.POST("/:id/reopen", middleware.RequireRole("admin", "experimenter"), experiments.Reopen)
		eg.GET("/:id/guardrails", guardrails.ListGuardrails)
		eg.POST("/:id/guardrails", middleware.RequireRole("admin", "experimenter"), guardrails.AddGuardrail)
		eg.PUT("/:id/guardrails/:gid", middleware.RequireRole("admin", "experimenter"), guardrails.UpdateGuardrail)
		eg.DELETE("/:id/guardrails/:gid", middleware.RequireRole("admin", "experimenter"), guardrails.DeleteGuardrail)
		eg.GET("/:id/guardrail-triggers", guardrails.ListTriggers)

		audit := NewAuditHandler(auditRepo, reviewRepo)
		eg.GET("/:id/audit", audit.ListAuditLog)
		eg.GET("/:id/reviews", audit.ListReviews)

		reports := NewReportHandler(reportUC)
		eg.GET("/:id/report", reports.GetReport)

		metrics := NewMetricHandler(metricUC)
		mg := v1.Group("/metrics")
		mg.GET("/catalog", reports.GetMetricCatalog)
		mg.POST("", middleware.RequireRole("admin"), metrics.Create)
	}
	{
		approverGroups := NewApproverGroupHandler(approverGroupUC)
		ag := v1.Group("/approver-groups")
		ag.POST("", middleware.RequireRole("admin"), approverGroups.Create)
		ag.GET("/:experimenter_id", approverGroups.GetByExperimenterID)
		ag.PUT("/:experimenter_id", middleware.RequireRole("admin"), approverGroups.Update)
	}
	{
		decide := NewDecideHandler(decideUC)
		v1.POST("/decide", decide.Decide)
	}
	{
		eventTypes := NewEventTypeHandler(eventTypeUC)
		etg := v1.Group("/event-types")
		etg.GET("", eventTypes.List)
		etg.POST("", eventTypes.Create)
	}
	{
		events := NewEventHandler(eventUC)
		v1.POST("/events/batch", events.ProcessBatch)
	}
	{
		learnings := NewLearningHandler(learningUC)
		lg := v1.Group("/learnings")
		lg.POST("", middleware.RequireRole("admin", "experimenter"), learnings.Create)
		lg.GET("/search", learnings.Search)
		lg.GET("/by-experiment/:experiment_id", learnings.GetByExperimentID)
		lg.GET("/similar/:experiment_id", learnings.FindSimilar)
		lg.GET("/:id", learnings.GetByID)
		lg.PUT("/:id", middleware.RequireRole("admin", "experimenter"), learnings.Update)
		lg.DELETE("/:id", middleware.RequireRole("admin", "experimenter"), learnings.DeleteLearning)
	}

	return r
}
