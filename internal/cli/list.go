package cli

import (
	"fmt"
	"io"
	"reflect"

	"github.com/olekukonko/tablewriter"
	"github.com/soderluk/nirimgr/internal/domain/action"
	"github.com/soderluk/nirimgr/internal/domain/event"
	"github.com/spf13/cobra"
)

// newListCmd returns the command that lists the actions and events defined in nirimgr.
func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:       "list [actions|events]",
		Short:     "List all available actions or events that nirimgr has defined.",
		Args:      cobra.MinimumNArgs(1),
		ValidArgs: []string{"actions", "events"},
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			switch args[0] {
			case "actions":
				if _, err := fmt.Fprintln(out, "nirimgr supports the following actions:"); err != nil {
					return err
				}
				return renderTable(out, action.List(), func(name string) any {
					factory, _ := action.Get(name)
					return factory()
				})
			case "events":
				if _, err := fmt.Fprintln(out, "nirimgr supports the following events:"); err != nil {
					return err
				}
				return renderTable(out, event.List(), func(name string) any {
					factory, _ := event.Get(name)
					return factory()
				})
			default:
				return fmt.Errorf("unknown list type %q, expected actions or events", args[0])
			}
		},
	}
}

// renderTable writes a Name/Fields table of the named registry entries to out.
//
// newEntry returns a fresh value for a name, whose fields are listed.
func renderTable(out io.Writer, names []string, newEntry func(name string) any) error {
	table := tablewriter.NewWriter(out)
	table.Header([]string{"Name", "Fields"})
	for _, name := range names {
		fields := extractFields(newEntry(name))
		if err := table.Append([]string{name, fmt.Sprintf("%+v", fields)}); err != nil {
			_, _ = fmt.Fprintf(out, "could not append %v to table, error: %v", name, err)
			continue
		}
	}
	if err := table.Render(); err != nil {
		return fmt.Errorf("could not render table: %w", err)
	}
	return nil
}

// extractFields extracts the fields in a struct.
//
// Note: The AName and EName embedded structs are discarded for convenience.
func extractFields(s any) map[string]any {
	m := make(map[string]any)
	v := reflect.ValueOf(s)
	// nolint:govet
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	t := v.Type()
	for i := range v.NumField() {
		name := t.Field(i).Name
		if name == "AName" || name == "EName" {
			continue
		}
		value := v.Field(i).Interface()
		m[name] = value
	}
	return m
}
