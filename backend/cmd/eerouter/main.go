// Command eerouter runs the eeRouter admin API, AI gateway and web console.
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

	"eerouter/internal/api"
	"eerouter/internal/capture"
	"eerouter/internal/config"
	"eerouter/internal/database"
	"eerouter/internal/gateway"
	"eerouter/internal/store"
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func redisOptions(c config.RedisConfig) *redis.Options {
	return &redis.Options{
		Addr:         net.JoinHostPort(c.Host, strconv.Itoa(c.Port)),
		Password:     c.Password,
		DB:           c.DB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}
}

func pingRedis(ctx context.Context, c config.RedisConfig) error {
	rdb := redis.NewClient(redisOptions(c))
	defer rdb.Close()
	return rdb.Ping(ctx).Err()
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func main() {
	var configPath string
	var forceWizard bool
	flag.StringVar(&configPath, "config", envOr("EEROUTER_CONFIG", "config.yaml"), "path to the YAML configuration file")
	flag.BoolVar(&forceWizard, "wizard", false, "run the interactive configuration wizard and write the config file")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	// 配置文件不存在时自动进入配置向导（仅限交互式终端）。
	if !forceWizard {
		if _, statErr := os.Stat(configPath); errors.Is(statErr, os.ErrNotExist) {
			if !isTerminal(os.Stdin) {
				logger.Error("未找到配置文件，且当前不是交互式终端，无法进入配置向导",
					"config", configPath,
					"hint", "请复制 config.example.yaml 为 config.yaml 后编辑，或设置 EEROUTER_* 环境变量，或在交互式终端中运行 / 使用 -wizard 参数")
				os.Exit(1)
			}
			forceWizard = true
		}
	}
	if forceWizard {
		if _, err := config.RunWizard(os.Stdin, os.Stdout, configPath, config.WizardHooks{
			TestMySQL: database.Ping,
			TestRedis: pingRedis,
		}); err != nil {
			logger.Error("配置向导未完成", "error", err)
			os.Exit(1)
		}
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		logger.Error("加载配置失败", "error", err)
		os.Exit(1)
	}

	initCtx, cancelInit := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelInit()

	var (
		db          *sql.DB
		st          *store.Store
		rdb         *redis.Client
		captureSvc  *capture.Service
		stopCapture = func() {}
		sessions    api.SessionStore
		runtime     gateway.RuntimeStore
	)
	if cfg.Lite() {
		db, err = database.OpenSQLite(initCtx, cfg.SQLite)
		if err != nil {
			logger.Error("初始化 SQLite 失败", "error", err)
			os.Exit(1)
		}
		defer db.Close()
		st = store.NewSQLite(db)
		sessions = api.NewMemorySessionStore()
		runtime = gateway.NewMemoryRuntime(cfg.Gateway.LatencyEWMAAlpha,
			time.Duration(cfg.Gateway.CooldownSeconds)*time.Second)
		logger.Info("依赖服务已就绪", "mode", config.ModeLite, "sqlite", cfg.SQLite.Path)
	} else {
		db, err = database.Open(initCtx, cfg.MySQL)
		if err != nil {
			logger.Error("初始化 MySQL 失败", "error", err)
			os.Exit(1)
		}
		defer db.Close()
		st = store.New(db)

		rdb = redis.NewClient(redisOptions(cfg.Redis))
		defer rdb.Close()
		if err := rdb.Ping(initCtx).Err(); err != nil {
			logger.Error("连接 Redis 失败", "addr", rdb.Options().Addr, "error", err)
			os.Exit(1)
		}
		logger.Info("依赖服务已连接", "mode", config.ModeStandard,
			"mysql", cfg.MySQL.Host+":"+strconv.Itoa(cfg.MySQL.Port), "database", cfg.MySQL.Database,
			"redis", rdb.Options().Addr, "redis_db", cfg.Redis.DB)

		captureSvc = capture.NewService(st, rdb, cfg.Redis.KeyPrefix, logger)
		captureCtx, stop := context.WithCancel(context.Background())
		stopCapture = stop
		captureSvc.Start(captureCtx)
		sessions = api.NewRedisSessionStore(rdb, cfg.Redis.KeyPrefix)
		runtime = gateway.NewRuntime(rdb, cfg.Redis.KeyPrefix, cfg.Gateway.LatencyEWMAAlpha,
			time.Duration(cfg.Gateway.CooldownSeconds)*time.Second)
	}

	gw := gateway.NewHandler(cfg, st, captureSvc, runtime, logger)
	adminAPI := api.NewServer(cfg, st, captureSvc, sessions, logger)

	root := http.NewServeMux()
	root.Handle("/api/", adminAPI.Handler())
	root.Handle("/v1/", gw.Mux())
	root.Handle("/", spaHandler(cfg.Server.DistDir, logger))

	httpServer := &http.Server{
		Addr:              cfg.Server.Listen,
		Handler:           root,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("eeRouter 已启动", "listen", cfg.Server.Listen, "config", cfg.SourcePath)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
		}
		close(serveErr)
	}()

	sigCtx, stopSig := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSig()

	select {
	case err := <-serveErr:
		if err != nil {
			logger.Error("HTTP 服务异常退出", "error", err)
		}
	case <-sigCtx.Done():
		logger.Info("收到退出信号，正在优雅关闭…")
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancelShutdown()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Warn("HTTP 服务关闭超时", "error", err)
	}
	stopCapture()
	if captureSvc != nil {
		flushCtx, cancelFlush := context.WithTimeout(context.Background(), 10*time.Second)
		if n, err := captureSvc.FlushOnce(flushCtx); err != nil {
			logger.Warn("退出前刷新缓存队列失败", "error", err)
		} else if n > 0 {
			logger.Info("退出前已保存缓存队列", "records", n)
		}
		cancelFlush()
	}
	logger.Info("eeRouter 已停止")
}

// spaHandler serves the built Vue application from distDir and falls back to
// index.html for client-side routes. Missing builds return a helpful page.
func spaHandler(distDir string, logger *slog.Logger) http.Handler {
	abs, err := filepath.Abs(distDir)
	if err != nil {
		abs = distDir
	}
	fs := http.Dir(abs)
	fileServer := http.FileServer(fs)
	indexPath := filepath.Join(abs, "index.html")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		p := path.Clean("/" + r.URL.Path)
		if strings.HasPrefix(p, "/api") || strings.HasPrefix(p, "/v1") {
			http.NotFound(w, r)
			return
		}
		if f, err := fs.Open(p); err == nil {
			st, serr := f.Stat()
			f.Close()
			if serr == nil && !st.IsDir() {
				if strings.HasPrefix(p, "/assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else {
					// HTML must be revalidated so a new deployment's hashed
					// assets are picked up immediately.
					w.Header().Set("Cache-Control", "no-cache")
				}
				fileServer.ServeHTTP(w, r)
				return
			}
			if serr == nil && st.IsDir() {
				if idx, ierr := fs.Open(path.Join(p, "index.html")); ierr == nil {
					idx.Close()
					w.Header().Set("Cache-Control", "no-cache")
					fileServer.ServeHTTP(w, r)
					return
				}
			}
		}
		if _, statErr := os.Stat(indexPath); statErr != nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			_, _ = fmt.Fprintf(w, `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><title>eeRouter</title></head>
<body style="font-family:system-ui,sans-serif;padding:48px;max-width:720px;margin:auto;line-height:1.7">
<h2>eeRouter 后端已启动，前端尚未构建</h2>
<p>请在项目根目录执行：</p>
<pre style="background:#f4f4f2;padding:16px;border-radius:8px">cd web &amp;&amp; npm install &amp;&amp; npm run build</pre>
<p>然后刷新本页面。开发模式可运行 <code>npm run dev</code>（默认代理到 8011 端口）。</p>
<p style="color:#777">管理 API 位于 <code>/api</code>，模型网关位于 <code>/v1</code>。</p>
</body></html>`)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, indexPath)
	})
}
