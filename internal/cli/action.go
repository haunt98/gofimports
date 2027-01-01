package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/pprof"

	"github.com/urfave/cli/v3"

	"github.com/haunt98/gofimports/internal/imports"
)

type action struct {
	stdin  io.Reader
	stdout io.Writer
	flags  struct {
		companyPrefix string
		list          bool
		write         bool
		diff          bool
		verbose       bool
		profiler      bool
		stock         bool
	}
}

func (a *action) RunHelp(ctx context.Context, c *cli.Command) error {
	return cli.ShowAppHelp(c)
}

func (a *action) getFlags(c *cli.Command) {
	a.flags.companyPrefix = c.String(flagCompanyPrefixName)
	a.flags.list = c.Bool(flagListName)
	a.flags.write = c.Bool(flagWriteName)
	a.flags.diff = c.Bool(flagDiffName)
	a.flags.verbose = c.Bool(flagVerboseName)
	a.flags.profiler = c.Bool(flagProfilerName)
	a.flags.stock = c.Bool(flagStockName)

	if a.flags.verbose {
		fmt.Printf("flags: %+v\n", a.flags)
	}
}

func (a *action) isStdinPiped() bool {
	if a.stdin != nil {
		return true
	}
	stat, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) == 0
}

func (a *action) Run(ctx context.Context, c *cli.Command) error {
	a.getFlags(c)

	args := c.Args().Slice()
	useStdin := (len(args) == 1 && args[0] == "-") || (len(args) == 0 && a.isStdinPiped())

	if useStdin {
		if a.flags.write {
			return errors.New("cannot use -w with standard input")
		}
	} else {
		// No flag is set
		if !a.flags.list &&
			!a.flags.write &&
			!a.flags.diff {
			return a.RunHelp(ctx, c)
		}

		// Empty args
		if len(args) == 0 {
			return a.RunHelp(ctx, c)
		}
	}

	if a.flags.profiler {
		f, err := os.Create("cpu.prof")
		if err != nil {
			return fmt.Errorf("os: failed to create: %w", err)
		}
		defer f.Close()

		if err := pprof.StartCPUProfile(f); err != nil {
			return fmt.Errorf("pprof: failed to start cpu profile: %w", err)
		}
		defer pprof.StopCPUProfile()
	}

	ft, err := imports.NewFormmater(
		imports.FormatterWithList(a.flags.list),
		imports.FormatterWithWrite(a.flags.write),
		imports.FormatterWithDiff(a.flags.diff),
		imports.FormatterWithVerbose(a.flags.verbose),
		imports.FormatterWithCompanyPrefix(a.flags.companyPrefix),
		imports.FormatterWithStock(a.flags.stock),
	)
	if err != nil {
		return fmt.Errorf("imports: failed to new formatter: %w", err)
	}

	if useStdin {
		r := a.stdin
		if r == nil {
			r = os.Stdin
		}
		w := a.stdout
		if w == nil {
			w = os.Stdout
		}
		if err := ft.FormatReader(r, w, "."); err != nil {
			return fmt.Errorf("imports formatter: failed to format stdin: %w", err)
		}
	} else {
		if err := ft.Format(args...); err != nil {
			return fmt.Errorf("imports formatter: failed to format %v: %w", args, err)
		}
	}

	if a.flags.profiler {
		f, err := os.Create("mem.prof")
		if err != nil {
			return fmt.Errorf("os: failed to create: %w", err)
		}
		defer f.Close()

		runtime.GC()
		if err := pprof.WriteHeapProfile(f); err != nil {
			return fmt.Errorf("pprof: failed to write heap profile: %w", err)
		}
	}

	return nil
}
