package client_settings_dev

import (
	"context"

	"dagger/client-settings-dev/internal/dagger/clients/greetings"

	"dagger.io/dagger/core"
)

type ClientSettingsDev struct {
	// Image the build runs on.
	BaseImageAddress string

	// +private
	Source *core.Directory
}

func New(
	ws *core.Workspace,
	// +default="alpine:3.21"
	baseImageAddress string,
) *ClientSettingsDev {
	return &ClientSettingsDev{
		BaseImageAddress: baseImageAddress,
		Source: ws.Directory("/", core.WorkspaceDirectoryOpts{
			Exclude: []string{"**/.git", "**/.dagger", "**/vendor"},
		}),
	}
}

// A container with the source mounted, ready to build on.
func (m *ClientSettingsDev) Container() *core.Container {
	return core.NewContainer().
		From(m.BaseImageAddress).
		WithDirectory("/src", m.Source).
		WithWorkdir("/src")
}

func (m *ClientSettingsDev) Greet(ctx context.Context, name string) (*core.Container, error) {
	hello, err := greetings.New().Hello(ctx, name)
	if err != nil {
		return nil, err
	}

	return m.Container().WithExec([]string{"echo", hello}), nil
}
