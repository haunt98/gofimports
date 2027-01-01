package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/urfave/cli/v3"
)

func TestActionRunStdin(t *testing.T) {
	input := "package main\n\nimport (\n\t\"github.com/third/party\"\n\t\"fmt\"\n)\n\nfunc main() {\n\tfmt.Println(party.Z)\n}\n"

	newTestCmd := func(a *action) *cli.Command {
		return &cli.Command{
			Name: name,
			Flags: []cli.Flag{
				&cli.StringFlag{Name: flagCompanyPrefixName},
				&cli.BoolFlag{Name: flagListName, Aliases: flagListAliases},
				&cli.BoolFlag{Name: flagWriteName, Aliases: flagWriteAliases},
				&cli.BoolFlag{Name: flagDiffName, Aliases: flagDiffAliases},
				&cli.BoolFlag{Name: flagVerboseName},
				&cli.BoolFlag{Name: flagProfilerName},
				&cli.BoolFlag{Name: flagStockName},
			},
			Action: a.Run,
		}
	}

	t.Run("implicit stdin formats to stdout", func(t *testing.T) {
		var out bytes.Buffer
		a := &action{stdin: strings.NewReader(input), stdout: &out}
		cmd := newTestCmd(a)
		if err := cmd.Run(context.Background(), []string{name, "--stock"}); err != nil {
			t.Fatalf("Run: %v", err)
		}
		want := "package main\n\nimport (\n\t\"fmt\"\n\n\t\"github.com/third/party\"\n)\n\nfunc main() {\n\tfmt.Println(party.Z)\n}\n"
		if out.String() != want {
			t.Errorf("got:\n%s\nwant:\n%s", out.String(), want)
		}
	})

	t.Run("explicit dash reads stdin", func(t *testing.T) {
		var out bytes.Buffer
		a := &action{stdin: strings.NewReader(input), stdout: &out}
		cmd := newTestCmd(a)
		if err := cmd.Run(context.Background(), []string{name, "--stock", "-d", "-"}); err != nil {
			t.Fatalf("Run: %v", err)
		}
		if !strings.Contains(out.String(), "<stdin> before") {
			t.Errorf("expected diff output, got:\n%s", out.String())
		}
	})

	t.Run("write flag rejected with stdin", func(t *testing.T) {
		var out bytes.Buffer
		a := &action{stdin: strings.NewReader(input), stdout: &out}
		cmd := newTestCmd(a)
		err := cmd.Run(context.Background(), []string{name, "-w"})
		if err == nil || !strings.Contains(err.Error(), "cannot use -w with standard input") {
			t.Errorf("expected -w stdin error, got %v", err)
		}
	})
}
