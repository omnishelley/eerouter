package config

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func defaultWizardInput(password string) string {
	// listen, mode, username, password, mysql(host,port,user,password,db), redis(host,port,password,db)
	lines := []string{"", "", "", password, "", "", "", "", "", "", "", "", ""}
	return strings.Join(lines, "\n") + "\n"
}

func TestRunWizardDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	var out strings.Builder

	cfg, err := RunWizard(strings.NewReader(defaultWizardInput("secret123")), &out, path, WizardHooks{})
	if err != nil {
		t.Fatalf("RunWizard: %v\noutput:\n%s", err, out.String())
	}
	if cfg.Server.Listen != ":8011" {
		t.Errorf("listen = %q, want :8011", cfg.Server.Listen)
	}
	if cfg.Admin.Username != "admin" || cfg.Admin.Password != "secret123" {
		t.Errorf("admin = %q/%q", cfg.Admin.Username, cfg.Admin.Password)
	}
	if cfg.MySQL.Host != "127.0.0.1" || cfg.MySQL.Port != 3306 || cfg.MySQL.User != "root" || cfg.MySQL.Database != "eerouter" {
		t.Errorf("mysql = %+v", cfg.MySQL)
	}
	if cfg.Redis.Host != "127.0.0.1" || cfg.Redis.Port != 6379 || cfg.Redis.DB != 0 {
		t.Errorf("redis = %+v", cfg.Redis)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat config: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("config permission = %o, want 600", perm)
	}
	raw, _ := os.ReadFile(path)
	if !strings.Contains(string(raw), "secret123") {
		t.Errorf("saved config missing admin password")
	}
}

func TestRunWizardRetriesInvalidListenAndEmptyPassword(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	// 模式默认 standard; listen 无效 → 重新输入 :9000;密码留空 → 重新输入 pw;其余默认
	input := "\nbad\n:9000\n\npw\n" + strings.Repeat("\n", 9)
	var out strings.Builder
	cfg, err := RunWizard(strings.NewReader(input), &out, path, WizardHooks{})
	if err != nil {
		t.Fatalf("RunWizard: %v\noutput:\n%s", err, out.String())
	}
	if cfg.Server.Listen != ":9000" {
		t.Errorf("listen = %q, want :9000", cfg.Server.Listen)
	}
	if cfg.Admin.Password != "pw" {
		t.Errorf("admin password = %q, want pw", cfg.Admin.Password)
	}
}

func TestRunWizardRetriesMySQLConnection(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	// 管理密码 pw；MySQL 第一轮 badhost 后选择重试，第二轮全部回车；Redis 全部回车
	// mode 默认, 用户名 默认, 密码 pw, MySQL host=badhost, 其余 MySQL 字段回车, 重试 y, 第二轮 MySQL 全回车, Redis 全回车
	input := strings.Join([]string{"", "", "", "pw", "badhost", "", "", "", "", "y", "", "", "", "", "", "", "", "", "", ""}, "\n") + "\n"
	var out strings.Builder
	calls := 0
	hooks := WizardHooks{
		TestMySQL: func(_ context.Context, c MySQLConfig) error {
			calls++
			if c.Host == "badhost" {
				return errors.New("connection refused")
			}
			return nil
		},
	}
	cfg, err := RunWizard(strings.NewReader(input), &out, path, hooks)
	if err != nil {
		t.Fatalf("RunWizard: %v\noutput:\n%s", err, out.String())
	}
	if calls != 2 {
		t.Errorf("TestMySQL calls = %d, want 2", calls)
	}
	if cfg.MySQL.Host != "127.0.0.1" {
		t.Errorf("mysql host = %q, want 127.0.0.1", cfg.MySQL.Host)
	}
}

func TestRunWizardDeclineOverwrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("server: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	_, err := RunWizard(strings.NewReader("\n"), &out, path, WizardHooks{})
	if err == nil {
		t.Fatalf("expected error when overwrite declined")
	}
	raw, _ := os.ReadFile(path)
	if string(raw) != "server: {}\n" {
		t.Errorf("existing config was modified: %q", raw)
	}
}

func TestRunWizardOverwriteConfirmed(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("old: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	input := "y\n" + defaultWizardInput("pw2")
	if _, err := RunWizard(strings.NewReader(input), &out, path, WizardHooks{}); err != nil {
		t.Fatalf("RunWizard: %v\noutput:\n%s", err, out.String())
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), "old: true") {
		t.Errorf("config was not overwritten")
	}
}

func TestRunWizardLiteMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	// mode=lite, listen 默认, username 默认, password pw, sqlite path 默认
	input := strings.Join([]string{"lite", "", "", "pw", ""}, "\n") + "\n"
	var out strings.Builder
	cfg, err := RunWizard(strings.NewReader(input), &out, path, WizardHooks{
		TestMySQL: func(_ context.Context, c MySQLConfig) error {
			t.Fatalf("MySQL should not be tested in lite mode")
			return nil
		},
		TestRedis: func(_ context.Context, c RedisConfig) error {
			t.Fatalf("Redis should not be tested in lite mode")
			return nil
		},
	})
	if err != nil {
		t.Fatalf("RunWizard: %v\noutput:\n%s", err, out.String())
	}
	if !cfg.Lite() {
		t.Fatalf("mode = %q, want lite", cfg.Mode)
	}
	if cfg.SQLite.Path != "./eerouter.db" {
		t.Errorf("sqlite path = %q, want ./eerouter.db", cfg.SQLite.Path)
	}
	if cfg.Admin.Password != "pw" {
		t.Errorf("admin password = %q, want pw", cfg.Admin.Password)
	}
}
