package deployhandlers

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/stormkit-io/stormkit-io/src/ce/api/app"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/buildconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/deploy"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/deployservice"
	"github.com/stormkit-io/stormkit-io/src/ce/api/oauth"
	"github.com/stormkit-io/stormkit-io/src/ce/runner"
	"github.com/stormkit-io/stormkit-io/src/lib/config"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
	"github.com/stormkit-io/stormkit-io/src/lib/utils/file"
	"gopkg.in/guregu/null.v3"
)

// handlerDeployStart starts the deployment process for the given app.
// This handler is triggered when the user submits a deploy request
// through the user interface.
func handlerDeployStart(req *app.RequestContext) *shttp.Response {
	if strings.Contains(req.Header.Get("content-type"), "multipart/form-data") {
		return deployZip(req)
	}

	var data = &deploy.RequestData{}
	var err error

	if err := req.Post(data); err != nil {
		return shttp.Error(err)
	}

	env, err := buildconf.NewStore().EnvironmentByID(req.Context(), req.EnvID)

	if err != nil {
		return shttp.Error(err)
	}

	if env == nil {
		return shttp.NotFound()
	}

	depl := deploy.New(req.App)
	depl.PopulateFromEnv(env)

	depl.Branch = utils.GetString(data.Branch, req.App.DefaultBranch())
	depl.ShouldPublish = data.Publish

	if err = deployservice.New().Deploy(req.Context(), req.App, depl); err != nil {
		if err == oauth.ErrRepoNotFound || err == oauth.ErrCredsInvalidPermissions {
			return &shttp.Response{
				Status: http.StatusNotFound,
				Data: map[string]string{
					"error": "Repository is not found or is inaccessible.",
				},
			}
		}

		if err == deployservice.ErrBuildMinutesExceeded {
			return &shttp.Response{
				Status: http.StatusPaymentRequired,
				Data: map[string]string{
					"error": "You have exceeded your build minutes limit. Please upgrade your plan to continue building your projects.",
				},
			}
		}

		return shttp.Error(err)
	}

	return &shttp.Response{
		Data:  depl,
		Error: err,
	}
}

// maxChunkSize caps a single chunk request. The dashboard sends 4 MB chunks.
const maxChunkSize = 10 << 20

func deployZip(req *app.RequestContext) *shttp.Response {
	if req.ContentLength > maxChunkSize+1<<20 {
		return shttp.BadRequest(map[string]any{
			"error": "A chunk can be maximum 10MB.",
		})
	}

	// Cap the body as it is read too, since Content-Length can be absent.
	req.Body = http.MaxBytesReader(nil, req.Body, maxChunkSize+1<<20)

	if err := req.ParseMultipartForm(maxChunkSize); err != nil {
		return shttp.BadRequest(map[string]any{
			"error": err.Error(),
		})
	}

	upload, res := newChunkedUpload(req)

	if res != nil {
		return res
	}

	go uploadSweeper.sweep()

	files := req.MultipartForm.File["files"]

	if len(files) != 1 {
		return shttp.BadRequest(map[string]any{
			"error": "Please upload only one zip file.",
		})
	}

	if err := upload.save(files[0]); err != nil {
		os.RemoveAll(upload.dir)
		return shttp.Error(err)
	}

	if !upload.isLast() {
		return &shttp.Response{
			Status: http.StatusOK,
			Data: map[string]any{
				"message": fmt.Sprintf("Chunk %d uploaded successfully", upload.index),
			},
		}
	}

	defer os.RemoveAll(upload.dir)

	if res := upload.assemble(); res != nil {
		return res
	}

	zipFilePath := path.Join(upload.dir, "sk-client.zip")
	unzipDir := path.Join(upload.dir, "app")

	if err := os.MkdirAll(unzipDir, os.ModePerm); err != nil {
		return shttp.Error(err, fmt.Sprintf("error while creating unzip dir: %s", err.Error()))
	}

	unzipOpts := file.UnzipOpts{
		ZipFile:    zipFilePath,
		ExtractDir: unzipDir,
		LowerCase:  false, // Keep original case for files to construct manifest with original names
	}

	if err := file.Unzip(unzipOpts); err != nil {
		return shttp.BadRequest(map[string]any{
			"error": "The uploaded file is either not a zip file, or it is corrupt.",
		})
	}

	if err := file.CheckSymlinks(unzipDir); errors.Is(err, file.ErrUnsafeSymlink) {
		return shttp.BadRequest(map[string]any{
			"error": "The uploaded archive contains a symlink that is absolute or points outside the archive.",
		})
	} else if err != nil {
		return shttp.Error(err)
	}

	env, err := buildconf.NewStore().EnvironmentByID(req.Context(), req.EnvID)

	if err != nil {
		return shttp.Error(err, fmt.Sprintf("error while fetching environment: %s, envId: %s", err.Error(), req.EnvID.String()))
	}

	redirectsFile, redirectsOK := file.JoinWithin(unzipDir, utils.GetString(env.Data.RedirectsFile, "redirects.json"))
	headersFile, headersOK := file.JoinWithin(unzipDir, utils.GetString(env.Data.HeadersFile, "_headers"))

	if !redirectsOK || !headersOK {
		return shttp.BadRequest(map[string]any{
			"error": "The redirects and headers files must be located inside the uploaded archive.",
		})
	}

	manifest := &deploy.BuildManifest{}
	manifest.Redirects, err = deploy.ParseRedirects([]string{
		redirectsFile,
		path.Join(unzipDir, "_redirects"), // Netlify-style
	})

	if err != nil {
		return shttp.BadRequest(map[string]any{
			"error": fmt.Sprintf("Cannot parse redirects file: %s", err.Error()),
		})
	}

	headers, err := deploy.ParseHeadersFile(headersFile)

	if err != nil {
		return shttp.BadRequest(map[string]any{
			"error": fmt.Sprintf("Cannot parse headers file: %s", utils.GetString(env.Data.HeadersFile, "_headers")),
		})
	}

	if env.Data.ServerCmd == "" {
		manifest.StaticFiles = deploy.PrepareStaticFiles([]string{unzipDir}, headers)
	}

	d := &deploy.Deployment{
		AppID:         req.App.ID,
		EnvID:         req.EnvID,
		Env:           env.Name,
		DisplayName:   req.App.DisplayName,
		BuildManifest: manifest,
		IsAutoDeploy:  false,
		ShouldPublish: req.FormValue("publish") == "true",
		Commit: deploy.CommitInfo{
			Author: null.StringFrom(req.User.Display()),
		},
	}

	store := deploy.NewStore()

	if err := store.InsertDeployment(req.Context(), d); err != nil {
		return shttp.Error(err, fmt.Sprintf("error while inserting deployment to store: %s, deploymentID: %s", err.Error(), d.ID.String()))
	}

	args := runner.UploadArgs{
		EnvVars:      env.Data.Vars,
		Runtime:      req.App.Runtime,
		DeploymentID: d.ID,
		AppID:        req.App.ID,
		EnvID:        req.EnvID,
	}

	if env.Data.ServerCmd != "" {
		args.ServerZip = zipFilePath
	} else {
		args.ClientZip = zipFilePath
	}

	result, err := runner.NewUploader(config.Get().Runner).Upload(args)

	if err != nil {
		return shttp.Error(err, fmt.Sprintf("error while uploading files: %s, deploymentID: %s", err.Error(), d.ID.String()))
	}

	d.IsImmutable = null.BoolFrom(true)
	d.ExitCode = null.IntFrom(0)

	if err := store.UpdateDeploymentResult(req.Context(), d, *result); err != nil {
		return shttp.Error(err, fmt.Sprintf("error while updating deployment result: %s, deploymentID: %s", err.Error(), d.ID.String()))
	}

	if d.ShouldPublish {
		if err := deploy.AutoPublishIfNecessary(req.Context(), d); err != nil {
			return shttp.Error(err, fmt.Sprintf("error while auto-publishing deployment: %s, deploymentID: %s", err.Error(), d.ID.String()))
		}
	}

	return &shttp.Response{
		Data:  d.JSON(true),
		Error: err,
	}
}

// chunkedUpload is one chunk request of a zip upload. The dashboard sends the
// chunks before the last in parallel and the last one once they are all saved,
// so only the request with the last chunk assembles and deploys the upload.
type chunkedUpload struct {
	// dir is derived from the environment and a hash of X-File-ID, never from
	// the header itself, so a client cannot point it elsewhere.
	dir   string
	index int
	total int
}

// newChunkedUpload validates the chunk headers. X-Total-Chunks and
// X-Chunk-Index default to a single chunk.
func newChunkedUpload(req *app.RequestContext) (*chunkedUpload, *shttp.Response) {
	fileID := req.Header.Get("X-File-ID")

	if fileID == "" {
		return nil, shttp.BadRequest(map[string]any{
			"error": "Missing X-File-ID header.",
		})
	}

	maxChunks := max(1, int(config.Get().MaxUploadBytes>>20))
	total, err := strconv.Atoi(utils.GetString(req.Header.Get("X-Total-Chunks"), "1"))

	if err != nil || total < 1 || total > maxChunks {
		return nil, shttp.BadRequest(map[string]any{
			"error": fmt.Sprintf("X-Total-Chunks must be between 1 and %d.", maxChunks),
		})
	}

	index, err := strconv.Atoi(utils.GetString(req.Header.Get("X-Chunk-Index"), "0"))

	if err != nil || index < 0 || index >= total {
		return nil, shttp.BadRequest(map[string]any{
			"error": "X-Chunk-Index must be between 0 and X-Total-Chunks - 1.",
		})
	}

	name := fmt.Sprintf("u-%s-%x", req.EnvID.String(), sha256.Sum256([]byte(fileID)))

	return &chunkedUpload{
		dir:   filepath.Join(os.TempDir(), name),
		index: index,
		total: total,
	}, nil
}

func (u *chunkedUpload) isLast() bool {
	return u.index == u.total-1
}

func (u *chunkedUpload) chunkPath(i int) string {
	return filepath.Join(u.dir, fmt.Sprintf("chunk-%d", i))
}

// save writes the uploaded chunk to the upload directory.
func (u *chunkedUpload) save(fh *multipart.FileHeader) error {
	if err := os.MkdirAll(u.dir, 0o700); err != nil {
		return err
	}

	src, err := fh.Open()

	if err != nil {
		return err
	}

	defer src.Close()

	dst, err := os.Create(u.chunkPath(u.index))

	if err != nil {
		return err
	}

	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

// assemble joins the chunks into sk-client.zip, refusing an upload with a
// missing chunk or one larger than STORMKIT_MAX_UPLOAD_MB.
func (u *chunkedUpload) assemble() *shttp.Response {
	limit := config.Get().MaxUploadBytes
	dst, err := os.Create(filepath.Join(u.dir, "sk-client.zip"))

	if err != nil {
		return shttp.Error(err)
	}

	defer dst.Close()

	written := int64(0)

	for i := range u.total {
		src, err := os.Open(u.chunkPath(i))

		if errors.Is(err, fs.ErrNotExist) {
			return shttp.BadRequest(map[string]any{
				"error": fmt.Sprintf("Chunk %d is missing. Send the last chunk after all others are uploaded.", i),
			})
		}

		if err != nil {
			return shttp.Error(err)
		}

		n, err := io.Copy(dst, io.LimitReader(src, limit-written+1))
		src.Close()

		if err != nil {
			return shttp.Error(err)
		}

		if written += n; written > limit {
			return shttp.BadRequest(map[string]any{
				"error": fmt.Sprintf("You can upload maximum %dMB.", limit>>20),
			})
		}
	}

	return nil
}

// uploadSweeper removes upload directories abandoned before their last chunk.
var uploadSweeper = &staleUploadSweeper{}

type staleUploadSweeper struct {
	mu      sync.Mutex
	lastRun time.Time
}

var uploadDirPattern = regexp.MustCompile(`^u-[0-9]+-[0-9a-f]{64}$`)

// sweep runs at most every 10 minutes and removes upload directories that
// have not received a chunk for an hour.
func (s *staleUploadSweeper) sweep() {
	s.mu.Lock()

	if time.Since(s.lastRun) < 10*time.Minute {
		s.mu.Unlock()
		return
	}

	s.lastRun = time.Now()
	s.mu.Unlock()

	entries, err := os.ReadDir(os.TempDir())

	if err != nil {
		return
	}

	for _, entry := range entries {
		if !entry.IsDir() || !uploadDirPattern.MatchString(entry.Name()) {
			continue
		}

		if info, err := entry.Info(); err == nil && time.Since(info.ModTime()) > time.Hour {
			os.RemoveAll(filepath.Join(os.TempDir(), entry.Name()))
		}
	}
}
