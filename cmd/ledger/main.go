// Command ledger indexes the token's events into Postgres, reconciles the result with the chain,
// and serves the operations console.
//
//	make ledger   # http://127.0.0.1:8090
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bcdy19/sto-ledger/internal/api"
	"github.com/bcdy19/sto-ledger/internal/app"
	"github.com/bcdy19/sto-ledger/internal/contracts"
	"github.com/bcdy19/sto-ledger/internal/ledger"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"golang.org/x/sync/errgroup"
)

type config struct {
	app.Flags
	addr, webDir    string
	poll, reconcile time.Duration
	once            bool
}

func main() {
	var cfg config
	cfg.Register(flag.CommandLine)
	flag.StringVar(&cfg.addr, "addr", "127.0.0.1:8090", "HTTP listen address")
	flag.StringVar(&cfg.webDir, "web", "web/dist", "built console to serve (empty for API only)")
	flag.DurationVar(&cfg.poll, "poll", 2*time.Second, "how often to look for new blocks")
	flag.DurationVar(&cfg.reconcile, "reconcile", 5*time.Second, "how often to look for new events to reconcile (0 turns reconciliation off)")
	flag.BoolVar(&cfg.once, "once", false, "index up to the head, print the result and exit")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, log, cfg); err != nil && !errors.Is(err, context.Canceled) {
		if errors.Is(err, ledger.ErrCursorMismatch) {
			err = fmt.Errorf("%w\n체인이 초기화된 것 같습니다. make clean 후 다시 시작하거나 ledgerctl rebuild로 원장을 다시 만드세요", err)
		}
		log.Error("ledger stopped", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, log *slog.Logger, cfg config) error {
	env, err := app.Open(ctx, cfg.Flags, log)
	if err != nil {
		return err
	}
	defer env.Close()

	if cfg.once {
		last, err := env.Indexer.Sync(ctx)
		if err != nil {
			return err
		}
		summary, err := env.Store.Summary(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("indexed to block %d: supply %s, %d investors, %d instructions, %d events\n",
			last, summary.TotalSupply, summary.Investors, summary.Instructions, summary.Events)
		return nil
	}

	token, err := tokenInfo(ctx, env)
	if err != nil {
		return err
	}
	server := &api.Server{
		Store: env.Store, Requests: env.Requests, Chain: env.Client, Reconciler: env.Reconciler,
		Token: token, Labels: env.Labels, WebDir: cfg.webDir, Log: log,
	}
	if env.Deployment.ChainID == app.LocalChainID {
		server.Sink = &api.CallbackSink{Secret: env.CallbackSecret}
	}
	handler := server.Handler()
	httpServer := &http.Server{Addr: cfg.addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}

	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error { return env.Indexer.Run(ctx, cfg.poll) })
	if env.Processor != nil {
		group.Go(func() error { return env.Processor.Run(ctx, time.Second) })
	} else {
		log.Warn("no signing keys (set OPERATOR_PRIVATE_KEY): requests are stored but not sent")
	}
	if cfg.reconcile > 0 {
		group.Go(func() error { return env.Reconciler.Loop(ctx, cfg.reconcile, time.Minute, log) })
	}
	group.Go(func() error {
		log.Info("console", "url", "http://"+cfg.addr)
		if err := httpServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})
	group.Go(func() error {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return httpServer.Shutdown(shutdown)
	})
	return group.Wait()
}

func tokenInfo(ctx context.Context, env *app.Env) (api.Token, error) {
	dep := env.Deployment
	token, err := contracts.NewSecurityToken(dep.SecurityToken, env.Client)
	if err != nil {
		return api.Token{}, err
	}
	call := &bind.CallOpts{Context: ctx}
	info := api.Token{ChainID: dep.ChainID, Address: dep.SecurityToken, Registry: dep.IdentityRegistry,
		Network: "Besu QBFT (로컬)", Finality: "latest", Explorer: env.Explorer}
	switch dep.ChainID {
	case app.LocalChainID:
	case app.SepoliaChainID:
		info.Network = "Ethereum Sepolia"
	default:
		info.Network = fmt.Sprintf("chain %d", dep.ChainID)
	}
	if env.Finalized {
		info.Finality = "finalized"
	}
	if info.Name, err = token.Name(call); err != nil {
		return info, fmt.Errorf("read token name (is the token deployed at %s?): %w", dep.SecurityToken.Hex(), err)
	}
	if info.Symbol, err = token.Symbol(call); err != nil {
		return info, err
	}
	info.SecurityCode, err = token.SecurityCode(call)
	return info, err
}
