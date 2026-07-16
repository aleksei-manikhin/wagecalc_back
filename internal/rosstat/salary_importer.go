package rosstat

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
)

const maxSalaryFileBytes = 20 << 20

type Repository interface {
	LatestFileHash(ctx context.Context, sourceFileURL string) (string, bool, error)
	UpsertMany(ctx context.Context, values []domain.RosstatSalaryValue) error
}

type Importer struct {
	repo      Repository
	sourceURL string
	client    *http.Client
	logger    *slog.Logger
	now       func() time.Time
	pageURL   string
	title     string
}

func NewImporter(repo Repository, sourceURL string, pageURL string, title string, logger *slog.Logger) *Importer {
	if logger == nil {
		logger = slog.Default()
	}
	return &Importer{
		repo:      repo,
		sourceURL: strings.TrimSpace(sourceURL),
		pageURL:   strings.TrimSpace(pageURL),
		title:     strings.TrimSpace(title),
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		logger: logger,
		now:    time.Now,
	}
}

func (i *Importer) Start(ctx context.Context, every time.Duration) {
	if every <= 0 {
		every = 24 * time.Hour
	}
	i.refreshAndLog(ctx)
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			i.refreshAndLog(ctx)
		}
	}
}

func (i *Importer) refreshAndLog(ctx context.Context) {
	if err := i.Refresh(ctx); err != nil {
		i.logger.Warn("rosstat salary refresh failed", "error", err)
	}
}

func (i *Importer) Refresh(ctx context.Context) error {
	sourceURL, err := i.resolveSourceURL(ctx)
	if err != nil {
		return err
	}

	data, err := i.download(ctx, sourceURL)
	if err != nil {
		return err
	}

	sum := sha256.Sum256(data)
	fileHash := hex.EncodeToString(sum[:])

	latestHash, found, err := i.repo.LatestFileHash(ctx, sourceURL)
	if err != nil {
		return err
	}
	if found && latestHash == fileHash {
		i.logger.Info("rosstat salary file has not changed")
		return nil
	}
	values, err := parseSalaryXLSX(data, sourceURL, fileHash, i.now())
	if err != nil {
		return err
	}
	if len(values) == 0 {
		return errors.New("rosstat salary file contains no quarterly values")
	}
	if err := i.repo.UpsertMany(ctx, values); err != nil {
		return err
	}
	i.logger.Info("rosstat salary values imported", "count", len(values), "file_hash", fileHash)
	return nil
}

func (i *Importer) download(ctx context.Context, sourceURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, sourceURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "wagecalc-backend/1.0")

	resp, err := i.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("rosstat file download failed: status %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSalaryFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxSalaryFileBytes {
		return nil, errors.New("rosstat salary file is too large")
	}

	return data, nil
}

func (i *Importer) resolveSourceURL(ctx context.Context) (string, error) {
	if i.pageURL == "" || i.title == "" {
		if i.sourceURL == "" {
			return "", errors.New("rosstat salary source url is empty")
		}
		return i.sourceURL, nil
	}

	pageHTML, err := i.download(ctx, i.pageURL)
	if err != nil {
		if i.sourceURL != "" {
			i.logger.Warn("rosstat salary page download failed, fallback to direct file url", "error", err)
			return i.sourceURL, nil
		}
		return "", err
	}

	fileURL, info, err := findSalaryFileInPage(pageHTML, i.pageURL, i.title)
	if err != nil {
		if i.sourceURL != "" {
			i.logger.Warn("rosstat salary file link not found, fallback to direct file url", "error", err)
			return i.sourceURL, nil
		}
		return "", err
	}

	i.logger.Info("rosstat salary file link resolved", "url", fileURL, "info", info)
	return fileURL, nil
}
