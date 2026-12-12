//go:build linux

// Audited reuse: issue173-completion-program-2026-12-07.md F12.
package app

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type issue89CFCommand struct {
	read bool
	name string
	args []string
	out  string
	err  error
}

// CF04 replaces every command-capable hook. Ordered exact expectations reject
// unexpected destructive operations; no fallback can ever reach exec/sudo.
// Requirements: approved CF04 safety harness in the #89 CLI follow-up.
func issue89CFBtrfsCommands(t *testing.T, commands []issue89CFCommand) {
	t.Helper()
	look, run, read := localBtrfsLookPathFn, localBtrfsRunCommandFn, localBtrfsRunAllowFailureFn
	t.Cleanup(func() { localBtrfsLookPathFn, localBtrfsRunCommandFn, localBtrfsRunAllowFailureFn = look, run, read })
	localBtrfsLookPathFn = func(name string) (string, error) {
		t.Fatalf("unexpected program lookup %q", name)
		return "", errors.New("unexpected lookup")
	}
	index := 0
	invoke := func(isRead bool, command string, args ...string) (string, error) {
		// Verify the platform's real privilege routing rather than changing UID.
		if command == "sudo" {
			if os.Geteuid() == 0 || len(args) == 0 {
				t.Fatal("unexpected sudo routing")
			}
			command, args = args[0], args[1:]
		} else if !isRead && os.Geteuid() != 0 && command != "truncate" {
			t.Fatal("privileged command bypassed sudo", command)
		}
		if index >= len(commands) {
			t.Fatalf("unexpected command after refusal: %s %q", command, args)
		}
		want := commands[index]
		index++
		if want.read != isRead || want.name != command || !reflect.DeepEqual(want.args, args) {
			t.Fatalf("command %d = read:%v %s %q; want %#v", index, isRead, command, args, want)
		}
		return want.out, want.err
	}
	localBtrfsRunCommandFn = func(_ string, command string, args ...string) (string, error) { return invoke(false, command, args...) }
	localBtrfsRunAllowFailureFn = func(_ string, command string, args ...string) (string, error) { return invoke(true, command, args...) }
	t.Cleanup(func() {
		if index != len(commands) {
			t.Errorf("observed %d commands, want %d", index, len(commands))
		}
	})
}

func issue89CFBlock(path, out string, err error) issue89CFCommand {
	return issue89CFCommand{true, "blkid", []string{"-c", "/dev/null", "-o", "value", "-s", "TYPE", path}, out, err}
}
func issue89CFMount(path, out string, err error) issue89CFCommand {
	return issue89CFCommand{true, "findmnt", []string{"-n", "-o", "TARGET,FSTYPE", "-T", path}, out, err}
}

func TestIssue89CFBtrfsPlanningIsPure(t *testing.T) {
	for _, kind := range []string{"image", "device"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "store")
			issue89CFBtrfsCommands(t, nil)
			plan, err := planLocalBtrfsStore(kind, path)
			wantImage := filepath.Join(path, "btrfs.img")
			if kind == "device" {
				wantImage = path + ".btrfs.img"
			}
			if err != nil || plan.storeDir != path || plan.imagePath != wantImage || plan.devicePath != "" {
				t.Fatal("unexpected plan", plan, err)
			}
			entries, err := os.ReadDir(root)
			if err != nil || len(entries) != 0 {
				t.Fatal("planning mutated files", entries, err)
			}
		})
	}
}

func TestIssue89CFBtrfsImageCreationRefusals(t *testing.T) {
	for _, variant := range []string{"file-parent", "truncate-refused"} {
		t.Run(variant, func(t *testing.T) {
			root := t.TempDir()
			sentinel := filepath.Join(root, "sentinel")
			if err := os.WriteFile(sentinel, []byte("preserved"), 0600); err != nil {
				t.Fatal(err)
			}
			image := filepath.Join(root, "disk.img")
			problem := errors.New("cf-truncate-refused")
			var commands []issue89CFCommand
			if variant == "file-parent" {
				image = filepath.Join(sentinel, "disk.img")
			} else {
				commands = []issue89CFCommand{{false, "truncate", []string{"-s", "1G", image}, "", problem}}
			}
			issue89CFBtrfsCommands(t, commands)
			created, err := ensureLoopImage(image, localBtrfsInitOptions{StoreSizeGB: 1})
			if err == nil || created {
				t.Fatal("failed image returned usable result", created, err)
			}
			if variant == "truncate-refused" && !errors.Is(err, problem) {
				t.Fatal("lost image error", err)
			}
			if got, err := os.ReadFile(sentinel); err != nil || string(got) != "preserved" {
				t.Fatal("image refusal damaged unrelated data", err)
			}
		})
	}
}

func TestIssue89CFBtrfsLoopbackRefusalOrdering(t *testing.T) {
	for _, variant := range []string{"inspection-refused", "foreign-mounted", "reinit-unmount-refused"} {
		t.Run(variant, func(t *testing.T) {
			root := t.TempDir()
			image := filepath.Join(root, "disk.img")
			store := filepath.Join(root, "store")
			if err := os.WriteFile(image, []byte("owned-image"), 0600); err != nil {
				t.Fatal(err)
			}
			sentinel := filepath.Join(root, "unrelated")
			if err := os.WriteFile(sentinel, []byte("preserved"), 0600); err != nil {
				t.Fatal(err)
			}
			problem := errors.New("cf-inspection-or-unmount-refused")
			commands := []issue89CFCommand{issue89CFBlock(image, "btrfs", nil)}
			opts := localBtrfsInitOptions{}
			switch variant {
			case "inspection-refused":
				commands = append(commands, issue89CFMount(store, "", problem))
			case "foreign-mounted":
				commands = append(commands, issue89CFMount(store, store+" ext4", nil))
			case "reinit-unmount-refused":
				opts.Reinit = true
				opts.StoreSizeGB = 1
				commands = []issue89CFCommand{
					{false, "umount", []string{store}, "", nil},
					{false, "truncate", []string{"-s", "1G", image}, "", nil},
					issue89CFBlock(image, "btrfs", nil), issue89CFMount(store, store+" ext4", nil),
					{false, "umount", []string{store}, "", problem},
					{false, "umount", []string{"-l", store}, "", problem},
				}
			}
			issue89CFBtrfsCommands(t, commands)
			result, err := ensureLoopbackBtrfsStore(localBtrfsStorePlan{storeDir: store, imagePath: image}, opts)
			if err == nil || result != "" {
				t.Fatal("unverified store returned", result, err)
			}
			if variant == "foreign-mounted" {
				if !strings.Contains(err.Error(), "mounted as ext4") {
					t.Fatal("lost foreign-filesystem refusal", err)
				}
			} else if !errors.Is(err, problem) {
				t.Fatal("lost originating error", err)
			}
			if got, err := os.ReadFile(sentinel); err != nil || string(got) != "preserved" {
				t.Fatal("unrelated bytes changed", err)
			}
			if !opts.Reinit {
				if got, err := os.ReadFile(image); err != nil || string(got) != "owned-image" {
					t.Fatal("existing image changed", err)
				}
			}
		})
	}
}

func TestIssue89CFBtrfsDeviceRefusalOrdering(t *testing.T) {
	for _, variant := range []string{"inspection-refused", "foreign-filesystem"} {
		t.Run(variant, func(t *testing.T) {
			root := t.TempDir()
			device := filepath.Join(root, "owned-device")
			store := filepath.Join(root, "store")
			if err := os.WriteFile(device, []byte("preserved"), 0600); err != nil {
				t.Fatal(err)
			}
			problem := errors.New("cf-block-inspection-refused")
			block := issue89CFBlock(device, "ext4", nil)
			if variant == "inspection-refused" {
				block = issue89CFBlock(device, "", problem)
			}
			issue89CFBtrfsCommands(t, []issue89CFCommand{{true, "findmnt", []string{"-n", "-o", "TARGET,FSTYPE", "-S", device}, "", nil}, block})
			result, err := ensureDeviceBackedBtrfsStore(localBtrfsStorePlan{storeDir: store, devicePath: device}, localBtrfsInitOptions{})
			if err == nil || result != "" {
				t.Fatal("unverified device returned", result, err)
			}
			if variant == "inspection-refused" {
				if !errors.Is(err, problem) {
					t.Fatal("lost block inspection error", err)
				}
			} else if !strings.Contains(err.Error(), "device filesystem is ext4") {
				t.Fatal("lost foreign-device refusal", err)
			}
			if got, err := os.ReadFile(device); err != nil || string(got) != "preserved" {
				t.Fatal("device modified after refusal", err)
			}
		})
	}
}

func TestIssue89CFBtrfsNonRootMissingSudo(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("requires actual non-root effective UID; not qualified by root run")
	}
	issue89CFBtrfsCommands(t, nil)
	localBtrfsLookPathFn = func(name string) (string, error) {
		switch name {
		case "mkfs.btrfs", "mount", "umount", "findmnt", "truncate":
			return "/stub/" + name, nil
		case "sudo":
			return "", errors.New("missing")
		default:
			t.Fatal("unexpected lookup", name)
			return "", errors.New("unexpected")
		}
	}
	if err := ensureLocalBtrfsPrerequisites(localBtrfsStorePlan{imagePath: filepath.Join(t.TempDir(), "disk.img")}); err == nil || !strings.Contains(err.Error(), "sudo is required") {
		t.Fatal("missing prerequisite not refused", err)
	}
}

func TestIssue89CFBtrfsPrivilegeRouting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "owned-target")
	problem := errors.New("cf-routing-refused")
	issue89CFBtrfsCommands(t, []issue89CFCommand{{false, "umount", []string{path}, "", problem}})
	if _, err := runPrivilegedCommand("routing only", "umount", path); !errors.Is(err, problem) {
		t.Fatal("routing lost command refusal", err)
	}
	// The executed UID is recorded by -v; there is no UID mutation or real exec.
	t.Logf("qualified effective UID %d", os.Geteuid())
}
