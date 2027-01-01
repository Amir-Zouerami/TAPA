package main

import (
	"context"
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/assetpolicy"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/filedialog"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/keyring"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/workspaceinit"
	"github.com/Amir-Zouerami/TAPA/internal/agents"
	"github.com/Amir-Zouerami/TAPA/internal/commands"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/events"
	"github.com/Amir-Zouerami/TAPA/internal/ipc"
	"github.com/Amir-Zouerami/TAPA/internal/mcp"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
	"github.com/Amir-Zouerami/TAPA/internal/services"
	"github.com/Amir-Zouerami/TAPA/internal/wiring"
)

//go:embed all:frontend/dist
var assets embed.FS

type workspaceHostAdapter struct {
	baseSecrets ports.SecretStore
}

func (w workspaceHostAdapter) Load() (domain.WorkspaceListState, error) {
	return workspaceinit.LoadRegistry()
}

func (w workspaceHostAdapter) Save(state domain.WorkspaceListState) error {
	return workspaceinit.SaveRegistry(state)
}

func (w workspaceHostAdapter) Open(ctx context.Context, id string) (services.WorkspaceBundle, error) {
	store, scopedSecrets, err := workspaceinit.OpenWorkspaceStore(ctx, id, w.baseSecrets)
	if err != nil {
		return services.WorkspaceBundle{}, err
	}

	return services.WorkspaceBundle{
		Workspace: store,
		History:   store,
		Settings:  store,
		Secrets:   scopedSecrets,
		Close:     store.Close,
	}, nil
}

func (w workspaceHostAdapter) Remove(id string) error {
	return workspaceinit.RemoveWorkspaceDir(id)
}

func main() {
	ctx := context.Background()
	baseSecrets := keyring.NewStore()

	registry, err := workspaceinit.LoadRegistry()
	if err != nil {
		log.Fatalf("load workspace registry: %v", err)
	}

	store, scopedSecrets, err := workspaceinit.OpenWorkspaceStore(ctx, registry.ActiveID, baseSecrets)
	if err != nil {
		log.Fatalf("open workspace store: %v", err)
	}

	executor := httpx.NewExecutor()
	scripts := scripting.NewGojaRunner().WithExecutor(executor)
	bus := events.NewBus()
	sessions := agents.NewSessionTracker(bus)
	appService := services.NewSuite(store, store, store, scopedSecrets, executor, scripts, wiring.Adapters())
	services.AttachWorkspaceHost(appService, workspaceHostAdapter{baseSecrets: baseSecrets}, store.Close)
	services.AttachEventBus(appService, bus)
	services.AttachSessionLister(appService, sessions)
	services.SetPendingLaunchArgs(appService, os.Args[1:])
	defer services.Shutdown(ctx, appService)

	reg := commands.NewRegistry(appService, commands.WithAuditStore(store))
	httpMCP := mcp.NewHTTPManager(mcp.NewServer(reg, "http-mcp"), sessions)
	defer httpMCP.Close()
	services.AttachAgentHTTPStatus(appService, httpMCP)
	if cfg, cfgErr := appService.GetSettings(ctx); cfgErr == nil {
		cfg.Agent.HTTPToken = services.ResolveAgentHTTPToken(ctx, appService)
		if err := httpMCP.Apply(cfg.Agent); err != nil {
			log.Printf("mcp http server unavailable: %v", err)
		}
	}

	if ep, err := ipc.DefaultEndpoint(""); err == nil {
		if ipcSrv, err := ipc.Start(ctx, ep, reg, sessions); err == nil {
			defer func() { _ = ipcSrv.Close() }()
		} else {
			log.Printf("ipc server unavailable: %v", err)
		}
	}

	app := application.New(application.Options{
		Name:        "TAPA",
		Description: "The Actual Postman Alternative",
		Services: []application.Service{
			application.NewService(appService.WorkspaceDataService),
			application.NewService(appService.ExecutionService),
			application.NewService(appService.ImportExportService),
			application.NewService(appService.SyncService),
			application.NewService(appService.StreamService),
			application.NewService(appService.WorkspaceService),
			application.NewService(appService.HostService),
		},
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: assetpolicy.Middleware,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Linux: application.LinuxOptions{
			// Same identifier as the bundle ID, instead of the default "org.wails.tapa".
			ApplicationID: "dev.amir-zouerami.tapa",
		},
	})

	dialogs := filedialog.New(app)
	services.AttachFileSaver(appService, dialogs)
	services.AttachFilePicker(appService, dialogs)
	services.AttachURLOpener(appService, app.Browser)
	services.AttachFolderOpener(appService, folderOpener{app})
	services.AttachLoadTestSink(appService, func(ev domain.LoadTestProgressEvent) {
		app.Event.Emit("tapa:loadtest", ev)
	})

	// Forward service change events to the web view so agent/IPC edits appear live without reload.
	changeCh, unsubChanges := bus.Subscribe()
	defer unsubChanges()
	go func() {
		for ev := range changeCh {
			if ev.Topic == domain.TopicSettings {
				if cfg, cfgErr := appService.GetSettings(ctx); cfgErr == nil {
					cfg.Agent.HTTPToken = services.ResolveAgentHTTPToken(ctx, appService)
					if err := httpMCP.Apply(cfg.Agent); err != nil {
						log.Printf("mcp http server reconcile failed: %v", err)
					}
				}
			}
			app.Event.Emit("tapa:change", ev)
		}
	}()

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "TAPA",
		Width:     1360,
		Height:    840,
		MinWidth:  840,
		MinHeight: 560,
		Frameless: true,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 38,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(19, 20, 23),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// folderOpener shows a folder in the system file manager.
type folderOpener struct{ app *application.App }

func (f folderOpener) OpenFolder(path string) error {
	return f.app.Browser.OpenFile(path)
}
