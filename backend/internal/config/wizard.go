package config

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// WizardHooks lets the caller inject connectivity checks for MySQL and Redis.
// A nil hook skips the corresponding check (useful in tests).
type WizardHooks struct {
	TestMySQL func(ctx context.Context, c MySQLConfig) error
	TestRedis func(ctx context.Context, c RedisConfig) error
}

const wizardTestTimeout = 8 * time.Second

// RunWizard runs an interactive configuration wizard: it reads answers from
// in, writes a complete YAML file to path and returns the loaded config.
func RunWizard(in io.Reader, out io.Writer, path string, hooks WizardHooks) (*Config, error) {
	w := &wizard{r: bufio.NewReader(in), out: out}
	cfg := &Config{SourcePath: path}
	cfg.applyDefaults()

	if _, err := os.Stat(path); err == nil {
		overwrite, err := w.askYesNo(fmt.Sprintf("配置文件 %s 已存在，是否覆盖？", path), false)
		if err != nil {
			return nil, err
		}
		if !overwrite {
			return nil, errors.New("已取消，保留原有配置文件")
		}
	}

	w.printf("=== eeRouter 配置向导 ===\n")
	w.printf("未找到配置文件 %s，请回答以下问题以生成它。\n", path)
	w.printf("直接回车使用方括号中的默认值；密码输入会回显在终端中。\n\n")

	// --- 运行模式（第一个问题）---
	// 默认 lite：无需任何外部服务，下载即可一键运行；需要缓存记录时再选 standard。
	cfg.Mode = ModeLite
	w.printf("【运行模式】\n")
	w.printf("lite：SQLite 本地文件，无需外部服务，适合一键体验与个人使用（默认）；\n")
	w.printf("standard：MySQL + Redis，支持缓存记录，适合生产部署。\n")
	for {
		mode, err := w.ask("运行模式（standard/lite）", cfg.Mode)
		if err != nil {
			return nil, err
		}
		mode = strings.ToLower(mode)
		if mode == ModeStandard || mode == ModeLite {
			cfg.Mode = mode
			break
		}
		w.printf("输入无效，请输入 standard 或 lite。\n")
	}

	// --- 服务监听 ---
	w.printf("\n【服务】\n")
	if err := w.askListen("监听地址（host:port，如 :8011）", &cfg.Server.Listen); err != nil {
		return nil, err
	}

	// --- 管理员账号 ---
	w.printf("\n【管理员账号】\n")
	username, err := w.askRequired("管理员用户名", cfg.Admin.Username)
	if err != nil {
		return nil, err
	}
	cfg.Admin.Username = username
	password, err := w.askRequired("管理员密码（不能为空）", "")
	if err != nil {
		return nil, err
	}
	cfg.Admin.Password = password

	if cfg.Mode == ModeLite {
		// --- SQLite ---
		w.printf("\n【SQLite】\n")
		path, err := w.askRequired("数据库文件路径（目录不存在时自动创建）", cfg.SQLite.Path)
		if err != nil {
			return nil, err
		}
		cfg.SQLite.Path = path
	} else {
		// --- MySQL ---
		w.printf("\n【MySQL】\n")
		for {
			host, err := w.askRequired("主机", "127.0.0.1")
			if err != nil {
				return nil, err
			}
			cfg.MySQL.Host = host
			port, err := w.askPort("端口", cfg.MySQL.Port)
			if err != nil {
				return nil, err
			}
			cfg.MySQL.Port = port
			user, err := w.askRequired("用户名", "root")
			if err != nil {
				return nil, err
			}
			cfg.MySQL.User = user
			mysqlPassword, err := w.ask("密码（留空表示无密码）", "")
			if err != nil {
				return nil, err
			}
			cfg.MySQL.Password = mysqlPassword
			dbName, err := w.askRequired("数据库名（不存在时首次启动会自动创建）", cfg.MySQL.Database)
			if err != nil {
				return nil, err
			}
			cfg.MySQL.Database = dbName

			if hooks.TestMySQL == nil {
				break
			}
			ctx, cancel := context.WithTimeout(context.Background(), wizardTestTimeout)
			testErr := hooks.TestMySQL(ctx, cfg.MySQL)
			cancel()
			if testErr == nil {
				w.printf("MySQL 连接成功。\n")
				break
			}
			w.printf("连接 MySQL 失败：%v\n", testErr)
			retry, err := w.askYesNo("重新输入 MySQL 配置？", true)
			if err != nil {
				return nil, err
			}
			if !retry {
				w.printf("已跳过 MySQL 连接检查，继续。\n")
				break
			}
		}

		// --- Redis ---
		w.printf("\n【Redis】\n")
		for {
			host, err := w.askRequired("主机", "127.0.0.1")
			if err != nil {
				return nil, err
			}
			cfg.Redis.Host = host
			port, err := w.askPort("端口", cfg.Redis.Port)
			if err != nil {
				return nil, err
			}
			cfg.Redis.Port = port
			redisPassword, err := w.ask("密码（留空表示无密码）", "")
			if err != nil {
				return nil, err
			}
			cfg.Redis.Password = redisPassword
			db, err := w.askIntRange("数据库编号", cfg.Redis.DB, 0, 15)
			if err != nil {
				return nil, err
			}
			cfg.Redis.DB = db

			if hooks.TestRedis == nil {
				break
			}
			ctx, cancel := context.WithTimeout(context.Background(), wizardTestTimeout)
			testErr := hooks.TestRedis(ctx, cfg.Redis)
			cancel()
			if testErr == nil {
				w.printf("Redis 连接成功。\n")
				break
			}
			w.printf("连接 Redis 失败：%v\n", testErr)
			retry, err := w.askYesNo("重新输入 Redis 配置？", true)
			if err != nil {
				return nil, err
			}
			if !retry {
				w.printf("已跳过 Redis 连接检查，继续。\n")
				break
			}
		}

	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("配置校验失败：%w", err)
	}
	if err := Save(path, cfg); err != nil {
		return nil, err
	}
	w.printf("\n配置已写入 %s，正在启动服务…\n", path)
	return Load(path)
}

// Save writes cfg as YAML to path with owner-only permissions because the
// file contains database and admin credentials.
func Save(path string, cfg *Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("生成配置内容失败: %w", err)
	}
	content := "# eeRouter 配置文件（由配置向导生成，修改后重启后端进程生效）\n" + string(data)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return fmt.Errorf("写入配置文件 %s 失败: %w", path, err)
	}
	return nil
}

type wizard struct {
	r   *bufio.Reader
	out io.Writer
}

func (w *wizard) printf(format string, args ...any) {
	_, _ = fmt.Fprintf(w.out, format, args...)
}

func (w *wizard) readLine(prompt string) (string, error) {
	w.printf("%s: ", prompt)
	line, err := w.r.ReadString('\n')
	if err != nil && !(errors.Is(err, io.EOF) && line != "") {
		if errors.Is(err, io.EOF) {
			return "", errors.New("输入已结束（意外中断）")
		}
		return "", fmt.Errorf("读取输入失败: %w", err)
	}
	return strings.TrimSpace(line), nil
}

// ask prints prompt and returns the trimmed input, or def when empty.
func (w *wizard) ask(label, def string) (string, error) {
	if def != "" {
		label = fmt.Sprintf("%s [%s]", label, def)
	}
	v, err := w.readLine(label)
	if err != nil {
		return "", err
	}
	if v == "" {
		return def, nil
	}
	return v, nil
}

func (w *wizard) askRequired(label, def string) (string, error) {
	for {
		v, err := w.ask(label, def)
		if err != nil {
			return "", err
		}
		if v != "" {
			return v, nil
		}
		w.printf("该项不能为空，请重新输入。\n")
	}
}

func (w *wizard) askPort(label string, def int) (int, error) {
	return w.askIntRange(label, def, 1, 65535)
}

func (w *wizard) askIntRange(label string, def, min, max int) (int, error) {
	for {
		v, err := w.ask(fmt.Sprintf("%s（%d-%d）", label, min, max), strconv.Itoa(def))
		if err != nil {
			return 0, err
		}
		n, convErr := strconv.Atoi(v)
		if convErr == nil && n >= min && n <= max {
			return n, nil
		}
		w.printf("输入无效，请输入 %d-%d 之间的整数。\n", min, max)
	}
}

func (w *wizard) askYesNo(label string, def bool) (bool, error) {
	hint := "y/N"
	if def {
		hint = "Y/n"
	}
	for {
		v, err := w.ask(fmt.Sprintf("%s（%s）", label, hint), "")
		if err != nil {
			return false, err
		}
		switch strings.ToLower(v) {
		case "":
			return def, nil
		case "y", "yes", "是":
			return true, nil
		case "n", "no", "否":
			return false, nil
		default:
			w.printf("请输入 y 或 n。\n")
		}
	}
}

func (w *wizard) askListen(label string, dst *string) error {
	for {
		v, err := w.ask(label, *dst)
		if err != nil {
			return err
		}
		if validListenAddr(v) {
			*dst = v
			return nil
		}
		w.printf("监听地址无效，请使用 host:port 格式（如 :8011 或 127.0.0.1:8011）。\n")
	}
}

func validListenAddr(addr string) bool {
	_, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	port, err := strconv.Atoi(portStr)
	return err == nil && port >= 1 && port <= 65535
}
