// Command ws-libcheck reports whether an existing universal repository already
// covers a capability before new work starts.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi"
)

const (
	exitBuildNew        = 0
	exitRuntimeError    = 1
	exitInvalidQuery    = 2
	exitReviewAndExtend = 10
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	var (
		req    userapi.LibCheckRequest
		orgs   string
		asJSON bool
		ran    bool
		code   = exitBuildNew
	)

	rootCmd := &cobra.Command{
		Use:   "ws-libcheck --capability <keywords> --lang <token>",
		Short: "check for an existing universal repository before building a new one",
		Long: "Scan the local workspace and GitHub organisations for repositories that already cover a capability.\n\n" +
			"Exit codes: 0 build_new, 10 review_and_extend, 1 remote unavailable or runtime error, 2 invalid query or flags.",
		Version:       userapi.New().Version(),
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ran = true
			req.Orgs = strings.Split(orgs, ",")
			report, err := userapi.RunLibCheck(cmd.Context(), req)
			if err != nil {
				return err
			}
			out := []byte(userapi.FormatLibCheckText(report))
			if asJSON {
				if out, err = userapi.FormatLibCheckJSON(report); err != nil {
					return err
				}
			}
			if _, err := cmd.OutOrStdout().Write(out); err != nil {
				return fmt.Errorf("write report: %w", err)
			}
			if report.Verdict == userapi.LibCheckReviewAndExtend {
				code = exitReviewAndExtend
			}
			return nil
		},
	}
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	rootCmd.SetArgs(args)
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)

	flags := rootCmd.Flags()
	flags.StringVar(&req.Capability, "capability", "", "comma- or space-separated capability keywords (required)")
	flags.StringVar(&req.Lang, "lang", "", "language token: "+strings.Join(userapi.LibCheckLanguages(), ", ")+" (required)")
	flags.StringVar(&orgs, "orgs", strings.Join(userapi.LibCheckDefaultOrgs(), ","), "comma-separated GitHub organisations to scan")
	flags.StringVar(&req.WSRoot, "ws-root", "", "workspace root (default $WS_ROOT, else ~/ws)")
	flags.BoolVar(&req.Offline, "offline", false, "skip the GitHub scan and check the local workspace only")
	flags.BoolVar(&asJSON, "json", false, "emit snake_case JSON")

	err := rootCmd.ExecuteContext(ctx)
	if err == nil {
		return code
	}

	// Anything cobra rejects before RunE is a usage error.
	if !ran {
		err = userapi.LibCheckInvalidQuery("bad command line (see --help)", err)
	}
	_, _ = fmt.Fprintf(stderr, "ws-libcheck: %v\n", err)

	var coded userapi.CodedError
	if errors.As(err, &coded) && coded.ErrorCode() == string(userapi.LibCheckErrInvalidQuery) {
		return exitInvalidQuery
	}
	return exitRuntimeError
}
