package prepare

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/sqlrs/engine-local/internal/prepare/effectiveconfig"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// Ordinary settings and credentials share one protected read-only file; only
// the engine can select the DB network, username, password and runner image.
// See liquibase-container-component-structure.md, protected settings ownership.
func (m *PrepareService) liquibaseContainerRequestWithConfig(p preparedRequest, instance engineRuntime.Instance, args []string, password string, create func(effectiveconfig.ProtectedOptions) (*effectiveconfig.ProtectedConfig, error)) (LiquibaseRunRequest, *effectiveconfig.ProtectedConfig, error) {
	ordinary, err := withoutProjectDefaults(args)
	if err != nil {
		return LiquibaseRunRequest{}, nil, err
	}
	if instance.Binding.Validate() != nil || instance.ID == "" {
		return LiquibaseRunRequest{}, nil, fmt.Errorf("exact managed target required")
	}
	url := "jdbc:postgresql://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(5432)) + "/postgres"
	protected, err := create(effectiveconfig.ProtectedOptions{URL: url, Username: instance.Binding.Username, Password: password, Properties: p.liquibaseProperties})
	if err != nil {
		return LiquibaseRunRequest{}, nil, err
	}
	mounts := append([]engineRuntime.Mount(nil), p.liquibaseMounts...)
	mounts = append(mounts, engineRuntime.Mount{HostPath: protected.HostPath, ContainerPath: protected.ContainerPath, ReadOnly: true})
	return LiquibaseRunRequest{ImageID: p.liquibaseImageID, Args: append([]string{"--defaults-file=" + protected.ContainerPath}, ordinary...), WorkDir: p.liquibaseContainerWorkDir, Mounts: mounts, Network: "container:" + instance.ID}, protected, nil
}

func withoutProjectDefaults(args []string) ([]string, error) {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == "--defaults-file" {
			if i+1 >= len(args) {
				return nil, fmt.Errorf("defaults flag lacks value")
			}
			i++
			continue
		}
		if strings.HasPrefix(args[i], "--defaults-file=") {
			continue
		}
		out = append(out, args[i])
	}
	return out, nil
}

// Bound clone materialization follows a committed journal intent, never precedes it.
type boundCloneMaterializer interface {
	MaterializeBoundClone(context.Context, queue.ClonePlan) (string, error)
}
type boundCloneMaterializerFunc func(context.Context, queue.ClonePlan) (string, error)

func (f boundCloneMaterializerFunc) MaterializeBoundClone(ctx context.Context, clone queue.ClonePlan) (string, error) {
	return f(ctx, clone)
}

// projectedOrdinaryLiquibaseProperties prevents already selected file-bearing
// aliases from being interpreted again by the native defaults provider. Copy
// the map: admitted original values still belong to effective-input identity.
// See liquibase-search-path-component-amendment.md В§2 and SP18.
func projectedOrdinaryLiquibaseProperties(properties map[string]string, args []string) map[string]string {
	hasMain := false
	for _, arg := range args {
		if arg == "--changelog-file" || strings.HasPrefix(arg, "--changelog-file=") {
			hasMain = true
			break
		}
	}
	ordinary := make(map[string]string, len(properties))
	for key, value := range properties {
		lower := strings.ToLower(key)
		if lower == "searchpath" || lower == "liquibase.searchpath" {
			continue
		}
		// A defaults-only main still needs its existing provider value until
		// that operand has been explicitly selected and projected as well.
		if hasMain && (lower == "changelogfile" || lower == "liquibase.changelogfile" || lower == "liquibase.command.changelogfile") {
			continue
		}
		ordinary[key] = value
	}
	return ordinary
}
