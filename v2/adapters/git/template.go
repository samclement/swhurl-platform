package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	appsrules "github.com/samclement/swhurl-platform/v2/apps/rules"
)

// TemplateSource reads the template/ tree from an anonymously fetched public pin.
type TemplateSource interface {
	FetchTemplate(ctx context.Context, work, repository, revision string) (string, []appsrules.TemplateFile, error)
}

// FetchTemplate checks the fetched commit before listing paths, and checks the whole listing before reading blobs.
// No checkout, attributes, submodules or hooks run. Only Git's scratch storage and transfer are not byte-limited.
func (c *Command) FetchTemplate(ctx context.Context, work, repository, revision string) (string, []appsrules.TemplateFile, error) {
	if !appsrules.ValidTemplatePin(repository, revision) {
		return "", nil, refuse("invalid_template_pin")
	}
	ctx, cancel := context.WithTimeout(ctx, ReadTimeout)
	defer cancel()
	dir, err := os.MkdirTemp(work, "template-git-")
	if err != nil {
		return "", nil, refuse("template_scratch_unavailable")
	}
	defer os.RemoveAll(dir)
	dir, err = filepath.Abs(dir)
	if err != nil {
		return "", nil, refuse("template_scratch_unavailable")
	}
	resolved, err := c.fetchPin(ctx, dir, repository, revision)
	if err != nil {
		return "", nil, err
	}
	listing, err := c.templateGit(ctx, dir, "", appsrules.MaxTemplateEntries*1100,
		"ls-tree", "-r", "-t", "-z", resolved, "--", "template")
	if err != nil {
		return "", nil, err
	}
	files, err := templateBlobs(listing)
	if err != nil {
		return "", nil, err
	}
	source, err := c.readTemplateBlobs(ctx, dir, files)
	if err != nil {
		return "", nil, err
	}
	return resolved, source, ctx.Err()
}

func (c *Command) fetchPin(ctx context.Context, dir, repository, revision string) (string, error) {
	if _, err := c.templateGit(ctx, dir, "", 1024, "init", "--bare", "--template=", "--object-format=sha1", "."); err != nil {
		return "", err
	}
	if _, err := c.templateGit(ctx, dir, "", 1024, "fetch", "--depth=1", "--no-tags", "--no-recurse-submodules",
		"--no-auto-maintenance", "https://github.com/"+repository+".git", revision); err != nil {
		return "", err
	}
	out, err := c.templateGit(ctx, dir, "", 64, "rev-parse", "--verify", "FETCH_HEAD^{commit}")
	if err != nil {
		return "", err
	}
	if string(out) != revision+"\n" {
		return "", refuse("template_revision_mismatch")
	}
	return strings.TrimSuffix(string(out), "\n"), nil
}

func (c *Command) templateGit(ctx context.Context, dir, input string, limit int, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, c.Binary, append([]string{"-c", "http.followRedirects=false", "-c", "core.hooksPath=/dev/null", "-c", "fetch.fsckObjects=true"}, args...)...)
	command.Dir = dir
	command.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "XDG_CONFIG_HOME=" + dir,
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0", "GIT_ALLOW_PROTOCOL=https"}
	// Killing only Git would leave remote-https and index-pack able to outlive the deadline.
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.Cancel = func() error {
		err := syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	command.WaitDelay = time.Second
	stdout := &bounded{limit: limit}
	command.Stdout, command.Stdin = stdout, strings.NewReader(input)
	err := command.Run()
	switch {
	case ctx.Err() != nil:
		return nil, refuse("template_acquisition_cancelled_or_timed_out")
	case stdout.exceeded:
		return nil, refuse("template_byte_limit_exceeded")
	case err != nil:
		return nil, &Error{Reason: "template_git_failed", Detail: args[0]}
	}
	return stdout.buffer.Bytes(), nil
}

type templateBlob struct {
	path, id   string
	executable bool
}

func templateBlobs(listing []byte) ([]templateBlob, error) {
	var files []templateBlob
	for i := 0; len(listing) != 0; i++ {
		if i > appsrules.MaxTemplateEntries { // The first entry is the template/ root.
			return nil, refuse("template_entry_limit_exceeded")
		}
		entry, rest, ok := bytes.Cut(listing, []byte{0})
		if !ok {
			return nil, refuse("invalid_template_listing")
		}
		listing = rest
		file, err := templateEntry(string(entry))
		if err != nil {
			return nil, err
		}
		if file.id != "" {
			files = append(files, file)
		}
	}
	if len(files) == 0 {
		return nil, refuse("template_has_no_files")
	}
	return files, nil
}

func templateEntry(entry string) (templateBlob, error) {
	info, name, ok := strings.Cut(entry, "\t")
	fields := strings.Split(info, " ")
	if !ok || !validTemplateEntryFields(fields) {
		return templateBlob{}, refuse("invalid_template_listing")
	}
	isDir := fields[0] == "040000" && fields[1] == "tree"
	if isDir && name == "template" {
		return templateBlob{}, nil
	}
	path, ok := strings.CutPrefix(name, "template/")
	if !ok {
		return templateBlob{}, refuse("template_is_not_a_directory")
	}
	if err := appsrules.ValidateTemplatePath(path); err != nil {
		return templateBlob{}, err
	}
	if isDir {
		return templateBlob{}, nil
	}
	if !regularTemplateMode(fields[0], fields[1]) {
		return templateBlob{}, fmt.Errorf("template entry %q is not a regular file", path)
	}
	return templateBlob{path, fields[2], fields[0] == "100755"}, nil
}

func validTemplateEntryFields(fields []string) bool {
	return len(fields) == 3 && commitID.MatchString(fields[2])
}

func regularTemplateMode(mode, kind string) bool {
	return kind == "blob" && (mode == "100644" || mode == "100755")
}

func (c *Command) readTemplateBlobs(ctx context.Context, dir string, files []templateBlob) ([]appsrules.TemplateFile, error) {
	var ids strings.Builder
	for _, file := range files {
		ids.WriteString(file.id + "\n")
	}
	out, err := c.templateGit(ctx, dir, ids.String(), appsrules.MaxTemplateBytes+len(files)*64, "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	return decodeTemplateBlobs(out, files)
}

func decodeTemplateBlobs(out []byte, files []templateBlob) ([]appsrules.TemplateFile, error) {
	left := appsrules.MaxTemplateBytes
	source := make([]appsrules.TemplateFile, 0, len(files))
	for _, file := range files {
		header, body, _ := bytes.Cut(out, []byte{'\n'})
		size, ok := strings.CutPrefix(string(header), file.id+" blob ")
		n, err := strconv.Atoi(size)
		if !ok || err != nil || n < 0 || n >= len(body) || body[n] != '\n' {
			return nil, refuse("invalid_template_blob")
		}
		if n > left {
			return nil, refuse("template_byte_limit_exceeded")
		}
		left -= n
		source = append(source, appsrules.TemplateFile{Path: file.path, Data: body[:n:n], Executable: file.executable})
		out = body[n+1:]
	}
	if len(out) != 0 {
		return nil, refuse("invalid_template_blob")
	}
	return source, nil
}
