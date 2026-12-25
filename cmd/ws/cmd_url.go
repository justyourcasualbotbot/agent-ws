package main

import (
	"context"
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi"
)

type urlOutput struct {
	Slug   string `json:"slug"`
	Target string `json:"target"`
	URL    string `json:"url"`
}

func newURLCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "url [feed|plan|plan:<anchor>|projects|/]",
		Short: "print a dashboard deep link",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := "feed"
			if len(args) == 1 {
				target = args[0]
			}
			emit := func(slug, link string) error {
				return opts.emit(cmd, urlOutput{Slug: slug, Target: target, URL: link}, link+"\n")
			}

			var page string
			anchor, isAnchor := strings.CutPrefix(target, "plan:")
			switch {
			case target == "projects" || target == "/":
				// The project list needs no current project.
				return emit("", opts.baseURL()+"/")
			case target == "feed" || target == "plan":
				page = target
			case isAnchor && anchor != "":
				page = "plan#" + url.PathEscape(anchor)
			default:
				return usagef("unsupported url target %q (want feed, plan, plan:<anchor>, projects or /)", target)
			}
			return withApp(cmd, func(ctx context.Context, app userapi.App) error {
				res, err := opts.resolve(ctx, cmd, app)
				if err != nil {
					return err
				}
				return emit(res.Project.Slug, opts.pageURL(res.Project.Slug, page))
			})
		},
	}
}
