package cli

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"slices"

	"github.com/urfave/cli/v3"

	"github.com/haunt98/gofimports/internal/imports"
)

type action struct {
	flags struct {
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
		fmt.Fprintf(c.ErrWriter, "flags: %+v\n", a.flags)
	}
}

func (a *action) Run(ctx context.Context, c *cli.Command) error {
	a.getFlags(c)

	args := c.Args().Slice()
	if len(args) > 1 && slices.Contains(args, "-") {
		return cli.Exit("cannot combine standard input with file paths", 1)
	}

	// Keep showing help at a terminal unless stdin was explicitly requested.
	if len(args) == 0 {
		if f, ok := c.Reader.(*os.File); ok {
			if info, err := f.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
				return a.RunHelp(ctx, c)
			}
		}
	}
	stdin := len(args) == 0 || args[0] == "-"
	if stdin && a.flags.write {
		return cli.Exit("cannot use -w with standard input", 1)
	}
	if !stdin && !a.flags.list && !a.flags.write && !a.flags.diff {
		return a.RunHelp(ctx, c)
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

	if stdin {
		if err := ft.FormatStdin(c.Reader, c.Writer); err != nil {
			return cli.Exit(err, 1)
		}
	} else if err := ft.Format(args...); err != nil {
		return fmt.Errorf("imports formatter: failed to format %v: %w", args, err)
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
