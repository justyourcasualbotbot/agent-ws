package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi"
)

const (
	exitOK      = 0
	exitRuntime = 1
	exitUsage   = 2

	commandTimeout = 30 * time.Second
	stopTimeout    = 5 * time.Second

	defaultDir = ".agent-ws"
)

// options holds the global flags.
type options struct {
	dir, agent, parent, task, host string
	port                           int
	json                           bool
}

// usageError marks a bad invocation detected after cobra's own parsing.
type usageError struct{ message string }

func (e usageError) Error() string { return e.message }

func usagef(format string, args ...any) error {
	return usageError{message: fmt.Sprintf(format, args...)}
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	opts := &options{}
	ran := false

	root := &cobra.Command{
		Use:           "ws",
		Short:         "agent-ws workspace orchestrator CLI",
		Version:       userapi.New().Version(),
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE:          help,
		PersistentPreRunE: func(*cobra.Command, []string) error {
			ran = true
			if opts.port < 1 || opts.port > 65535 {
				return usagef("--port must be between 1 and 65535")
			}
			return nil
		},
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)

	dir := os.Getenv("WS_DIR")
	if dir == "" {
		dir = defaultDir
	}
	flags := root.PersistentFlags()
	flags.StringVar(&opts.dir, "dir", dir, "workspace directory (env WS_DIR)")
	flags.StringVar(&opts.agent, "agent", "", "agent_id (default $WS_AGENT_ID, $T3CODE_THREAD_ID, branch, main)")
	flags.StringVar(&opts.parent, "parent", "", "parent_agent recorded with a status")
	flags.StringVar(&opts.task, "task", "", "task_id recorded with a status")
	flags.BoolVar(&opts.json, "json", false, "emit snake_case JSON")
	flags.StringVar(&opts.host, "host", "127.0.0.1", "dashboard host for links (env WS_BASE_URL wins)")
	flags.IntVar(&opts.port, "port", 20000, "dashboard port for links")

	root.AddCommand(newInitCmd(opts), newURLCmd(opts), newStatusCmd(opts), newPlanCmd(opts))

	err := root.ExecuteContext(ctx)
	if err == nil {
		return exitOK
	}

	message := err.Error()
	var coded userapi.CodedError
	if errors.As(err, &coded) && coded.ErrorCode() == string(userapi.WorkspaceErrNotInitialized) {
		message += " (run `ws init`)"
	}
	_, _ = fmt.Fprintf(stderr, "ws: %s\n", oneLine(message))

	// Anything cobra rejects before the pre-run hook is a usage error.
	var usage usageError
	if !ran || errors.As(err, &usage) {
		return exitUsage
	}
	return exitRuntime
}

func help(cmd *cobra.Command, _ []string) error { return cmd.Help() }

// oneLine replaces control characters, so that a value cannot break a line or
// emit a terminal escape.
func oneLine(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}

// withApp runs fn against a started one-shot application.
func withApp(cmd *cobra.Command, fn func(context.Context, userapi.App) error) (err error) {
	ctx, cancel := context.WithTimeout(cmd.Context(), commandTimeout)
	defer cancel()
	app := userapi.New()
	if err := app.Initialize(ctx, "", nil); err != nil {
		return err
	}
	if err := app.Start(ctx); err != nil {
		return err
	}
	defer func() {
		stopCtx, stopCancel := context.WithTimeout(context.WithoutCancel(ctx), stopTimeout)
		defer stopCancel()
		err = errors.Join(err, app.Stop(stopCtx))
	}()
	return fn(ctx, app)
}

// explicitDir returns the --dir or WS_DIR value, empty when neither was given.
func (o *options) explicitDir(cmd *cobra.Command) string {
	if cmd.Flags().Changed("dir") || os.Getenv("WS_DIR") != "" {
		return o.dir
	}
	return ""
}

// resolve finds the project of the working directory and the caller's agent_id.
// An explicit directory replaces the registered one for this command.
func (o *options) resolve(ctx context.Context, cmd *cobra.Command, app userapi.App) (userapi.ResolveResult, error) {
	res, err := app.ResolveWorkspace(ctx, userapi.ResolveRequest{
		Identity: userapi.IdentityInput{ExplicitFlag: o.agent},
	})
	if err != nil {
		return res, err
	}
	if dir := o.explicitDir(cmd); dir != "" {
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(res.Project.RootPath, dir)
		}
		res.Project.WSDir = filepath.Clean(dir)
	}
	return res, nil
}

func (o *options) baseURL() string {
	if base := strings.TrimRight(os.Getenv("WS_BASE_URL"), "/"); base != "" {
		return base
	}
	return "http://" + net.JoinHostPort(o.host, strconv.Itoa(o.port))
}

// pageURL links to a dashboard page of the project.
func (o *options) pageURL(slug, page string) string {
	return o.baseURL() + "/p/" + url.PathEscape(slug) + "/#/" + page
}

// emit writes v as one line of JSON under --json, else text.
func (o *options) emit(cmd *cobra.Command, v any, text string) error {
	if o.json {
		enc := json.NewEncoder(cmd.OutOrStdout())
		enc.SetEscapeHTML(false)
		return enc.Encode(v)
	}
	_, err := io.WriteString(cmd.OutOrStdout(), text)
	return err
}
