package prepare

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/sqlrs/engine-local/internal/prepare/driverbundle"
	"github.com/sqlrs/engine-local/internal/prepare/inputbundle"
	"github.com/sqlrs/engine-local/internal/prepare/queue"
	"github.com/sqlrs/engine-local/internal/prepare/searchbinding"
	"github.com/sqlrs/engine-local/internal/preparecost"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

// Engine-owned capabilities; no request can select their implementations.
// See liquibase-container-component-structure.md and the #89 installation boundary.
type LiquibaseImageResolver interface {
	Resolve(context.Context, string, engineRuntime.RunnerPlatform) (engineRuntime.RunnerImageBinding, error)
}
type LiquibaseImageRuntime interface {
	RunnerPlatform(context.Context) (engineRuntime.RunnerPlatform, error)
	EnsureRunnerImage(context.Context, engineRuntime.RunnerImageBinding) (string, error)
	InspectRunnerImage(context.Context, engineRuntime.RunnerImageBinding) (engineRuntime.RunnerImageInspection, error)
}
type LiquibaseDriverStore interface {
	Publish(context.Context) (driverbundle.Binding, error)
	Materialize(context.Context, driverbundle.Binding, string) (*driverbundle.Materialized, error)
	OpenMaterialized(context.Context, driverbundle.Binding, string) (*driverbundle.Materialized, error)
}
type LiquibaseContainerDeps struct {
	Images           LiquibaseImageResolver
	Runtime          LiquibaseImageRuntime
	Sources          inputbundle.Store
	Drivers          LiquibaseDriverStore
	MaterializedRoot string
}
type liquibaseBindingQueue interface {
	GetLiquibaseJobBinding(context.Context, string) (queue.LiquibaseJobBinding, bool, error)
	GetLiquibaseExecutionForJob(context.Context, string) (queue.LiquibaseExecutionRecord, bool, error)
	BindLiquibaseExecution(context.Context, string, queue.LiquibaseExecutionRecord) error
}

// containerAdmissionSnapshot shares the pure revisioned codec with recovery
// and startup. It supplies search interpretation, not execution authority.
type containerAdmissionSnapshot = searchbinding.Snapshot

type persistedContainerRequest struct {
	Request
	Container *containerAdmissionSnapshot `json:"_sqlrs_container_admission,omitempty"`
}

// admitContainerLiquibase captures the exact immutable source closure before atomically
// saving the admitted job and its bundle lease. Failed replies require readback.
func (m *PrepareService) admitContainerLiquibase(ctx context.Context, job queue.JobRecord, p preparedRequest) error {
	q, ok := m.queue.(interface {
		AdmitLiquibaseJob(context.Context, queue.JobRecord, string, string) error
		ConfirmLiquibaseAdmission(context.Context, queue.JobRecord, string, string) (bool, error)
	})
	if !ok || m.containerLiquibase == nil {
		return fmt.Errorf("container Liquibase admission unavailable")
	}
	snapshot := &containerAdmissionSnapshot{SearchSemanticsRevision: searchbinding.Revision, SearchBinding: p.liquibaseSearchBinding, NormalizedArgs: append([]string(nil), p.normalizedArgs...), ContainerWorkDir: p.liquibaseContainerWorkDir}
	for _, mount := range p.liquibaseMounts {
		logical := strings.TrimPrefix(mount.ContainerPath, "/sqlrs/view/")
		if logical == mount.ContainerPath || logical == "" || strings.Contains(logical, "\\") || !mount.ReadOnly {
			return fmt.Errorf("invalid admitted mount")
		}
		snapshot.Mounts = append(snapshot.Mounts, mount.ContainerPath)
	}
	if err := snapshot.Validate(p.request.LiquibaseArgs); err != nil {
		return err
	}
	closure, err := collectLiquibaseSourceClosure(ctx, p, "")
	if err != nil {
		return err
	}
	files, directories := closure.selected()
	ref, err := preparecost.Observe(ctx, preparecost.InputPublish, func(child context.Context) (inputbundle.BundleRef, error) {
		return m.containerLiquibase.Sources.PublishView(child, files, directories)
	})
	if err != nil {
		return err
	}
	if err := closure.recheck(); err != nil {
		return err
	}
	// Request and the revisioned snapshot have closed scalar fields (UC02).
	encoded, _ := json.Marshal(persistedContainerRequest{Request: p.request, Container: snapshot})
	job.RequestJSON = strPtr(string(encoded))
	if err := preparecost.ObserveCall(ctx, preparecost.AdmissionCommit, func(child context.Context) error {
		return q.AdmitLiquibaseJob(child, job, p.request.LiquibaseVersion, ref.ManifestDigest)
	}); err != nil {
		confirmed, readErr := q.ConfirmLiquibaseAdmission(ctx, job, p.request.LiquibaseVersion, ref.ManifestDigest)
		if readErr != nil {
			return errors.Join(err, readErr)
		}
		if !confirmed {
			return err
		}
	}
	return nil
}

// bindContainerLiquibase materializes only CAS bytes and pins the exact trusted
// image/driver/config tuple before planning. It never launches a command.
func (m *PrepareService) bindContainerLiquibase(ctx context.Context, jobID string, p preparedRequest) (bound preparedRequest, cleanup func() error, returned error) {
	returned = preparecost.ObserveCall(ctx, preparecost.Binding, func(ctx context.Context) error {
		return m.withLiquibaseProjectionGate(ctx, jobID, func() error {
			var err error
			bound, cleanup, err = m.bindFreshContainerLiquibase(ctx, jobID, p)
			return err
		})
	})
	return
}

func (m *PrepareService) bindFreshContainerLiquibase(ctx context.Context, jobID string, p preparedRequest) (bound preparedRequest, cleanup func() error, returned error) {
	deps := m.containerLiquibase
	q, ok := m.queue.(liquibaseBindingQueue)
	if !ok || deps == nil || deps.Images == nil || deps.Runtime == nil {
		return p, nil, fmt.Errorf("trusted Liquibase binding unavailable")
	}
	admitted, found, err := q.GetLiquibaseJobBinding(ctx, jobID)
	if err != nil || !found || admitted.RequestedTag != p.request.LiquibaseVersion {
		return p, nil, queue.ErrLiquibaseBinding
	}
	owner, err := m.localLiquibaseProjectionOwner(true)
	if err != nil {
		return p, nil, err
	}
	job, err := owner.OpenJob(ctx, jobID)
	if err != nil {
		return p, nil, err
	}
	copy, err := job.AllocateCopy(ctx)
	if copy != nil {
		p.liquibaseProjection = copy
		cleanup = copy.Close
	}
	defer func() {
		if returned != nil {
			bound = p
		}
	}()
	if err != nil {
		return p, cleanup, err
	}
	destination := filepath.Join(copy.Sources, "bundle")
	if err := preparecost.ObserveCall(ctx, preparecost.InputMaterialize, func(child context.Context) error {
		return deps.Sources.Materialize(child, inputbundle.BundleRef{ManifestDigest: admitted.BundleManifestDigest}, destination)
	}); err != nil {
		return p, cleanup, err
	}
	properties, effective, err := readAdmittedLiquibaseSettings(destination, p)
	if err != nil {
		return p, cleanup, err
	}
	manifest, err := deps.Sources.ReadManifest(inputbundle.BundleRef{ManifestDigest: admitted.BundleManifestDigest})
	if err != nil {
		return p, cleanup, err
	}
	if err := verifyCapturedLiquibaseSourceClosure(ctx, p, destination, manifest); err != nil {
		return p, cleanup, err
	}
	p.liquibaseProperties = properties
	platform, err := deps.Runtime.RunnerPlatform(ctx)
	if err != nil {
		return p, cleanup, err
	}
	declaration := digestLiquibaseValues(p.request.ImageID, admitted.RequestedTag, canonicalLiquibaseDeclarationArgs(p.normalizedArgs))
	record, alreadyBound, err := q.GetLiquibaseExecutionForJob(ctx, jobID)
	if err != nil {
		return p, cleanup, err
	}
	if !alreadyBound {
		image, err := preparecost.Observe(ctx, preparecost.RunnerResolve, func(child context.Context) (engineRuntime.RunnerImageBinding, error) {
			return deps.Images.Resolve(child, admitted.RequestedTag, platform)
		})
		if err != nil {
			return p, cleanup, err
		}
		if image.Platform != platform || image.RequestedTag != admitted.RequestedTag || !canonicalSHA256.MatchString(image.ManifestDigest) || image.DigestRef != "liquibase/liquibase@"+image.ManifestDigest {
			return p, cleanup, queue.ErrLiquibaseBinding
		}
		if _, err := preparecost.Observe(ctx, preparecost.RunnerEnsure, func(child context.Context) (string, error) {
			return deps.Runtime.EnsureRunnerImage(child, image)
		}); err != nil {
			return p, cleanup, err
		}
		inventory, err := m.inspectLiquibaseInventory(ctx, image)
		if err != nil {
			return p, cleanup, err
		}
		driver, err := selectInventoryDriver(inventory)
		if err != nil {
			return p, cleanup, err
		}
		if driver.Mode == "mounted" {
			if deps.Drivers == nil {
				return p, cleanup, fmt.Errorf("verified JDBC artifact unavailable")
			}
			driver, err = deps.Drivers.Publish(ctx)
			if err != nil {
				return p, cleanup, err
			}
			if driver.Mode != "mounted" || driver.Digest != driverbundle.DriverDigest || driver.ArtifactRef == "" {
				return p, cleanup, queue.ErrLiquibaseBinding
			}
		}
		target := digestLiquibaseValues(p.managed.Key, p.managed.IdentityDigest, p.effectiveImageID())
		fingerprint, err := liquibaseResolvedFingerprint(liquibaseResolvedInputs{DeclarationDigest: declaration, RequestedTag: admitted.RequestedTag, DBImageDigest: digestLiquibaseValues(p.effectiveImageID()), TargetIdentityDigest: target, PlatformOS: platform.OS, PlatformArch: platform.Architecture, PlatformVariant: platform.Variant, ImageManifestDigest: image.ManifestDigest, DriverMode: driver.Mode, DriverDigest: driver.Digest, DriverArtifactRef: driver.ArtifactRef, BundleManifestDigest: admitted.BundleManifestDigest, EffectiveConfigDigest: effective, PolicyRevision: liquibaseContainerFingerprintDomain})
		if err != nil {
			return p, cleanup, err
		}
		record = queue.LiquibaseExecutionRecord{ExecutionFingerprint: fingerprint, DeclarationDigest: declaration, RequestedTag: admitted.RequestedTag, TargetIdentityDigest: target, PlatformOS: platform.OS, PlatformArch: platform.Architecture, PlatformVariant: platform.Variant, ImageIndexDigest: image.IndexDigest, ImageManifestDigest: image.ManifestDigest, DriverMode: driver.Mode, DriverDigest: driver.Digest, DriverArtifactRef: driver.ArtifactRef, BundleManifestDigest: admitted.BundleManifestDigest, EffectiveConfigDigest: effective, PolicyRevision: liquibaseContainerFingerprintDomain, CreatedAt: m.now().UTC().Format(time.RFC3339Nano)}
		if err := preparecost.ObserveCall(ctx, preparecost.BindingCommit, func(child context.Context) error {
			return q.BindLiquibaseExecution(child, jobID, record)
		}); err != nil {
			return p, cleanup, err
		}
	}
	if record.DeclarationDigest != declaration || record.EffectiveConfigDigest != effective || record.BundleManifestDigest != admitted.BundleManifestDigest || record.PlatformOS != platform.OS || record.PlatformArch != platform.Architecture || record.PlatformVariant != platform.Variant {
		return p, cleanup, queue.ErrLiquibaseBinding
	}
	image := engineRuntime.RunnerImageBinding{RequestedTag: record.RequestedTag, Platform: platform, IndexDigest: record.ImageIndexDigest, ManifestDigest: record.ImageManifestDigest, DigestRef: "liquibase/liquibase@" + record.ImageManifestDigest}
	// O2/CT03: the fresh branch already ensured this exact digest before its
	// inventory. Only a saved-binding entry needs the availability check here;
	// this is not a tag/inventory cache or permission to retry external effects.
	if alreadyBound {
		if _, err := preparecost.Observe(ctx, preparecost.RunnerEnsure, func(child context.Context) (string, error) {
			return deps.Runtime.EnsureRunnerImage(child, image)
		}); err != nil {
			return p, cleanup, err
		}
	}
	for i := range p.liquibaseMounts {
		logical := strings.TrimPrefix(p.liquibaseMounts[i].ContainerPath, "/sqlrs/view/")
		p.liquibaseMounts[i].HostPath = filepath.Join(destination, logical)
	}
	if record.DriverMode == "mounted" {
		if deps.Drivers == nil {
			return p, cleanup, fmt.Errorf("saved JDBC artifact unavailable")
		}
		driver, err := preparecost.Observe(ctx, preparecost.DriverMaterialize, func(child context.Context) (*driverbundle.Materialized, error) {
			return deps.Drivers.Materialize(child, driverbundle.Binding{Mode: record.DriverMode, Digest: record.DriverDigest, ArtifactRef: record.DriverArtifactRef}, filepath.Join(copy.Driver, "files"))
		})
		if err != nil {
			return p, cleanup, err
		}
		p.liquibaseMounts = append(p.liquibaseMounts, engineRuntime.Mount{HostPath: driver.HostPath, ContainerPath: driver.ContainerPath, ReadOnly: true})
	}
	p.liquibaseImageID, p.liquibaseFingerprint = image.DigestRef, record.ExecutionFingerprint
	p.liquibaseLockPaths, p.liquibaseSearchPaths = nil, nil
	return p, cleanup, nil
}

func digestLiquibaseValues(values ...any) string {
	bytes, _ := json.Marshal(values)
	sum := sha256.Sum256(bytes)
	return "sha256:" + hex.EncodeToString(sum[:])
}
