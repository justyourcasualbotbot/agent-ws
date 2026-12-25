package main

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi"
)

var statusStates = []string{"info", "working", "blocked", "done"}

type statusOutput struct {
	Seq         uint64    `json:"seq"`
	TS          time.Time `json:"ts"`
	ProjectID   string    `json:"project_id"`
	AgentID     string    `json:"agent_id"`
	ParentAgent string    `json:"parent_agent"`
	TaskID      string    `json:"task_id"`
	State       string    `json:"state"`
	Message     string    `json:"message"`
	URL         string    `json:"url"`
}

func newStatusCmd(opts *options) *cobra.Command {
	var state string
	cmd := &cobra.Command{
		Use:   `status "<message>"`,
		Short: "post a status update to the project feed",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			message := args[0]
			if strings.TrimSpace(message) == "" {
				return usagef("status message must not be empty")
			}
			if !slices.Contains(statusStates, state) {
				return usagef("--state must be one of %s", strings.Join(statusStates, ", "))
			}
			return withApp(cmd, func(ctx context.Context, app userapi.App) error {
				res, err := opts.resolve(ctx, cmd, app)
				if err != nil {
					return err
				}
				posted, err := app.PostStatus(ctx, userapi.PostStatusRequest{
					WSDir:       res.Project.WSDir,
					ProjectID:   res.Project.Slug,
					AgentID:     res.Identity.AgentID,
					ParentAgent: opts.parent,
					TaskID:      opts.task,
					Message:     message,
					State:       state,
				})
				if err != nil {
					return err
				}
				record := posted.Record
				out := statusOutput{
					Seq:         record.Seq,
					TS:          record.TS,
					ProjectID:   record.ProjectID,
					AgentID:     record.AgentID,
					ParentAgent: record.ParentAgent,
					TaskID:      record.TaskID,
					State:       state,
					Message:     message,
					URL:         opts.pageURL(res.Project.Slug, "feed"),
				}
				return opts.emit(cmd, out, fmt.Sprintf("OK seq=%d agent=%s state=%s url=%s\n",
					out.Seq, oneLine(out.AgentID), out.State, out.URL))
			})
		},
	}
	cmd.Flags().StringVar(&state, "state", "info", "one of "+strings.Join(statusStates, ", "))
	return cmd
}
