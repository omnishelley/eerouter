// Command eerouter runs the eeRouter admin API, AI gateway and web console.
package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"path/filepath"
	"runtime"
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
	"eerouter/internal/webui"
)

// version is injected at build time via -ldflags "-X main.version=...".
var version = "dev"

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
	var showVersion bool
	var openBrowser bool
	flag.StringVar(&configPath, "config", os.Getenv("EEROUTER_CONFIG"), "path to the YAML configuration file (default: config.yaml in the working directory, falling back to the executable directory)")
	flag.BoolVar(&forceWizard, "wizard", false, "run the interactive configuration wizard and write the config file")
	flag.BoolVar(&showVersion, "version", false, "print version information and exit")
	flag.BoolVar(&openBrowser, "open", false, "open the console in the default browser after startup")
	flag.Parse()

	if showVersion {
		fmt.Printf("eeRouter %s\n", version)
		return
	}
	api.Version = version

	exeDir := executableDir()
	if configPath == "" {
		configPath = defaultConfigPath(exeDir)
	}
	if abs, err := filepath.Abs(configPath); err == nil {
		configPath = abs
	}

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

	// 相对路径基于配置文件所在目录解析，这样从任意工作目录启动（例如双击
	// 启动脚本或可执行文件）时，SQLite 数据库与前端资源仍与 config.yaml 放在一起。
	cfgDir := filepath.Dir(configPath)
	cfg.SQLite.Path = resolveAgainst(cfgDir, cfg.SQLite.Path)
	cfg.Server.DistDir = resolveAgainst(cfgDir, cfg.Server.DistDir)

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
	root.Handle("/", spaHandler(selectWebFS(cfg.Server.DistDir, logger), logger))

	httpServer := &http.Server{
		Addr:              cfg.Server.Listen,
		Handler:           root,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ln, err := net.Listen("tcp", cfg.Server.Listen)
	if err != nil {
		logger.Error("监听端口失败", "listen", cfg.Server.Listen, "error", err)
		os.Exit(1)
	}
	accessURL := localURL(ln.Addr())
	logger.Info("eeRouter 已启动", "version", version, "listen", ln.Addr().String(), "url", accessURL, "config", cfg.SourcePath)
	if openBrowser {
		go func() {
			if err := openInBrowser(accessURL); err != nil {
				logger.Warn("无法自动打开浏览器，请手动访问", "url", accessURL, "error", err)
			}
		}()
	}

	serveErr := make(chan error, 1)
	go func() {
		if err := httpServer.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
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

// executableDir returns the directory containing the running binary, with
// symlinks resolved, or "" when it cannot be determined.
func executableDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Dir(exe)
}

// defaultConfigPath prefers config.yaml in the working directory (development
// and explicit shell usage), then falls back to config.yaml next to the binary
// (downloaded release packages). If neither exists it returns the working
// directory path so the configuration wizard writes there.
func defaultConfigPath(exeDir string) string {
	if _, err := os.Stat("config.yaml"); err == nil {
		return "config.yaml"
	}
	if exeDir != "" {
		candidate := filepath.Join(exeDir, "config.yaml")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return "config.yaml"
}

// resolveAgainst resolves a relative path from dir (the config file's
// directory). Absolute paths and empty values are returned unchanged.
func resolveAgainst(dir, p string) string {
	if p == "" || dir == "" || filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(dir, p)
}

// localURL turns a listener address into a browsable URL, replacing
// unspecified hosts with the loopback interface.
func localURL(addr net.Addr) string {
	host, port, err := net.SplitHostPort(addr.String())
	if err != nil {
		return "http://127.0.0.1:8011"
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port)
}

// openInBrowser opens url with the platform's default browser.
func openInBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

// selectWebFS picks the frontend source: an explicit server.dist_dir on disk
// (development or custom builds) takes precedence, otherwise the assets
// embedded at build time with -tags webdist are used.
func selectWebFS(distDir string, logger *slog.Logger) fs.FS {
	if distDir != "" {
		abs, err := filepath.Abs(distDir)
		if err != nil {
			abs = distDir
		}
		if info, statErr := os.Stat(filepath.Join(abs, "index.html")); statErr == nil && !info.IsDir() {
			logger.Info("使用磁盘前端资源", "dist_dir", abs)
			return os.DirFS(abs)
		}
	}
	if embedded := webui.Dist(); embedded != nil {
		logger.Info("使用内嵌前端资源")
		return embedded
	}
	logger.Warn("未找到前端构建产物，管理控制台不可用", "dist_dir", distDir)
	return nil
}

// spaHandler serves the built Vue application from webFS and falls back to
// index.html for client-side routes. A nil webFS returns a helpful page.
func spaHandler(webFS fs.FS, logger *slog.Logger) http.Handler {
	var fileServer http.Handler
	if webFS != nil {
		fileServer = http.FileServerFS(webFS)
	}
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
		if fileServer == nil {
			serveMissingWebUI(w)
			return
		}
		name := strings.TrimPrefix(p, "/")
		if name == "" {
			name = "index.html"
		}
		if info, err := fs.Stat(webFS, name); err == nil {
			if !info.IsDir() {
				setWebCacheHeaders(w, p)
				fileServer.ServeHTTP(w, r)
				return
			}
			if idxInfo, ierr := fs.Stat(webFS, path.Join(name, "index.html")); ierr == nil && !idxInfo.IsDir() {
				setWebCacheHeaders(w, p)
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		// SPA fallback: serve the root index.html for client-side routes.
		// http.FileServer redirects any path ending in /index.html, so serve
		// the content directly instead of rewriting the request path.
		serveIndexHTML(w, r, webFS)
	})
}

func serveIndexHTML(w http.ResponseWriter, r *http.Request, webFS fs.FS) {
	data, err := fs.ReadFile(webFS, "index.html")
	if err != nil {
		serveMissingWebUI(w)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(data))
}

func setWebCacheHeaders(w http.ResponseWriter, p string) {
	if strings.HasPrefix(p, "/assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		// HTML must be revalidated so a new deployment's hashed assets are
		// picked up immediately.
		w.Header().Set("Cache-Control", "no-cache")
	}
}

func serveMissingWebUI(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_, _ = fmt.Fprint(w, `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><title>eeRouter</title></head>
<body style="font-family:system-ui,sans-serif;padding:48px;max-width:720px;margin:auto;line-height:1.7">
<h2>eeRouter 后端已启动，前端尚未构建</h2>
<p>请在项目根目录执行：</p>
<pre style="background:#f4f4f2;padding:16px;border-radius:8px">make build</pre>
<p>该命令会构建前端并内嵌进可执行文件；开发模式可运行 <code>npm run dev</code>（默认代理到 8011 端口）。</p>
<p style="color:#777">管理 API 位于 <code>/api</code>，模型网关位于 <code>/v1</code>。</p>
</body></html>`)
}
