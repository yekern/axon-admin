package console

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/yekern/axon"

	appconfig "axon-admin/config"
	appdemo "axon-admin/internal/demo"
)

// DemoResetCommand resets demo business data and reseeds admin + demo samples.
type DemoResetCommand struct{}

// NewDemoReset constructs the demo:reset command.
func NewDemoReset() *DemoResetCommand {
	return &DemoResetCommand{}
}

// Register attaches demo:reset to the root command.
func (c *DemoResetCommand) Register(root *cobra.Command, boot func() (*axon.Application, error)) error {
	cmd := &cobra.Command{
		Use:   "demo:reset",
		Short: "重置演示环境示例数据(清空业务表并重新执行 admin/demo seeder)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := boot()
			if err != nil {
				return err
			}
			if !appconfig.LoadDemo(app).Enabled {
				return errors.New("demo:reset: demo.enabled is false")
			}
			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}
			if err := appdemo.Reset(ctx, app); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "demo environment reset completed")
			return nil
		},
	}
	root.AddCommand(cmd)
	return nil
}
