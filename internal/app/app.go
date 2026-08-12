package app

import (
	_ "embed"
	"picture_image_converter/internal/config"
	"picture_image_converter/internal/repository"
	"picture_image_converter/internal/services/image_converter"
	"picture_image_converter/ui/localization"
	"picture_image_converter/ui/presenters"
	"picture_image_converter/ui/screens"

	"log"
	"os"
	"runtime"
	"runtime/debug"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"github.com/shirou/gopsutil/v3/cpu"
)

//go:embed icon.png
var iconData []byte

// Start initializes the application, sets up the main window, and starts the event loop
func Start() {
	// printProcessInfo()
	debug.SetGCPercent(25) // trigger GC more aggressively to keep memory in check

	_, w := createUIApp()

	// load language from config, fallback to English
	cfg, err := config.Load()
	if err != nil || cfg == nil {
		cfg = &config.Config{CurrentLanguage: "en"}
	}
	localization.Global = localization.New(cfg.CurrentLanguage)

	// wire up dependencies
	fileRepo := repository.NewFileRepo()
	convService := image_converter.NewConverter(fileRepo)
	mainPresenter := presenters.NewMainPresenter(convService)

	mainScreen := screens.NewMainScreen(w, mainPresenter)
	content := mainScreen.Build()
	w.SetContent(content)

	w.Resize(fyne.NewSize(600, 300))
	w.CenterOnScreen()

	// go startProfiling() // background resource monitor
	w.ShowAndRun()
}

// printProcessInfo logs the current process PID and a kill command for debugging
func printProcessInfo() {
	log.Printf("Process PID: %d\n", os.Getpid())
	log.Printf("Kill process: kill %d\n\n", os.Getpid())
}

// startProfiling periodically logs memory usage and CPU utilization.
func startProfiling() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		// memory stats
		var memStats runtime.MemStats
		runtime.ReadMemStats(&memStats)

		// CPU percentage over the last 5 seconds (single core average)
		percentages, err := cpu.Percent(3*time.Second, false)
		var cpuPercent float64
		if err == nil && len(percentages) > 0 {
			cpuPercent = percentages[0] // overall CPU usage across all cores (0-100)
			if cpuPercent > 100.0 {
				cpuPercent = 100.0
			}
		}

		log.Printf("[PROFILE] Goroutines: %d | HeapInUse: %d MB | HeapAlloc: %d MB | SysMem: %d MB | CPU: %.1f%%",
			runtime.NumGoroutine(),
			memStats.HeapInuse/1024/1024,
			memStats.HeapAlloc/1024/1024,
			memStats.Sys/1024/1024,
			cpuPercent,
		)
	}
}

// createUIApp creates the Fyne application and main window, and sets the application icon
func createUIApp() (fyne.App, fyne.Window) {
	a := app.NewWithID("com.pic.app")

	// Create resource from embedded icon data
	iconResource := fyne.NewStaticResource("icon.png", iconData)
	if iconResource == nil {
		log.Printf("Failed to create icon resource from embedded data")
	} else {
		a.SetIcon(iconResource)
	}

	w := a.NewWindow("PIC")
	if iconResource != nil {
		w.SetIcon(iconResource)
	}

	return a, w
}
