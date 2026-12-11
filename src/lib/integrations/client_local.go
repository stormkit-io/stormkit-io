package integrations

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"sync"
	"text/template"

	"github.com/stormkit-io/stormkit-io/src/lib/slog"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
	"github.com/stormkit-io/stormkit-io/src/lib/utils/file"
	"github.com/stormkit-io/stormkit-io/src/lib/utils/sys"
)

var processes *ProcessManager
var processesMux sync.Mutex

// Processes returns this server's process manager, which runs the servers of
// deployments with a start command. There is one per process, whichever
// storage client the deployment comes from, since they share the ports.
func Processes() *ProcessManager {
	processesMux.Lock()
	defer processesMux.Unlock()

	if processes == nil {
		processes = NewProcessManager()
	}

	return processes
}

// workDirInUse reports whether a server started from a start command runs
// from dir. It does not start a process manager when none exists yet.
func workDirInUse(dir string) bool {
	processesMux.Lock()
	pm := processes
	processesMux.Unlock()

	return pm != nil && pm.WorkDirInUse(dir)
}

var localMJS = template.Must(template.New("mjs").Parse(strings.Join(strings.Fields(`
	const log = (r) => r && console.log(JSON.stringify(r)) || process.exit(0);
	const err = (e) => console.log({ body: e && e.message ? e.message : e, status: 500 }) || process.exit(1);

	import("./{{ .fileName }}").then(m => {
		m.{{ .handlerName }}({{ .payload }}, {}, (e, r) => log(r))
			.then(log)
			.catch(err)
	}).catch(err)
`), " ")))

var localCJS = template.Must(template.New("cjs").Parse(strings.Join(strings.Fields(`
	require("./{{ .fileName }}").{{ .handlerName }}({{ .payload }}, {}, (e,r) => console.log(JSON.stringify(r)))
`), " ")))

// localDisk serves files and runs functions of deployments on this server's
// disk. Each storage client that keeps deployments on disk has its own, and
// with it its own file cache.
type localDisk struct {
	// files holds file contents in memory, so serving one costs a read per
	// file rather than a read per request. A deployment writes to its own
	// directory, so an entry never goes stale.
	files *fileCache
}

func newLocalDisk() *localDisk {
	return &localDisk{files: newFileCache().configure()}
}

// getFile returns the file named by names, joined with "/", below dir, or nil
// when there is none. A name with "." or ".." segments, or one that leads
// outside dir through a symlink, counts as missing: a deployment only serves
// its own files. Symlinks that stay inside dir are followed.
//
// Content already in memory is returned without touching the disk. Callers
// share the stored value and MUST NOT modify its content.
func (d *localDisk) getFile(dir string, names ...string) (*GetFileResult, error) {
	name := strings.Join(names, "/")

	if _, err := file.LiteralPath(name); err != nil {
		return nil, nil
	}

	// Keyed on the full path: it is unique, and it starts with the deployment
	// directory, so deleting a deployment drops its entries.
	key := dir + "/" + name

	if cached, ok := d.files.get(key); ok {
		return cached, nil
	}

	data, info, err := file.ReadFileLiteral(dir, name)

	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	if errors.Is(err, file.ErrUnsafePath) {
		slog.Infof("refusing to read %q below %q: %s", name, dir, err.Error())
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	result := &GetFileResult{
		ContentType: DetectContentType(name, data),
		Size:        info.Size(),
		Content:     data,
	}

	d.files.put(key, result)

	return result, nil
}

type invokeParams struct {
	args    InvokeArgs
	fnPath  string
	handler string
}

// invoke runs the handler exported by the file at fnPath once, with node.
func (d *localDisk) invoke(p invokeParams) (*InvokeResult, error) {
	requestPayload, err := json.Marshal(prepareInvokeRequest(p.args))

	if err != nil {
		return nil, err
	}

	var wr bytes.Buffer

	tmpl := localCJS

	if strings.HasSuffix(p.fnPath, ".mjs") {
		tmpl = localMJS
	}

	err = tmpl.Execute(&wr, map[string]string{
		"fileName":    path.Base(p.fnPath),
		"handlerName": p.handler,
		"payload":     string(requestPayload),
	})

	if err != nil {
		slog.Errorf("error while executing template: %v", err)
		return nil, err
	}

	vars := []string{}

	for k, v := range p.args.EnvVariables {
		vars = append(vars, fmt.Sprintf("%s=%s", k, v))
	}

	cmd := sys.Command(context.Background(), sys.CommandOpts{
		Name: "node",
		Args: []string{"-e", wr.String()},
		Env:  vars,
		Dir:  path.Dir(p.fnPath),
	})

	out, err := cmd.CombinedOutput()

	if err != nil {
		slog.Errorf("error while running local command: %v", err)
		return nil, err
	}

	if out == nil {
		return nil, nil
	}

	response := FunctionResponse{}

	if err := json.Unmarshal(out, &response); err != nil {
		return nil, err
	}

	body := utils.GetString(response.Buffer, response.Body)

	invokeResult := &InvokeResult{
		Logs:         response.Logs,
		Body:         []byte(body),
		Headers:      parseHeaders(response.Headers),
		StatusCode:   utils.GetInt(response.Status, response.StatusCode, http.StatusOK),
		ErrorMessage: response.ErrorMessage,
		ErrorStack:   response.ErrorStack,
	}

	// See if this is a base64 encoded string. Must stay StdEncoding: the
	// runtime emits standard base64, so the URL-safe helpers in lib/utils would
	// fail to decode any body containing '+' or '/' — and silently, since a
	// decode error here just leaves the body as-is.
	if decoded, err := base64.StdEncoding.DecodeString(body); err == nil {
		invokeResult.Body = decoded
	}

	return invokeResult, nil
}

// parseLocalFunction splits a function location on disk into the file and
// its handler: /dir/server.js:handler. A location without a handler names a
// folder.
func parseLocalFunction(location string) (string, string) {
	pieces := strings.Split(strings.TrimPrefix(location, "local:"), ":")

	if len(pieces) == 1 {
		return pieces[0] + "/.", ""
	}

	return pieces[0], pieces[1]
}
