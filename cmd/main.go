package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nikita-belan-01/todo_app/config"
	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/middleware"
	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/server"
	"github.com/nikita-belan-01/todo_app/internal/core/repository/postgres/pool"
	redis_pool "github.com/nikita-belan-01/todo_app/internal/core/repository/redis/pool/goredis"
	health_delivery_http "github.com/nikita-belan-01/todo_app/internal/features/health/delivery/http"
	statistics_delivery_http "github.com/nikita-belan-01/todo_app/internal/features/statistics/delivery/http"
	statistics_postgres "github.com/nikita-belan-01/todo_app/internal/features/statistics/repository/postgres"
	statistics_service "github.com/nikita-belan-01/todo_app/internal/features/statistics/service"
	tasks_delivery_http "github.com/nikita-belan-01/todo_app/internal/features/tasks/delivery/http"
	tasks_postgres "github.com/nikita-belan-01/todo_app/internal/features/tasks/repository/postgres"
	tasks_redis "github.com/nikita-belan-01/todo_app/internal/features/tasks/repository/redis"
	tasks_service "github.com/nikita-belan-01/todo_app/internal/features/tasks/service"
	users_delivery_http "github.com/nikita-belan-01/todo_app/internal/features/users/delivery/http"
	users_postgres "github.com/nikita-belan-01/todo_app/internal/features/users/repository/postgres"
	users_service "github.com/nikita-belan-01/todo_app/internal/features/users/service"
	"github.com/nikita-belan-01/todo_app/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	var configPath string

	flag.StringVar(&configPath, "config", "", "config file path")
	flag.StringVar(&configPath, "c", "", "config file path")

	flag.Parse()

	if err := run(configPath); err != nil {
		log.Printf("fatal: %v", err)
		os.Exit(1)
	}
}

func run(configPath string) error {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	conf, err := config.New(configPath)
	if err != nil {
		return fmt.Errorf("init config: %w", err)
	}

	appLogger, err := logger.New(conf.Logger.Dir, conf.Logger.Level)
	if err != nil {
		return fmt.Errorf("init app logger: %w", err)
	}
	defer func() {
		if err := appLogger.Close(); err != nil {
			log.Printf("close app logger: %v", err)
		}
	}()

	loc, err := time.LoadLocation(conf.LocalTime)
	if err != nil {
		appLogger.Fatal("load location", zap.Error(err))
	}

	time.Local = loc

	appLogger.Debug("initializing postgres connection pool")

	poolCtx, poolCancel := context.WithTimeout(ctx, conf.Postgres.PingTimeout)
	defer poolCancel()

	pool, err := pool.NewConnectionPool(poolCtx, &conf.Postgres)
	if err != nil {
		return fmt.Errorf("init postgres pool: %w", err)
	}
	defer pool.Close()

	appLogger.Debug("initializing redis connection pool")

	redisCtx, redisCancel := context.WithTimeout(ctx, conf.Redis.PingTimeout)
	defer redisCancel()

	redisPool, err := redis_pool.NewPool(redisCtx, &conf.Redis)
	if err != nil {
		return fmt.Errorf("init redis pool: %w", err)
	}
	defer func() {
		if err := redisPool.Close(); err != nil {
			appLogger.Error("close redis pool", logger.ErrorField(err))
		}
	}()

	appLogger.Debug("initializing features", zap.String("feature", "users"))

	usersRepository := users_postgres.NewUsersRepository(pool)
	usersService := users_service.NewUsersService(usersRepository)
	usersDeliveryHTTP := users_delivery_http.NewUsersHTTPHandler(&conf.Handler, usersService)

	appLogger.Debug("initializing features", zap.String("feature", "tasks"))

	tasksRepository := tasks_postgres.NewTasksRepository(pool)
	tasksCachedRepository := tasks_redis.NewTasksRepository(redisPool, tasksRepository)
	tasksService := tasks_service.NewTasksService(tasksCachedRepository)
	tasksDeliveryHTTP := tasks_delivery_http.NewTasksHTTPHandler(&conf.Handler, tasksService)

	appLogger.Debug("initializing features", zap.String("feature", "statistics"))

	statisticsRepository := statistics_postgres.NewStatisticsRepository(pool)
	statisticsService := statistics_service.NewStatisticsService(statisticsRepository)
	statisticsDeliveryHTTP := statistics_delivery_http.NewTasksHTTPHandler(&conf.Handler, statisticsService)

	appLogger.Debug("initializing features", zap.String("feature", "health"))

	healthDeliveryHTTP := health_delivery_http.NewHTTPHealthHandler(&conf.Handler, pool)

	appLogger.Debug("initializing HTTP server")

	httpServer := server.New(&conf.HTTPServer, appLogger,
		middleware.RequestID(),
		middleware.Logger(appLogger.With(zap.String("component", "middleware"))),
		middleware.Panic(),
		middleware.BodyLimit(conf.HTTPServer.MaxBodyBytes),
		middleware.Trace())

	apiVersionRouter := server.NewApiVersionRouter(server.ApiVersion1)
	apiVersionRouter.RegisterRoutes(usersDeliveryHTTP.Routes()...)
	apiVersionRouter.RegisterRoutes(tasksDeliveryHTTP.Routes()...)
	apiVersionRouter.RegisterRoutes(statisticsDeliveryHTTP.Routes()...)

	httpServer.RegisterAPIRouters(apiVersionRouter)
	httpServer.RegisterRoutes(healthDeliveryHTTP.Routes()...)

	if err := httpServer.Run(ctx); err != nil {
		return fmt.Errorf("run HTTP server: %w", err)
	}

	return nil
}
