package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi"
)

type checkOutput struct {
	TaskID  string           `json:"task_id"`
	Checked bool             `json:"checked"`
	Changed bool             `json:"changed"`
	URL     string           `json:"url"`
	Task    userapi.PlanTask `json:"task"`
}

func newPlanCmd(opts *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "plan",
		Short: "read and check off the project plan",
		Args:  cobra.NoArgs,
		RunE:  help,
	}
	cmd.AddCommand(newPlanReadCmd(opts), newPlanCheckCmd(opts))
	return cmd
}

func newPlanReadCmd(opts *options) *cobra.Command {
	var section string
	cmd := &cobra.Command{
		Use:   "read",
		Short: "print plan.md or one section",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Changed("section") && strings.TrimSpace(section) == "" {
				return usagef("--section must not be empty")
			}
			return withApp(cmd, func(ctx context.Context, app userapi.App) error {
				res, err := opts.resolve(ctx, cmd, app)
				if err != nil {
					return err
				}
				plan, err := app.ReadPlan(ctx, userapi.ReadPlanRequest{WSDir: res.Project.WSDir, Section: section})
				if err != nil {
					return err
				}
				text := plan.Markdown
				if text != "" && !strings.HasSuffix(text, "\n") {
					text += "\n"
				}
				return opts.emit(cmd, plan, text)
			})
		},
	}
	cmd.Flags().StringVar(&section, "section", "", "heading slug or title")
	return cmd
}

func newPlanCheckCmd(opts *options) *cobra.Command {
	var uncheck bool
	cmd := &cobra.Command{
		Use:   "check <id> [note...]",
		Short: "check off a plan task by its anchor",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := strings.TrimSpace(args[0])
			if id == "" {
				return usagef("task id must not be empty")
			}
			note := strings.TrimSpace(strings.Join(args[1:], " "))
			return withApp(cmd, func(ctx context.Context, app userapi.App) error {
				res, err := opts.resolve(ctx, cmd, app)
				if err != nil {
					return err
				}
				checked, err := app.CheckPlanTask(ctx, userapi.CheckPlanTaskRequest{
					WSDir:   res.Project.WSDir,
					Slug:    res.Project.Slug,
					AgentID: res.Identity.AgentID,
					ID:      id,
					Checked: !uncheck,
					Note:    note,
				})
				if err != nil {
					return err
				}
				out := checkOutput{
					TaskID:  checked.Task.ID,
					Checked: checked.Task.Checked,
					Changed: checked.Changed,
					URL:     opts.pageURL(res.Project.Slug, "plan"),
					Task:    checked.Task,
				}
				return opts.emit(cmd, out, fmt.Sprintf("OK task=%s checked=%t changed=%t url=%s\n",
					oneLine(out.TaskID), out.Checked, out.Changed, out.URL))
			})
		},
	}
	cmd.Flags().BoolVar(&uncheck, "uncheck", false, "clear the checkbox instead")
	return cmd
}
