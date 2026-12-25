package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/justyourcasualbotbot/agent-ws/internal/userapi"
)

type initOutput struct {
	Slug             string   `json:"slug"`
	RootPath         string   `json:"root_path"`
	WSDir            string   `json:"ws_dir"`
	URL              string   `json:"url"`
	Created          bool     `json:"created"`
	CreatedFiles     []string `json:"created_files"`
	GitignoreWarning bool     `json:"gitignore_warning"`
}

func newInitCmd(opts *options) *cobra.Command {
	var slug string
	cmd := &cobra.Command{
		Use:   "init",
		Short: "create the workspace directory and register the project",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Changed("slug") && !strings.ContainsAny(strings.ToLower(slug), "abcdefghijklmnopqrstuvwxyz0123456789") {
				return usagef("--slug needs at least one letter or digit")
			}
			return withApp(cmd, func(ctx context.Context, app userapi.App) error {
				dir := opts.explicitDir(cmd)
				res, err := app.InitWorkspace(ctx, userapi.InitRequest{Slug: slug, Dir: dir, Update: dir != ""})
				if err != nil {
					return err
				}
				out := initOutput{
					Slug:             res.Project.Slug,
					RootPath:         res.Project.RootPath,
					WSDir:            res.Project.WSDir,
					URL:              opts.pageURL(res.Project.Slug, "feed"),
					Created:          res.Created,
					CreatedFiles:     append([]string{}, res.CreatedFiles...),
					GitignoreWarning: res.GitignoreWarning,
				}
				text := fmt.Sprintf("OK slug=%s dir=%s\nurl=%s\n", out.Slug, oneLine(out.WSDir), out.URL)
				if out.GitignoreWarning {
					name := out.WSDir
					if rel, err := filepath.Rel(out.RootPath, out.WSDir); err == nil && filepath.IsLocal(rel) {
						name = rel
					}
					text += fmt.Sprintf("WARN: %s/ is not gitignored\n", oneLine(name))
				}
				return opts.emit(cmd, out, text)
			})
		},
	}
	cmd.Flags().StringVar(&slug, "slug", "", "project slug (default: root directory name)")
	return cmd
}
