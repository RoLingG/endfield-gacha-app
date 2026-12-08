// Command sync-metadata 用于从上游元数据仓库增量同步 EndField 元数据至本地目录，
// 主要供 CI 定时任务与本地开发更新内嵌元数据使用。
package main

import (
	"Go_Arknights_Gacha_App/internal/metadata"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	var (
		scope       = flag.String("scope", metadata.ScopeEndfield, "metadata scope to sync (e.g. endfield)")
		outDir      = flag.String("out", "metadata", "output directory for synced metadata")
		sourceURL   = flag.String("source", "", "optional custom metadata mirror base URL")
		concurrency = flag.Int("concurrency", 6, "max concurrent file downloads")
		dryRun      = flag.Bool("dry-run", false, "check changes without downloading or writing files")
		prune       = flag.Bool("prune", true, "remove stale local files no longer in remote manifest")
		timeoutSec  = flag.Int("timeout", 30, "per-request HTTP timeout in seconds")
	)
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 仅使用上游源列表，防止 CI 或 CLI 从自身镜像仓库循环同步。
	upstreamSources := metadata.UpstreamSources()
	sources := make([]metadata.SourceDef, 0, len(upstreamSources)+1)
	if clean := metadata.NormalizeBaseURL(*sourceURL); clean != "" {
		sources = append(sources, metadata.SourceDef{
			ID:      "cli-custom",
			Name:    "Custom Source",
			BaseURL: clean,
		})
	}
	sources = append(sources, upstreamSources...)

	start := time.Now()
	fmt.Printf("[sync-metadata] scope=%s out=%s dry-run=%v concurrency=%d\n", *scope, *outDir, *dryRun, *concurrency)

	res, err := metadata.SyncToDir(ctx, metadata.SyncOptions{
		Scope:       *scope,
		TargetDir:   *outDir,
		Sources:     sources,
		Concurrency: *concurrency,
		DryRun:      *dryRun,
		PruneUnused: *prune,
		Timeout:     time.Duration(*timeoutSec) * time.Second,
		OnProgress: func(p metadata.SyncProgress) {
			if p.Stage == "downloading" && (p.Completed == p.Total || p.Completed%10 == 0 || p.Total <= 15) {
				fmt.Printf("[sync-metadata] [%d/%d] %s\n", p.Completed, p.Total, p.Current)
			}
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "[sync-metadata] ERROR: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("[sync-metadata] DONE in %s | source=%s | version=%s | total=%d | downloaded=%d | skipped=%d | removed=%d | updated=%v\n",
		time.Since(start).Round(time.Millisecond),
		res.SourceName,
		res.PackageVersion,
		res.TotalFiles,
		res.Downloaded,
		res.Skipped,
		res.Removed,
		res.Updated,
	)
}
