package prepare

import (
	"context"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
	"strings"
)

// Existing image-only test doubles, extracted unchanged for the approved SP
// identity and saved-binding cases. SQLite, bundles and ownership remain real.
type bindingImageResolver struct {
	calls int
	image engineRuntime.RunnerImageBinding
}

func (r *bindingImageResolver) Resolve(context.Context, string, engineRuntime.RunnerPlatform) (engineRuntime.RunnerImageBinding, error) {
	r.calls++
	return r.image, nil
}

type bindingImageRuntime struct {
	inspection engineRuntime.RunnerImageInspection
	ensures    int
}

func (r *bindingImageRuntime) RunnerPlatform(context.Context) (engineRuntime.RunnerPlatform, error) {
	return engineRuntime.RunnerPlatform{OS: "linux", Architecture: "amd64"}, nil
}

func (r *bindingImageRuntime) EnsureRunnerImage(context.Context, engineRuntime.RunnerImageBinding) (string, error) {
	r.ensures++
	return "sha256:" + strings.Repeat("c", 64), nil
}

func (r *bindingImageRuntime) InspectRunnerImage(context.Context, engineRuntime.RunnerImageBinding) (engineRuntime.RunnerImageInspection, error) {
	return r.inspection, nil
}
