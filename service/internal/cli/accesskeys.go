package cli

import (
	"fmt"
	"regexp"

	"github.com/spf13/cobra"
)

var accessKeyNameRe = regexp.MustCompile(`^[a-z0-9_]+$`)

func NewAccessKeyCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "accesskeys",
		Short: "Manage access keys",
	}

	cmd.AddCommand(createAccessKeyCmd(app))
	cmd.AddCommand(deleteAccessKeyCmd(app))

	return cmd
}

func createAccessKeyCmd(app *App) *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new access key",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !accessKeyNameRe.MatchString(name) {
				return fmt.Errorf("name must contain only lowercase letters, digits, and underscores")
			}

			key, plaintext, err := app.AccessKeys.Create(cmd.Context(), name)
			if err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Name: %s\n", key.Name)
			fmt.Fprintf(cmd.OutOrStdout(), "Key:  %s\n", plaintext)
			fmt.Fprintln(cmd.OutOrStdout(), "\nStore this key securely — it will not be shown again.")

			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Name for the access key (required)")
	cmd.MarkFlagRequired("name")

	return cmd
}

func deleteAccessKeyCmd(app *App) *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete an access key by name",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.AccessKeys.Delete(cmd.Context(), name); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Access key %s deleted.\n", name)
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Name of the access key to delete (required)")
	cmd.MarkFlagRequired("name")

	return cmd
}
