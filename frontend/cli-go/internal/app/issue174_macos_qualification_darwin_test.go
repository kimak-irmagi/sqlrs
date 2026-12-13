package app

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/sqlrs/cli/internal/cli"
	"github.com/sqlrs/cli/internal/enginebin"
	"github.com/sqlrs/cli/internal/refctx"
	"gopkg.in/yaml.v3"
)

// AM01 follows issue174-macos-cli-qualification-amendment-2026-12-13.md:
// Darwin rejects unsupported backends before discovery or workspace mutation.
func TestIssue174MacOSInitBackendQualification(t *testing.T) {
	home := issue173CanonicalTempDir(t)
	t.Setenv("HOME", home)
	store := filepath.Join(home, "state-store")
	t.Setenv("SQLRS_STATE_STORE", store)
	root := issue173CanonicalTempDir(t)
	sentinel := filepath.Join(root, "keep.txt")
	if err := os.WriteFile(sentinel, []byte("user data\n"), 0600); err != nil {
		t.Fatal(err)
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	hostCalls, provisionCalls := 0, 0
	withHostResolver(t, func(req enginebin.Request) (enginebin.Resolved, error) {
		hostCalls++
		return issue89DefaultHostResolver(req)
	})
	previous := initLocalBtrfsStoreFn
	initLocalBtrfsStoreFn = func(localBtrfsInitOptions) (localBtrfsInitResult, error) {
		provisionCalls++
		return localBtrfsInitResult{}, errors.New("unexpected Btrfs provisioning")
	}
	t.Cleanup(func() { initLocalBtrfsStoreFn = previous })
	var output bytes.Buffer
	if err := runInit(&output, root, "", []string{"local", "--snapshot", "copy", "--engine", executable}, false); err != nil {
		t.Fatal(err)
	}
	if hostCalls != 1 || provisionCalls != 0 {
		t.Fatalf("copy discovery/provision calls = %d/%d", hostCalls, provisionCalls)
	}
	configBytes, err := os.ReadFile(filepath.Join(root, ".sqlrs", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var config map[string]any
	if err := yaml.Unmarshal(configBytes, &config); err != nil {
		t.Fatal(err)
	}
	if nestedMapString(config, "snapshot", "backend") != "copy" || nestedMapString(config, "engine", "storePath") != store || !bytes.HasSuffix(configBytes, []byte("\n")) {
		t.Fatalf("invalid copy configuration: %s", configBytes)
	}
	if nestedMapString(config, "orchestrator", "daemonPath") == "" {
		t.Fatal("explicit host engine was not retained")
	}
	if got, err := os.ReadFile(sentinel); err != nil || string(got) != "user data\n" {
		t.Fatalf("copy initialization changed user data: %q, %v", got, err)
	}
	before := issue174MacTree(t, root)
	for _, args := range [][]string{
		{"--snapshot", "overlay"}, {"--snapshot", "btrfs"},
		{"--store", "image"}, {"--store", "image", "--snapshot", "auto"},
		{"--store", "device", "--store-path", "/dev/sqlrs-test"},
		{"--store", "device", "--store-path", "/dev/sqlrs-test", "--snapshot", "auto"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			output.Reset()
			err := runInit(&output, root, "", append([]string{"local", "--update"}, args...), false)
			issue174MacUsageError(t, err)
			if !strings.Contains(err.Error(), "supported") || hostCalls != 1 || provisionCalls != 0 || !reflect.DeepEqual(before, issue174MacTree(t, root)) {
				t.Fatalf("unsupported backend mutated workspace or reached discovery: %v, %d/%d", err, hostCalls, provisionCalls)
			}
		})
	}
}

// AM02 keeps path calculation side-effect free and home failures ahead of init.
func TestIssue174MacOSStoreHomeQualification(t *testing.T) {
	home := issue173CanonicalTempDir(t)
	xdg := filepath.Join(home, "xdg-must-not-exist")
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", xdg)
	explicit := filepath.Join(home, "explicit-store")
	t.Setenv("SQLRS_STATE_STORE", explicit)
	if got, err := defaultStoreRoot(); err != nil || got != explicit {
		t.Fatalf("explicit store = %q, %v", got, err)
	}
	t.Setenv("SQLRS_STATE_STORE", "")
	want := filepath.Join(home, "Library", "Application Support", "sqlrs", "state", "store")
	if got, err := defaultStoreRoot(); err != nil || got != want {
		t.Fatalf("Darwin default = %q, %v; want %q", got, err, want)
	}
	if entries, err := os.ReadDir(home); err != nil || len(entries) != 0 {
		t.Fatalf("path resolution created directories: %v %v", entries, err)
	}
	root := issue173CanonicalTempDir(t)
	if err := os.WriteFile(filepath.Join(root, "keep.txt"), []byte("keep\n"), 0600); err != nil {
		t.Fatal(err)
	}
	before := issue174MacTree(t, root)
	hostCalls := 0
	withHostResolver(t, func(enginebin.Request) (enginebin.Resolved, error) {
		hostCalls++
		return enginebin.Resolved{}, errors.New("unexpected discovery")
	})
	t.Setenv("HOME", "")
	var output bytes.Buffer
	err := runInit(&output, root, "", []string{"local", "--snapshot", "copy", "--store", "dir"}, false)
	issue174MacUsageError(t, err)
	if !strings.Contains(err.Error(), "HOME") || hostCalls != 0 || !reflect.DeepEqual(before, issue174MacTree(t, root)) {
		t.Fatalf("missing HOME lost diagnostic or mutated workspace: %v, calls=%d", err, hostCalls)
	}
}

// AM03 uses a real worktree cleanup and counts its Git removal command. The
// existing context is projected as blob without adding a product test hook.
func TestIssue174MacOSBlobStageCreationQualification(t *testing.T) {
	for _, kind := range []string{"psql", "liquibase"} {
		t.Run(kind, func(t *testing.T) {
			for _, fail := range []bool{false, true} {
				t.Run(fmt.Sprintf("temp-parent-is-file=%t", fail), func(t *testing.T) {
					repo := issue173CanonicalTempDir(t)
					temp := issue89StageTemp(t)
					data := []byte("--liquibase formatted sql\n--changeset app:am03\nSELECT 1;\n")
					if err := os.WriteFile(filepath.Join(repo, "input.sql"), data, 0600); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(repo, "keep.txt"), []byte("unselected\n"), 0600); err != nil {
						t.Fatal(err)
					}
					git, err := exec.LookPath("git")
					if err != nil {
						t.Fatal(err)
					}
					for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=AM03", "-c", "user.email=am03@example.invalid", "commit", "-qm", "fixture"}} {
						cmd := exec.Command(git, args...)
						cmd.Dir = repo
						if out, err := cmd.CombinedOutput(); err != nil {
							t.Fatalf("git %v: %s: %v", args, out, err)
						}
					}
					ctx, err := refctx.Resolve(repo, repo, "HEAD", "worktree", false)
					if err != nil {
						t.Fatal(err)
					}
					worktree := ctx.WorkspaceRoot
					t.Cleanup(func() {
						if _, err := os.Stat(worktree); err == nil {
							_ = ctx.Cleanup()
						}
					})
					ctx.RefMode = "blob"
					bin := issue173CanonicalTempDir(t)
					log := filepath.Join(bin, "cleanup.log")
					wrapper := "#!/bin/sh\nif [ \"$1\" = -C ] && [ \"$3\" = worktree ] && [ \"$4\" = remove ]; then printf 'remove\\n' >> " + strconv.Quote(log) + "; fi\nexec " + strconv.Quote(git) + " \"$@\"\n"
					if err := os.WriteFile(filepath.Join(bin, "git"), []byte(wrapper), 0700); err != nil {
						t.Fatal(err)
					}
					t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
					before := issue174MacTree(t, repo)
					badParent := filepath.Join(temp, "not-a-directory")
					if fail {
						if err := os.WriteFile(badParent, []byte("keep temp parent\n"), 0600); err != nil {
							t.Fatal(err)
						}
						t.Setenv("TMPDIR", badParent)
					}
					parsed := prepareArgs{PsqlArgs: []string{"-f", "input.sql"}}
					var binding prepareStageBinding
					if kind == "psql" {
						binding, err = bindPreparePsqlInputs(cli.PrepareOptions{}, worktree, worktree, parsed, &ctx, nil)
					} else {
						parsed.PsqlArgs = []string{"--changelog-file", "input.sql", "update"}
						binding, err = bindPrepareLiquibaseInputs(cli.PrepareOptions{}, worktree, worktree, parsed, &ctx, false)
					}
					if fail {
						if err == nil || !strings.Contains(err.Error(), badParent) || !strings.Contains(err.Error(), "not a directory") || binding.PsqlArgs != nil || binding.LiquibaseArgs != nil || binding.Stdin != nil || binding.WorkDir != "" || binding.cleanup != nil {
							t.Fatalf("stage failure lost primary error or returned partial binding: %+v, %v", binding, err)
						}
						if got, err := os.ReadFile(badParent); err != nil || string(got) != "keep temp parent\n" {
							t.Fatalf("temporary parent changed: %q, %v", got, err)
						}
					} else {
						if err != nil || binding.cleanup == nil {
							t.Fatalf("valid projection failed: %+v, %v", binding, err)
						}
						stageFile := ""
						if kind == "psql" && len(binding.PsqlArgs) == 2 {
							stageFile = binding.PsqlArgs[1]
						} else if kind == "liquibase" {
							stageFile = filepath.Join(binding.WorkDir, "input.sql")
						}
						if !strings.HasPrefix(stageFile, temp+string(filepath.Separator)) || strings.HasPrefix(stageFile, worktree+string(filepath.Separator)) {
							t.Fatalf("binding did not select independent stage: %q", stageFile)
						}
						if got, err := os.ReadFile(stageFile); err != nil || !bytes.Equal(got, data) {
							t.Fatalf("staged selected input = %q, %v", got, err)
						}
						if err := binding.cleanup(); err != nil {
							t.Fatal(err)
						}
					}
					if got, err := os.ReadFile(log); err != nil || string(got) != "remove\n" {
						t.Fatalf("caller cleanup must run once: %q, %v", got, err)
					}
					if _, err := os.Stat(worktree); !os.IsNotExist(err) || !reflect.DeepEqual(before, issue174MacTree(t, repo)) {
						t.Fatalf("caller projection remains or original inputs changed: %v", err)
					}
					entries, err := os.ReadDir(temp)
					wantEntries := 0
					if fail {
						wantEntries = 1
					}
					if err != nil || len(entries) != wantEntries {
						t.Fatalf("partial projection leaked: %v, %v", entries, err)
					}
				})
			}
		})
	}
}

func issue174MacUsageError(t *testing.T, err error) {
	t.Helper()
	var problem *ExitError
	if !errors.As(err, &problem) || problem.Code != 64 {
		t.Fatalf("expected usage exit 64, got %v", err)
	}
}

// Preserve all user paths, file bytes and permission bits, excluding Git's own
// worktree registration metadata, which legitimate cleanup necessarily changes.
func issue174MacTree(t *testing.T, root string) map[string]string {
	t.Helper()
	result := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Name() == ".git" {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		result[rel] = info.Mode().String()
		if !entry.IsDir() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			result[rel] += ":" + string(data)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}
