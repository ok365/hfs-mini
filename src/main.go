package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"hfs-mini/internal/cli"
	"hfs-mini/internal/config"
	"hfs-mini/internal/server"
	"hfs-mini/internal/tray"
)

func main() {
	// 调优 GC 阈值与软内存上限，保持后台常驻内存极致轻量
	debug.SetGCPercent(25)
	debug.SetMemoryLimit(24 << 20)

	hasConsole := cli.AttachParentConsole()

	opts, err := cli.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(2)
	}

	if opts.ShowHelp {
		cli.PrintHelp()
		return
	}
	if opts.ShowVersion {
		cli.PrintVersion()
		return
	}
	if opts.Command == "stop" {
		if err := cli.StopRunningInstance(opts.ConfigPath); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	store, err := config.LoadStoreFrom(opts.ConfigPath)
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	if err := cli.ApplyOptions(store, opts); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(2)
	}

	autoOnly, autoDir, err := cli.EnsureDefaultMount(store)
	if err != nil {
		log.Fatalf("ensure default mount failed: %v", err)
	}

	mgr := server.NewManager(store)
	mgr.OnQuit = tray.Quit
	if err := mgr.Start(); err != nil {
		log.Fatalf("start server failed: %v", err)
	}

	snap := store.Snapshot()
	statePath := store.RuntimeStatePath()
	writeRuntimeState(statePath, cli.RuntimeState{
		PID:       os.Getpid(),
		MainPort:  mgr.MainPort(),
		AdminPath: snap.Settings.AdminPath,
		Token:     mgr.ShutdownToken(),
	})
	defer os.Remove(statePath)

	// 监听 Ctrl+C / SIGTERM，优雅关闭服务与托盘
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		if hasConsole {
			fmt.Println("\nShutting down HFS Mini...")
		}
		tray.Quit()
	}()

	if hasConsole {
		fmt.Printf("HFS Mini started (PID %d)\n", os.Getpid())
		fmt.Printf("  Admin:  http://127.0.0.1:%d%s\n", mgr.MainPort(), snap.Settings.AdminPath)
		fmt.Printf("  Config: %s\n", store.FilePath())
	}

	openOnReady := !snap.Settings.SilentStart
	if opts.Silent != nil && *opts.Silent {
		openOnReady = false
	} else if opts.Open != nil && *opts.Open {
		openOnReady = true
	}

	extraOpenURL := ""
	if autoOnly {
		extraOpenURL = mgr.RouteURLByPath(autoDir)
		if extraOpenURL == "" {
			extraOpenURL = mgr.FirstEnabledRouteURL()
		}
	} else if len(opts.Dirs) > 0 {
		extraOpenURL = mgr.FirstEnabledRouteURL()
	}

	tray.Run(store, mgr, openOnReady, extraOpenURL)
}

func writeRuntimeState(path string, st cli.RuntimeState) {
	b, err := json.Marshal(st)
	if err != nil {
		return
	}
	_ = os.WriteFile(path, b, 0o600)
}
