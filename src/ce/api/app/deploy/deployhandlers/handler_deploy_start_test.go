package deployhandlers_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"text/template"
	"time"

	"github.com/stormkit-io/stormkit-io/src/ce/api/app"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/buildconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/deploy"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/deployservice"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/redirects"
	"github.com/stormkit-io/stormkit-io/src/ce/runner"
	"github.com/stormkit-io/stormkit-io/src/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/stormkit-io/stormkit-io/src/ce/api/app/deploy/deployhandlers"
	"github.com/stormkit-io/stormkit-io/src/ce/api/user/usertest"
	"github.com/stormkit-io/stormkit-io/src/lib/config"
	"github.com/stormkit-io/stormkit-io/src/lib/database/databasetest"
	"github.com/stormkit-io/stormkit-io/src/lib/factory"
	"github.com/stormkit-io/stormkit-io/src/lib/integrations"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp/shttptest"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
)

type DeployStartTestSuite struct {
	suite.Suite
	*factory.Factory

	conn         databasetest.TestDB
	mockDeployer *mocks.Deployer
	mockUploader mocks.RunnerUploaderInterface
}

func (s *DeployStartTestSuite) BeforeTest(suiteName, _ string) {
	s.conn = databasetest.InitTx(suiteName)
	s.Factory = factory.New(s.conn)
	s.mockDeployer = &mocks.Deployer{}
	s.mockUploader = mocks.RunnerUploaderInterface{}
	s.mockDeployer.On("Deploy", mock.Anything, mock.Anything, mock.Anything).Return(nil)
	runner.DefaultUploader = &s.mockUploader
	deployservice.MockDeployer = s.mockDeployer
}

func (s *DeployStartTestSuite) AfterTest(_, _ string) {
	s.conn.CloseTx()
	runner.DefaultUploader = nil
	deployservice.MockDeployer = nil
}

func (s *DeployStartTestSuite) createZipWithFiles() []byte {
	// Create a buffer to hold the zip content
	var buf bytes.Buffer

	// Create a new zip writer
	zipWriter := zip.NewWriter(&buf)

	files := map[string][]byte{
		"index.html":     []byte("Hello World"),
		"style.css":      []byte("body { background: #000; }"),
		"script.js":      []byte("console.log('Hello World');"),
		"redirects.json": []byte(`[{ "from": "stormkit.io", "to": "www.stormkit.io" }]`),
	}

	for fileName, fileContent := range files {
		zf, err := zipWriter.Create(fileName)
		s.NoError(err)
		_, err = zf.Write(fileContent)
		s.NoError(err)
	}

	// Close the zip writer to finalize the zip content
	s.NoError(zipWriter.Close())

	// Return the zip content as a byte slice
	return buf.Bytes()
}

func (s *DeployStartTestSuite) Test_Success_Github() {
	usr := s.MockUser()
	appl := s.MockApp(usr)
	env := s.MockEnv(appl, map[string]any{
		"AutoPublish": true,
	})

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy",
		map[string]any{
			"appId":   appl.ID.String(),
			"envId":   env.ID.String(),
			"branch":  "master",
			"publish": false,
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	d := &deploy.Deployment{}
	s.Nil(json.Unmarshal([]byte(response.String()), d))
	s.Equal(response.Code, http.StatusOK)
	s.Equal(env.ID, d.EnvID)
	s.Equal(d.Branch, "master")

	s.mockDeployer.AssertCalled(s.T(), "Deploy",
		mock.Anything, mock.MatchedBy(func(_app *app.App) bool {
			return s.Equal(appl.ID, _app.ID)
		}),
		mock.MatchedBy(func(_depl *deploy.Deployment) bool {
			return s.Equal(_depl.CheckoutRepo, "github/svedova/react-minimal") &&
				s.False(_depl.ShouldPublish)
		}),
	)
}

func (s *DeployStartTestSuite) Test_Success_Bitbucket() {
	usr := s.MockUser()
	appl := s.MockApp(usr, map[string]any{
		"Repo": "bitbucket/stormkit-io/app-stormkit-io",
	})

	env := s.MockEnv(appl, map[string]any{
		"AutoPublish": true,
	})

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy",
		map[string]any{
			"appId":   appl.ID.String(),
			"envId":   env.ID.String(),
			"branch":  "main",
			"publish": true,
		},
		map[string]string{
			"Authorization": usertest.Authorization(usr.ID),
		},
	)

	d := &deploy.Deployment{}
	s.Nil(json.Unmarshal([]byte(response.String()), d))
	s.Equal(response.Code, http.StatusOK)
	s.Equal(env.ID, d.EnvID)
	s.Equal("main", d.Branch)

	s.mockDeployer.AssertCalled(s.T(), "Deploy",
		mock.Anything, mock.MatchedBy(func(_app *app.App) bool {
			return s.Equal(appl.ID, _app.ID)
		}),
		mock.MatchedBy(func(_depl *deploy.Deployment) bool {
			return s.Equal(_depl.CheckoutRepo, "bitbucket/stormkit-io/app-stormkit-io") &&
				s.True(_depl.ShouldPublish) &&
				s.Equal("main", _depl.Branch) &&
				s.Equal("npm run build", _depl.BuildConfig.BuildCmd) &&
				s.Equal("build", _depl.BuildConfig.DistFolder) &&
				s.Equal(map[string]string{
					"NODE_ENV": "production",
				}, _depl.BuildConfig.Vars)
		}),
	)
}

func (s *DeployStartTestSuite) Test_Zip() {
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)

	existingDeployment := s.MockDeployment(env)

	s.mockUploader.On("Upload", mock.Anything).Return(&integrations.UploadResult{
		Client: integrations.UploadOverview{
			BytesUploaded: 2042,
			FilesUploaded: 1,
			Location:      "local:/my/path/sk-client.zip",
		},
	}, nil)

	requestBody, contentType, err := shttptest.MultipartForm(map[string][]byte{
		"appId": []byte(app.ID.String()),
		"envId": []byte(env.ID.String()),
	}, map[string][]shttptest.UploadFile{
		"files": {
			{Name: "my.zip", Data: string(s.createZipWithFiles())},
		},
	})

	s.NoError(err)

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy",
		requestBody,
		map[string]string{
			"Content-Type":  contentType,
			"Authorization": usertest.Authorization(usr.ID),
			"X-File-ID":     "my-zip",
		},
	)

	did := existingDeployment.ID + 1
	myDeployment, err := deploy.NewStore().DeploymentByID(context.Background(), did)

	s.NoError(err)
	s.NotNil(myDeployment)

	tmpl := template.Must(template.New("batchInsert").Parse(`{
	  "id": "{{ .id }}",
	  "appId": "{{ .appId }}",
	  "envId": "{{ .envId}}",
	  "envName": "production",
	  "duration": {{ .duration }},
	  "apiPathPrefix": "",
	  "uploadResult": {
	  	"clientBytes": 2042,
		"serverlessBytes": 0,
		"serverBytes": 0
	  },
	  "displayName": "{{ .displayName }}",
	  "error": "",
	  "repo": "",
	  "snapshot": null,
	  "stoppedManually": false,
	  "isAutoDeploy": false,
	  "isAutoPublish": false,
	  "isPriority": false,
	  "published": false,
	  "isWarmingUp": false,
	  "previewUrl": "http://{{ .displayName }}--{{ .id }}.stormkit:8888",
	  "detailsUrl": "/apps/{{ .appId }}/environments/{{ .envId }}/deployments/{{ .id }}",
	  "statusChecksPassed": null,
	  "statusChecks": [],
	  "createdAt": "{{ .createdAt }}",
	  "stoppedAt": "{{ .stoppedAt }}",
	  "status": "success",
	  "commit": {
		"author": "David Lorenzo",
		"message": null,
		"sha": null
	  },
	  "branch": "",
	  "logs": [
		{ "duration": 0, "message": "\nSuccessfully deployed client side.\nTotal bytes uploaded: 2.0kB\n\n", "payload": null, "status": true, "title": "deploy" } 
	  ]
	}`))

	var wr bytes.Buffer
	s.NoError(tmpl.Execute(&wr, map[string]any{
		"id":          myDeployment.ID,
		"appId":       app.ID,
		"envId":       env.ID,
		"displayName": app.DisplayName,
		"duration":    myDeployment.StoppedAt.Unix() - myDeployment.CreatedAt.Unix(),
		"createdAt":   myDeployment.CreatedAt.UnixStr(),
		"stoppedAt":   myDeployment.StoppedAt.UnixStr(),
	}))

	s.Equal(http.StatusOK, response.Code)
	s.JSONEq(wr.String(), response.String())
	s.Equal(myDeployment.BuildManifest.Redirects, []redirects.Redirect{{From: "stormkit.io", To: "www.stormkit.io"}})

	// Should not auto publish
	depls, err := deploy.NewStore().MyDeployments(context.Background(), &deploy.DeploymentsQueryFilters{
		EnvID:     env.ID,
		Published: utils.Ptr(true),
	})

	s.NoError(err)
	s.Len(depls, 0)
}

func (s *DeployStartTestSuite) Test_Zip_AutoPublish() {
	usr := s.MockUser()
	app := s.MockApp(usr)
	env := s.MockEnv(app)

	s.mockUploader.On("Upload", mock.Anything).Return(&integrations.UploadResult{
		Client: integrations.UploadOverview{
			BytesUploaded: 2042,
			FilesUploaded: 1,
			Location:      "local:/my/path/sk-client.zip",
		},
	}, nil)

	requestBody, contentType, err := shttptest.MultipartForm(map[string][]byte{
		"appId":   []byte(app.ID.String()),
		"envId":   []byte(env.ID.String()),
		"publish": []byte("true"),
	}, map[string][]shttptest.UploadFile{
		"files": {
			{Name: "my.zip", Data: string(s.createZipWithFiles())},
		},
	})

	s.NoError(err)

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy",
		requestBody,
		map[string]string{
			"Content-Type":  contentType,
			"Authorization": usertest.Authorization(usr.ID),
			"X-File-ID":     "my-zip-2",
		},
	)

	// Auto-publish warms the deployment up before traffic moves to it, so the
	// environment is pointed at it after this request has already returned.
	var depls []*deploy.Deployment

	for range 100 {
		published, err := deploy.NewStore().MyDeployments(context.Background(), &deploy.DeploymentsQueryFilters{
			EnvID:     env.ID,
			Published: utils.Ptr(true),
		})

		s.NoError(err)

		if len(published) > 0 {
			depls = published
			break
		}

		time.Sleep(50 * time.Millisecond)
	}

	s.Len(depls, 1)

	s.Equal(http.StatusOK, response.Code)
}

// postZip uploads zipData as a zip deployment for env.
func (s *DeployStartTestSuite) postZip(usr *factory.MockUser, env *factory.MockEnv, zipData []byte) shttptest.Response {
	return s.postZipWith(usr, env, zipData, nil)
}

// postZipWith uploads zipData like postZip, with extra or replaced headers.
func (s *DeployStartTestSuite) postZipWith(usr *factory.MockUser, env *factory.MockEnv, zipData []byte, extra map[string]string) shttptest.Response {
	requestBody, contentType, err := shttptest.MultipartForm(map[string][]byte{
		"appId": []byte(env.AppID.String()),
		"envId": []byte(env.ID.String()),
	}, map[string][]shttptest.UploadFile{
		"files": {
			{Name: "my.zip", Data: string(zipData)},
		},
	})

	s.Require().NoError(err)

	headers := map[string]string{
		"Content-Type":  contentType,
		"Authorization": usertest.Authorization(usr.ID),
		"X-File-ID":     "my-zip",
	}

	for k, v := range extra {
		headers[k] = v
	}

	return shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy",
		requestBody,
		headers,
	)
}

// zipWithSymlink returns a zip with an index.html and a symlink name -> target.
func (s *DeployStartTestSuite) zipWithSymlink(name, target string) []byte {
	var buf bytes.Buffer

	zw := zip.NewWriter(&buf)
	w, err := zw.Create("index.html")
	s.Require().NoError(err)

	_, err = w.Write([]byte("Hello World"))
	s.Require().NoError(err)

	header := &zip.FileHeader{Name: name, Method: zip.Store}
	header.SetMode(os.ModeSymlink | 0o777)

	w, err = zw.CreateHeader(header)
	s.Require().NoError(err)

	_, err = w.Write([]byte(target))
	s.Require().NoError(err)
	s.Require().NoError(zw.Close())

	return buf.Bytes()
}

// Test_Zip_FileIDCannotLeaveTempDir verifies that an X-File-ID with ".."
// segments does not make the upload write into, or delete, a directory
// outside its own upload directory.
func (s *DeployStartTestSuite) Test_Zip_FileIDCannotLeaveTempDir() {
	usr := s.MockUser()
	env := s.MockEnv(s.MockApp(usr))

	victim, err := os.MkdirTemp("", "sk-victim-")
	s.Require().NoError(err)
	defer os.RemoveAll(victim)

	s.Require().NoError(os.WriteFile(filepath.Join(victim, "keep"), []byte("keep"), 0o600))

	fileID := "x/../" + filepath.Base(victim)

	response := s.postZipWith(usr, env, []byte("chunk"), map[string]string{
		"X-File-ID":      fileID,
		"X-Total-Chunks": "2",
		"X-Chunk-Index":  "0",
	})
	s.Equal(http.StatusOK, response.Code)
	s.NoFileExists(filepath.Join(victim, "chunk-0"))

	// A complete upload that is not a zip is refused, and its upload
	// directory removed: that must not be the victim directory.
	response = s.postZipWith(usr, env, []byte("not a zip"), map[string]string{
		"X-File-ID":      fileID,
		"X-Total-Chunks": "1",
		"X-Chunk-Index":  "0",
	})
	s.Equal(http.StatusBadRequest, response.Code)
	s.FileExists(filepath.Join(victim, "keep"))
}

// Test_Zip_UnsafeSymlink verifies that an archive with a symlink that is
// absolute or points outside it is refused before anything reads through it.
func (s *DeployStartTestSuite) Test_Zip_UnsafeSymlink() {
	usr := s.MockUser()
	env := s.MockEnv(s.MockApp(usr))

	for name, target := range map[string]string{
		"_headers":   "/etc/passwd",
		"z.bin":      "/dev/zero",
		"_redirects": "../../../../etc/hosts",
	} {
		response := s.postZip(usr, env, s.zipWithSymlink(name, target))

		// Some unzip builds (macOS) refuse such links themselves; Linux
		// extracts them and the symlink check refuses the archive.
		s.Equal(http.StatusBadRequest, response.Code, name)
	}

	s.mockUploader.AssertNotCalled(s.T(), "Upload", mock.Anything)
}

// uploadDir returns the upload directory of fileID for env.
func (s *DeployStartTestSuite) uploadDir(env *factory.MockEnv, fileID string) string {
	return filepath.Join(os.TempDir(), fmt.Sprintf("u-%s-%x", env.ID.String(), sha256.Sum256([]byte(fileID))))
}

// Test_Zip_RejectedChunkLeavesNoDirectory verifies that a chunk refused for
// its headers does not create an upload directory.
func (s *DeployStartTestSuite) Test_Zip_RejectedChunkLeavesNoDirectory() {
	usr := s.MockUser()
	env := s.MockEnv(s.MockApp(usr))

	response := s.postZipWith(usr, env, []byte("chunk"), map[string]string{
		"X-File-ID":      "rejected",
		"X-Total-Chunks": "2",
		"X-Chunk-Index":  "5",
	})

	s.Equal(http.StatusBadRequest, response.Code)
	s.NoDirExists(s.uploadDir(env, "rejected"))
}

// Test_Zip_FailedUploadRemovesDirectory verifies that a complete upload that
// cannot be deployed removes its upload directory.
func (s *DeployStartTestSuite) Test_Zip_FailedUploadRemovesDirectory() {
	usr := s.MockUser()
	env := s.MockEnv(s.MockApp(usr))

	response := s.postZipWith(usr, env, []byte("not a zip"), map[string]string{
		"X-File-ID":      "failed",
		"X-Total-Chunks": "1",
		"X-Chunk-Index":  "0",
	})

	s.Equal(http.StatusBadRequest, response.Code)
	s.NoDirExists(s.uploadDir(env, "failed"))
}

// Test_Zip_MultipleChunks verifies that a zip sent in several chunks is
// assembled and deployed when the last chunk arrives.
func (s *DeployStartTestSuite) Test_Zip_MultipleChunks() {
	usr := s.MockUser()
	env := s.MockEnv(s.MockApp(usr))
	zipData := s.createZipWithFiles()
	half := len(zipData) / 2

	s.mockUploader.On("Upload", mock.Anything).Return(&integrations.UploadResult{}, nil).Once()

	response := s.postZipWith(usr, env, zipData[:half], map[string]string{
		"X-File-ID":      "chunks",
		"X-Total-Chunks": "2",
		"X-Chunk-Index":  "0",
	})

	s.Equal(http.StatusOK, response.Code)
	s.Equal("Chunk 0 uploaded successfully", response.Map()["message"])

	response = s.postZipWith(usr, env, zipData[half:], map[string]string{
		"X-File-ID":      "chunks",
		"X-Total-Chunks": "2",
		"X-Chunk-Index":  "1",
	})

	s.Equal(http.StatusOK, response.Code)
	s.NotEmpty(response.Map()["id"])
	s.NoDirExists(s.uploadDir(env, "chunks"))
	s.mockUploader.AssertNumberOfCalls(s.T(), "Upload", 1)
}

// Test_Zip_MissingChunk verifies that a last chunk sent before the others is
// refused instead of deploying a partial zip.
func (s *DeployStartTestSuite) Test_Zip_MissingChunk() {
	usr := s.MockUser()
	env := s.MockEnv(s.MockApp(usr))

	response := s.postZipWith(usr, env, []byte("chunk"), map[string]string{
		"X-File-ID":      "missing",
		"X-Total-Chunks": "2",
		"X-Chunk-Index":  "1",
	})

	s.Equal(http.StatusBadRequest, response.Code)
	s.Equal("Chunk 0 is missing. Send the last chunk after all others are uploaded.", response.Map()["error"])
	s.NoDirExists(s.uploadDir(env, "missing"))
	s.mockUploader.AssertNotCalled(s.T(), "Upload", mock.Anything)
}

// Test_Zip_ChunkTooLarge verifies that a chunk over 10 MB is refused before
// it is written to disk.
func (s *DeployStartTestSuite) Test_Zip_ChunkTooLarge() {
	usr := s.MockUser()
	env := s.MockEnv(s.MockApp(usr))

	response := s.postZipWith(usr, env, bytes.Repeat([]byte("x"), 11<<20), map[string]string{
		"X-File-ID": "huge",
	})

	s.Equal(http.StatusBadRequest, response.Code)
	s.NoDirExists(s.uploadDir(env, "huge"))
}

// Test_SweepStaleUploads verifies that abandoned upload directories are
// removed, and that recent ones and other temp directories are kept.
func (s *DeployStartTestSuite) Test_SweepStaleUploads() {
	env := s.MockEnv(s.MockApp(s.MockUser()))
	stale := s.uploadDir(env, "stale")
	recent := s.uploadDir(env, "recent")

	other, err := os.MkdirTemp("", "u-other-")
	s.Require().NoError(err)
	defer os.RemoveAll(other)
	defer os.RemoveAll(recent)

	s.Require().NoError(os.MkdirAll(stale, 0o755))
	s.Require().NoError(os.MkdirAll(recent, 0o755))

	old := time.Now().Add(-2 * time.Hour)
	s.Require().NoError(os.Chtimes(stale, old, old))
	s.Require().NoError(os.Chtimes(other, old, old))

	deployhandlers.SweepStaleUploads()

	s.NoDirExists(stale)
	s.DirExists(recent)
	s.DirExists(other)
}

// Test_Zip_TotalChunksCapped verifies that X-Total-Chunks is capped at the
// upload limit in megabytes.
func (s *DeployStartTestSuite) Test_Zip_TotalChunksCapped() {
	usr := s.MockUser()
	env := s.MockEnv(s.MockApp(usr))

	for _, total := range []string{"251", "9223372036854775807"} {
		response := s.postZipWith(usr, env, []byte("chunk"), map[string]string{
			"X-Total-Chunks": total,
			"X-Chunk-Index":  "0",
		})

		s.Equal(http.StatusBadRequest, response.Code, total)
	}
}

// Test_Zip_UploadSizeCapped verifies that an upload larger than
// STORMKIT_MAX_UPLOAD_MB is refused and its directory removed.
func (s *DeployStartTestSuite) Test_Zip_UploadSizeCapped() {
	original := config.Get().MaxUploadBytes
	config.Get().MaxUploadBytes = 1 << 20
	defer func() { config.Get().MaxUploadBytes = original }()

	usr := s.MockUser()
	env := s.MockEnv(s.MockApp(usr))

	response := s.postZipWith(usr, env, bytes.Repeat([]byte("x"), 1<<20+1), map[string]string{
		"X-File-ID":      "too-big",
		"X-Total-Chunks": "1",
		"X-Chunk-Index":  "0",
	})

	s.Equal(http.StatusBadRequest, response.Code)
	s.Equal("You can upload maximum 1MB.", response.Map()["error"])
	s.NoDirExists(s.uploadDir(env, "too-big"))
}

func (s *DeployStartTestSuite) Test_Zip_ChunkIndexOutOfRange() {
	usr := s.MockUser()
	env := s.MockEnv(s.MockApp(usr))

	for _, index := range []string{"-1", "2"} {
		response := s.postZipWith(usr, env, []byte("chunk"), map[string]string{
			"X-Total-Chunks": "2",
			"X-Chunk-Index":  index,
		})

		s.Equal(http.StatusBadRequest, response.Code, index)
	}
}

// Test_Zip_FileOutsideArchive verifies that a redirects or headers file
// configured to point outside the uploaded archive is refused, not read.
func (s *DeployStartTestSuite) Test_Zip_FileOutsideArchive() {
	usr := s.MockUser()
	app := s.MockApp(usr)

	for _, conf := range []*buildconf.BuildConf{
		{RedirectsFile: "/../../../../../../etc/hosts"},
		{HeadersFile: "../../../../../../etc/hosts"},
	} {
		env := s.MockEnv(app, map[string]any{"Name": utils.RandomToken(8), "Data": conf})
		response := s.postZip(usr, env, s.createZipWithFiles())

		s.Equal(http.StatusBadRequest, response.Code)
		s.Equal("The redirects and headers files must be located inside the uploaded archive.", response.Map()["error"])
	}

	s.mockUploader.AssertNotCalled(s.T(), "Upload", mock.Anything)
}

func (s *DeployStartTestSuite) Test_BadRequest() {
	app := s.GetApp()

	response := shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(deployhandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/deploy",
		map[string]any{
			"appId": app.ID.String(),
		},
		map[string]string{
			"Authorization": usertest.Authorization(1),
		},
	)

	s.Equal(http.StatusNotFound, response.Code)
}

func TestHandlerDeployStart(t *testing.T) {
	suite.Run(t, &DeployStartTestSuite{})
}
