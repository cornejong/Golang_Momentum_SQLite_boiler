package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"corne.dev/boilerplates/go_momentum/app"
	"corne.dev/boilerplates/go_momentum/database"
	httpserver "corne.dev/boilerplates/go_momentum/http"
	ctx "corne.dev/boilerplates/go_momentum/internal/context"
	"corne.dev/boilerplates/go_momentum/internal/dblite"
	"corne.dev/boilerplates/go_momentum/internal/httputil/certs"
	"corne.dev/boilerplates/go_momentum/internal/momentum"
)

var (
	// startTime = time.Now()

	wg sync.WaitGroup

	runMigrations    = flag.Bool("migrate", false, "Run the database migrations on boot")
	runMigrationsDry = flag.Bool("migrate-dry", false, "Run the database migrations on boot without committing the changes")

	runDevSeed = flag.Bool("dev-seed", false, "Seed the database with dev data")

	configPath = flag.String("conf", "", "The path to the configuration toml file")
)

func main() {
	flag.Parse()

	// ###################################################
	// #               Load the configuration
	// ###################################################
	slog.Info("[Initialize] Loading configuration...", "path", *configPath)
	config, err := app.LoadConfiguration(*configPath)
	if err != nil {
		slog.Error("[Database][Initialize] Error while initializing database collection", "error", err.Error())
		os.Exit(2)
	}

	// ###################################################
	// #              Setup the WebServer
	// ###################################################
	slog.Info("[Initialize] Setting up Domain Policy...")
	policy := certs.NewDomainPolicy("") // The main default domain, probably wanna get this from the config tho..

	slog.Info("[Initialize] Setting up WebServer...")
	server, err := httpserver.NewServer(
		httpserver.WithAddress(config.Server.Address),
		httpserver.WithAutoCertDomainPolicy(policy),
	)

	if err != nil {
		slog.Error("[Server] Failed to create new server instance: %w", err)
		os.Exit(1)
	}

	// ###################################################
	// #       Setting up the Application Context
	// ###################################################
	slog.Info("[Initialize] Setting up application context...")
	applicationContext, cancelApplicationContext := context.WithCancelCause(context.Background())
	applicationContext = ctx.WithApplicationCancelCauseFunc(applicationContext, &cancelApplicationContext)
	defer cancelApplicationContext(nil)

	wg.Add(1)
	go func() {
		defer wg.Done()

		<-applicationContext.Done()

		server.Shutdown(applicationContext)

		cause := applicationContext.Err()
		if cause == nil {
			slog.Info("[ApplicationContext] Context was canceled", "reason", "No Reason provided")
			return
		}

		for cause != nil {
			slog.Info("[ApplicationContext] Context was canceled", "reason", "No Reason provided")
			cause = errors.Unwrap(cause) // Move to the next error in the chain
		}
	}()

	// ###################################################
	// #            Setup interrupt handler
	// ###################################################
	slog.Info("[Initialize] Setting up interrupt signal...")
	interruptChannel := make(chan os.Signal, 1)
	signal.Notify(interruptChannel, syscall.SIGINT, syscall.SIGTERM)

	wg.Add(1)
	go func() {
		defer wg.Done()

		sig := <-interruptChannel
		fmt.Print("\n\n----------------------------------------------------------------\n")
		slog.Info("[InterruptHandler] Received interrupt signal. Cancelling the application context...", "signal", sig.String())
		fmt.Print("----------------------------------------------------------------\n")
		cancelApplicationContext(errors.New("received signal: " + sig.String()))
	}()

	// ###################################################
	// #           Setup config hot reloading
	// ###################################################
	wg.Add(1)
	go func() {
		defer wg.Done()

		if err := app.StartConfigurationHotReloadingWatcher(applicationContext, *configPath); err != nil {
			slog.Error("[Config][HotReload] Error while starting configuration hot reloading watcher", "error", err.Error())
			os.Exit(2)
		}
	}()

	// ###################################################
	// #              Setting up Database Collection
	// ###################################################
	database.Collection, err = dblite.NewSQLiteDatabaseCollection(
		config.Database.Directory,
		30*time.Minute,
		60*time.Minute,
	)

	if err != nil {
		cancelApplicationContext(err)
		return
	}

	// ###################################################
	// #              Initialize the Database
	// ###################################################
	slog.Info("[Initialize] Loading Database...")
	// Load the platform db and mark it as protected so we're never unloading it from the collection
	if err := database.Collection.LoadDatabase("platform", "platform", filepath.Join(config.Database.Directory, config.Database.Name)); err != nil {
		slog.Error("[Config][HotReload] Error while loading platform database", "error", err.Error())
		cancelApplicationContext(err)
		return
	}

	database.Collection.ProtectDatabase("platform")

	// ###################################################
	// #                   Migrations
	// ###################################################
	if *runMigrationsDry {
		slog.Info("[Database][Migrate] Starting DRY database migration...")

		if err := database.MigrateDry(); err != nil {
			slog.Error("[Database][Migrate] Error while migrating databases", "error", err.Error())
			os.Exit(4)
		}

		slog.Info("[Database][Migrate] Successfully ran the migration without committing changes")
		slog.Info("[Database][Migrate] Exiting application...")
		os.Exit(0)
	}

	if *runMigrations {
		slog.Info("[Database][Migrate] Starting database migration...")

		if err := database.Migrate(); err != nil {
			slog.Error("[Database][Migrate] Error while migrating databases", "error", err.Error())
			os.Exit(4)
		}

		slog.Info("[Database][Migrate] Successfully ran the migration")
	}

	// ###################################################
	// #              Initialize Caches
	// ###################################################
	// TODO:

	// ###################################################
	// #                Setup Momentum
	// ###################################################
	slog.Info("[Initialize] Setting up Momentum...")
	bytes, err := os.ReadFile(config.Frontend.IndexHtmlPath)
	if err != nil {
		slog.Error("[Momentum] Error while reading index template", "error", err.Error(), "indexPath", config.Frontend.IndexHtmlPath)
		os.Exit(3)
	}

	indexTemplate, err := template.New("indexTemplate").Parse(string(bytes))
	if err != nil {
		slog.Error("[Momentum] Error while initializing index template", "error", err.Error(), "indexPath", config.Frontend.IndexHtmlPath)
		os.Exit(3)
	}

	_, err = momentum.NewMomentum(
		momentum.AsGlobalInstance(),
		momentum.WithIndexTemplate(indexTemplate),
		momentum.WithGlobalStateAggregator(func(r *http.Request) momentum.GlobalState {
			return momentum.GlobalState{}
		}),
	)

	if err != nil {
		slog.Error("[Momentum] Error while initializing momentum", "error", err.Error())
		os.Exit(4)
	}

	// ###################################################
	// #   Load existing domains into the domain policy
	// ###################################################

	// TODO: Get all subdomains from all tenants / events into the policy manager

	// ###################################################
	// #              Starting WebServer
	// ###################################################
	wg.Add(1)
	go func() {
		defer wg.Done()

		slog.Info("[Initialize] Starting WebServer...", "ListeningOn", server.Addr)
		fmt.Println("")

		if err = server.ListenAndServeTLS("", ""); err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				cancelApplicationContext(err)
				slog.Error("[Server] Server exited due to error", "error", err.Error())
			} else {
				slog.Info("[Server] Server was shutdown gracefully")
			}
		}
	}()

	wg.Wait()
}
