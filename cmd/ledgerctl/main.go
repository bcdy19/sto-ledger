// Command ledgerctl runs ledger operations from the terminal.
//
//	ledgerctl reconcile          compare the ledger with the chain; exits 1 on a mismatch
//	ledgerctl break              corrupt the ledger on purpose (demo of reconciliation)
//	ledgerctl rebuild -reason R  empty the ledger and index it again from the chain
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"text/tabwriter"

	"github.com/bcdy19/sto-ledger/internal/app"
	"github.com/bcdy19/sto-ledger/internal/ledger"
	"github.com/ethereum/go-ethereum/common"
)

const usage = `usage: ledgerctl <command> [flags]

commands:
  reconcile   compare the ledger with the chain at the indexed block (exit 1 on a mismatch)
  break       edit the ledger database directly so that reconciliation has something to find
  rebuild     empty the ledger and index it again from the chain (-reason is required)
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	command := os.Args[1]
	fs := flag.NewFlagSet(command, flag.ExitOnError)
	var flags app.Flags
	flags.Register(fs)
	reason := fs.String("reason", "", "why the ledger is rebuilt (rebuild)")
	_ = fs.Parse(os.Args[2:])

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))

	code, err := run(ctx, log, command, flags, *reason)
	if err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
	os.Exit(code)
}

func run(ctx context.Context, log *slog.Logger, command string, flags app.Flags, reason string) (int, error) {
	switch command {
	case "reconcile", "break", "rebuild":
	default:
		fmt.Fprint(os.Stderr, usage)
		return 2, nil
	}
	if command == "rebuild" && strings.TrimSpace(reason) == "" {
		return 2, errors.New("rebuild needs -reason, for example -reason \"run 12 mismatch\"")
	}
	env, err := app.Open(ctx, flags, log)
	if err != nil {
		return 1, err
	}
	defer env.Close()
	labels := env.Labels

	switch command {
	case "reconcile":
		run, err := env.Reconciler.Run(ctx, "cli")
		if err != nil {
			return 1, err
		}
		printRun(run, labels)
		if run.Mismatches > 0 {
			return 1, nil
		}
	case "break":
		done, err := env.Store.InjectFaults(ctx)
		if err != nil {
			return 1, err
		}
		if len(done) == 0 {
			fmt.Println("원장이 비어 있어 바꿀 데이터가 없습니다. make demo를 먼저 실행하세요.")
			return 0, nil
		}
		fmt.Println("원장 DB를 직접 수정했습니다 (체인은 그대로):")
		for _, d := range done {
			fmt.Println("  -", relabel(d, labels))
		}
		fmt.Println("다음: ledgerctl reconcile 또는 콘솔의 대사 화면")
	case "rebuild":
		latest, err := env.Store.Run(ctx, 0)
		if err != nil {
			return 1, err
		}
		var runID *int64
		if latest != nil {
			runID = &latest.ID
		}
		if _, err := env.Store.Rebuild(ctx, reason, runID); err != nil {
			return 1, err
		}
		last, err := env.Indexer.Sync(ctx)
		if err != nil {
			return 1, err
		}
		fmt.Printf("원장을 비우고 블록 %d부터 %d까지 다시 인덱싱했습니다.\n", env.Deployment.StartBlock, last)
		after, err := env.Reconciler.Run(ctx, "cli")
		if err != nil {
			return 1, err
		}
		printRun(after, labels)
		if after.Mismatches > 0 {
			return 1, nil
		}
	}
	return 0, nil
}

func printRun(run *ledger.ReconRun, labels map[common.Address]string) {
	if run.Mismatches == 0 {
		fmt.Printf("대사 #%d (블록 %d): %d개 항목 모두 일치\n", run.ID, run.Block, run.Checks)
		return
	}
	fmt.Printf("대사 #%d (블록 %d): %d개 항목 중 %d개 불일치\n\n", run.ID, run.Block, run.Checks, run.Mismatches)
	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "  scope\tsubject\tfield\tledger\tchain")
	for _, it := range run.Items {
		fmt.Fprintf(w, "  %s\t%s\t%s\t%s\t%s\n", it.Scope, relabel(it.Subject, labels), relabel(it.Field, labels), it.LedgerValue, it.ChainValue)
	}
	_ = w.Flush()
}

// relabel replaces known local addresses with their names.
func relabel(s string, labels map[common.Address]string) string {
	for addr, name := range labels {
		s = strings.ReplaceAll(s, addr.Hex(), name)
	}
	return s
}
