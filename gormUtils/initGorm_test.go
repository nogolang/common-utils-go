package gormUtils

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/nogolang/common-utils-go/configUtils"
)

func newGormTestConfig(t *testing.T, logLevel string) (*gormTestConfig, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg := &configUtils.CommonConfig{
		Log: &configUtils.LogConfig{Level: "info"},
		Gorm: &configUtils.GormConfig{
			LogLevel:          logLevel,
			SlowSqlMillSecond: 3000,
		},
	}
	return &gormTestConfig{logger: logger, allConfig: cfg}, &buf
}

type gormTestConfig struct {
	logger    *slog.Logger
	allConfig *configUtils.CommonConfig
}

func TestSQLInfoLogLevel(t *testing.T) {
	cfg, buf := newGormTestConfig(t, "info")
	logger := getGormConfigCommon(cfg.logger, cfg.allConfig).Logger
	logger.Trace(context.Background(), time.Now(), func() (string, int64) {
		return "SELECT 1", 1
	}, nil)

	output := buf.String()
	if !strings.Contains(output, "level=INFO") || !strings.Contains(output, "SQL query executed") {
		t.Fatalf("expected normal SQL at INFO level, got %q", output)
	}
}

func TestSQLInfoHiddenWhenLogLevelError(t *testing.T) {
	cfg, buf := newGormTestConfig(t, "error")
	logger := getGormConfigCommon(cfg.logger, cfg.allConfig).Logger
	logger.Trace(context.Background(), time.Now(), func() (string, int64) {
		return "SELECT 1", 1
	}, nil)

	if output := buf.String(); output != "" {
		t.Fatalf("expected normal SQL to be hidden, got %q", output)
	}
}

func TestSQLErrorAndSlowQueryRemainVisibleWhenLogLevelError(t *testing.T) {
	cfg, buf := newGormTestConfig(t, "error")
	logger := getGormConfigCommon(cfg.logger, cfg.allConfig).Logger
	logger.Trace(context.Background(), time.Now(), func() (string, int64) {
		return "SELECT broken", 0
	}, errors.New("query failed"))
	logger.Trace(context.Background(), time.Now().Add(-4*time.Second), func() (string, int64) {
		return "SELECT slow", 1
	}, nil)

	output := buf.String()
	if !strings.Contains(output, "level=ERROR") || !strings.Contains(output, "query failed") {
		t.Fatalf("expected SQL error at ERROR level, got %q", output)
	}
	if !strings.Contains(output, "level=WARN") || !strings.Contains(output, "slow sql query") {
		t.Fatalf("expected slow SQL at WARN level, got %q", output)
	}
	if strings.Contains(output, "SQL query executed") {
		t.Fatalf("expected normal SQL to stay hidden, got %q", output)
	}
}
