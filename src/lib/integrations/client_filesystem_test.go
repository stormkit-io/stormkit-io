package integrations_test

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/stormkit-io/stormkit-io/src/lib/integrations"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/utils/file"
	"github.com/stormkit-io/stormkit-io/src/lib/utils/sys"
	"github.com/stormkit-io/stormkit-io/src/mocks"
	"github.com/stretchr/testify/suite"
)

type FilesysSuite struct {
	suite.Suite

	tmpdir   string
	mockExec *mocks.CommandInterface
}

func (s *FilesysSuite) BeforeTest(suiteName, _ string) {
	tmpDir, err := os.MkdirTemp("", "deployment-")

	s.NoError(err)

	s.tmpdir = tmpDir

	// Set up mock command for tests that use it
	s.mockExec = &mocks.CommandInterface{}
	sys.DefaultCommand = s.mockExec

	// Create test artifacts only for non-Upload tests
	clientDir := path.Join(tmpDir, "client")
	s.NoError(os.MkdirAll(clientDir, 0774))
	s.NoError(os.WriteFile(path.Join(clientDir, "index.html"), []byte("Hello world"), 0664))
	s.NoError(file.ZipV2(file.ZipArgs{Source: []string{clientDir}, ZipName: path.Join(tmpDir, "sk-client.zip")}))
	s.NoError(file.ZipV2(file.ZipArgs{Source: []string{clientDir}, ZipName: path.Join(tmpDir, "sk-server.zip")}))
	s.NoError(file.ZipV2(file.ZipArgs{Source: []string{clientDir}, ZipName: path.Join(tmpDir, "sk-api.zip")}))
	s.NoError(file.ZipV2(file.ZipArgs{Source: []string{clientDir}, ZipName: path.Join(tmpDir, "sk-migrations.zip")}))
}

func (s *FilesysSuite) AfterTest(_, _ string) {
	sys.DefaultCommand = nil

	if strings.Contains(s.tmpdir, os.TempDir()) {
		os.RemoveAll(s.tmpdir)
	}
}

func (s *FilesysSuite) Test_Upload() {
	client := integrations.Filesys()
	dist := path.Join(s.tmpdir, "dist")

	s.NoError(os.Mkdir(dist, 0774))

	clientZip := path.Join(s.tmpdir, "sk-client.zip")
	serverZip := path.Join(s.tmpdir, "sk-server.zip")
	apiZip := path.Join(s.tmpdir, "sk-api.zip")
	migrationsZip := path.Join(s.tmpdir, "sk-migrations.zip")

	zipConfigs := []struct {
		zipPath   string
		targetDir string
	}{
		{clientZip, "client"},
		{serverZip, "server"},
		{apiZip, "api"},
		// No need for migrations as it will be copied to target dir
	}

	for _, config := range zipConfigs {
		s.mockExec.On("SetOpts", sys.CommandOpts{
			Name:   "unzip",
			Args:   []string{"-o", config.zipPath, "-d", path.Join(dist, "deployment-50919", config.targetDir)},
			Stdout: io.Discard,
			Stderr: os.Stderr,
		}).Return(s.mockExec).Once()

		s.mockExec.On("Run").Return(nil).Once()
	}

	result, err := client.Upload(integrations.UploadArgs{
		DistDir:       dist,
		AppID:         232,
		EnvID:         591,
		DeploymentID:  50919,
		ClientZip:     clientZip,
		ServerZip:     serverZip,
		APIZip:        apiZip,
		MigrationsZip: migrationsZip,
		ServerHandler: "stormkit-server.js:handler",
		APIHandler:    "stormkit-api.mjs:handler",
	})

	s.NoError(err)
	s.Greater(result.API.BytesUploaded, int64(1))
	s.Greater(result.Server.BytesUploaded, int64(1))
	s.Greater(result.Client.BytesUploaded, int64(1))
	s.Greater(result.Migrations.BytesUploaded, int64(1))
	s.Equal(fmt.Sprintf("local:%s/deployment-50919/client", dist), result.Client.Location)
	s.Equal(fmt.Sprintf("local:%s/deployment-50919/migrations/sk-migrations.zip", dist), result.Migrations.Location)
	s.Equal(fmt.Sprintf("local:%s/deployment-50919/server/stormkit-server.js:handler", dist), result.Server.Location)
	s.Equal(fmt.Sprintf("local:%s/deployment-50919/api/stormkit-api.mjs:handler", dist), result.API.Location)

	s.mockExec.AssertExpectations(s.T())
}

func (s *FilesysSuite) Test_Upload_WithMissingZips() {
	client := integrations.Filesys()
	dist := path.Join(s.tmpdir, "dist")

	s.NoError(os.Mkdir(dist, 0774))

	clientZip := path.Join(s.tmpdir, "sk-client.zip")
	clientDir := path.Join(dist, "deployment-50920", "client")

	s.mockExec.On("SetOpts", sys.CommandOpts{
		Name:   "unzip",
		Args:   []string{"-o", clientZip, "-d", clientDir},
		Stdout: io.Discard,
		Stderr: os.Stderr,
	}).Return(s.mockExec).Once()

	s.mockExec.On("Run").Return(nil).Once()

	result, err := client.Upload(integrations.UploadArgs{
		DistDir:      dist,
		AppID:        232,
		EnvID:        591,
		DeploymentID: 50920,
		ClientZip:    clientZip,
	})

	s.NoError(err)
	s.Greater(result.Client.BytesUploaded, int64(1))
	s.Equal(int64(0), result.Server.BytesUploaded)
	s.Equal(int64(0), result.API.BytesUploaded)
	s.Equal(int64(0), result.Migrations.BytesUploaded)
	s.Equal("", result.Server.Location)
	s.Equal("", result.API.Location)
	s.Equal("", result.Migrations.Location)

	s.mockExec.AssertExpectations(s.T())
}

func (s *FilesysSuite) Test_DeleteArtifacts() {
	client := integrations.Filesys()

	s.DirExists(s.tmpdir)
	s.NoError(client.DeleteArtifacts(context.Background(), integrations.DeleteArtifactsArgs{APILocation: s.tmpdir}))
	s.NoDirExists(s.tmpdir)
}

func (s *FilesysSuite) Test_GetFile() {
	client := integrations.Filesys()
	filePath := path.Join(s.tmpdir, "client", "index.html")

	file, err := client.GetFile(integrations.GetFileArgs{
		Location: fmt.Sprintf("local:%s", filePath),
	})

	s.NoError(err)

	stat, err := os.Stat(filePath)

	s.NoError(err)
	s.Equal(file.Size, stat.Size())
	s.Equal("Hello world", string(file.Content))
	s.Equal("text/html; charset=utf-8", file.ContentType)
}

// Test_GetFile_RefusesEscaping verifies that a deployment only ever serves its
// own files: no ".." and no symlinks leading outside, while symlinks that stay
// inside keep working.
func (s *FilesysSuite) Test_GetFile_RefusesEscaping() {
	client := integrations.Filesys()
	clientDir := path.Join(s.tmpdir, "client")
	location := fmt.Sprintf("local:%s", clientDir)

	s.Require().NoError(os.WriteFile(path.Join(s.tmpdir, "secret.txt"), []byte("secret"), 0664))
	s.Require().NoError(os.Symlink("/etc/hosts", path.Join(clientDir, "hosts.txt")))
	s.Require().NoError(os.Symlink("index.html", path.Join(clientDir, "inside.html")))

	s.Require().NoError(os.Symlink("../secret.txt", path.Join(clientDir, "secret.txt")))

	for _, name := range []string{"/../secret.txt", "/./index.html", "/hosts.txt", "/secret.txt"} {
		result, err := client.GetFile(integrations.GetFileArgs{Location: location, FileName: name})

		s.NoError(err, name)
		s.Nil(result, name)
	}

	for _, name := range []string{"/index.html", "/inside.html"} {
		result, err := client.GetFile(integrations.GetFileArgs{Location: location, FileName: name})

		s.NoError(err, name)
		s.Require().NotNil(result, name)
		s.Equal("Hello world", string(result.Content), name)
	}
}

// Test_GetFile_ServesFromMemory proves the read happens once per file rather
// than once per request. Deleting the file between calls is the check: if the
// second call still answers, it never touched the disk.
func (s *FilesysSuite) Test_GetFile_ServesFromMemory() {
	s.T().Setenv("STORMKIT_FILE_CACHE_BYTES", "1048576")

	client := integrations.Filesys()
	filePath := path.Join(s.tmpdir, "client", "index.html")
	args := integrations.GetFileArgs{Location: fmt.Sprintf("local:%s", filePath)}

	first, err := client.GetFile(args)

	s.Require().NoError(err)
	s.Equal("Hello world", string(first.Content))

	s.Require().NoError(os.Remove(filePath))

	second, err := client.GetFile(args)

	s.Require().NoError(err, "a cached file must not need the one on disk")
	s.Equal("Hello world", string(second.Content))
	s.Same(first, second, "the same bytes are shared rather than re-allocated per request")
}

// Test_DeleteArtifacts_DropsCachedFiles makes sure deleting a deployment
// reclaims its share of the budget, and that nothing outlives the files it
// came from.
func (s *FilesysSuite) Test_DeleteArtifacts_DropsCachedFiles() {
	s.T().Setenv("STORMKIT_FILE_CACHE_BYTES", "1048576")

	client := integrations.Filesys()
	clientDir := path.Join(s.tmpdir, "client")
	filePath := path.Join(clientDir, "index.html")
	args := integrations.GetFileArgs{Location: fmt.Sprintf("local:%s", filePath)}

	_, err := client.GetFile(args)
	s.Require().NoError(err)

	s.Require().NoError(client.DeleteArtifacts(context.Background(), integrations.DeleteArtifactsArgs{
		StorageLocation: fmt.Sprintf("local:%s", filePath),
	}))

	// Same path, different content. A stale entry would answer with the old
	// bytes instead.
	s.Require().NoError(os.MkdirAll(clientDir, 0774))
	s.Require().NoError(os.WriteFile(filePath, []byte("Redeployed"), 0664))

	after, err := client.GetFile(args)

	s.Require().NoError(err)
	s.Equal("Redeployed", string(after.Content), "the cached copy must not outlive the deployment")
}

func (s *FilesysSuite) Test_Invoke() {
	client := integrations.Filesys()
	reqURL := &url.URL{}

	s.mockExec.On("SetOpts", sys.CommandOpts{
		Name: "node",
		Args: []string{"-e", `require("./index.js").my_handler({"method":"PUT","url":"","path":"","headers":{"host":""},"captureLogs":true}, {}, (e,r) => console.log(JSON.stringify(r)))`},
		Env:  []string{},
		Dir:  s.tmpdir,
	}).Return(s.mockExec).Once()

	response := `{ 
		"body": "hello world!", 
		"status": 200,
		"headers": { 
			"content-type": "text/html" 
		}
	}`

	s.mockExec.On("CombinedOutput").Return([]byte(response), nil).Once()

	result, err := client.Invoke(integrations.InvokeArgs{
		URL:         reqURL,
		ARN:         fmt.Sprintf("local:%s:my_handler", path.Join(s.tmpdir, "index.js")),
		Method:      shttp.MethodPut,
		CaptureLogs: true,
	})

	s.NoError(err)
	s.NotEmpty(result)
	s.Equal(200, result.StatusCode)
	s.Equal("hello world!", string(result.Body))
	s.Equal("text/html", result.Headers.Get("content-type"))
}

func (s *FilesysSuite) invokeWithRetry(client integrations.ClientInterface, args integrations.InvokeArgs) (*integrations.InvokeResult, error) {
	deadline := time.Now().Add(3 * time.Second)

	for time.Now().Before(deadline) {
		result, err := client.Invoke(args)

		if err != nil {
			return nil, err
		}

		if result.Headers.Get("Retry-After") == "" {
			return result, nil
		}

		time.Sleep(50 * time.Millisecond)
	}

	return nil, fmt.Errorf("service did not become ready within 3s")
}

func (s *FilesysSuite) Test_Invoke_WithServerCmd() {
	sys.DefaultCommand = nil

	s.NoError(os.WriteFile(path.Join(s.tmpdir, "index.js"), []byte(`
		const http = require('http');

		// Define the hostname and port
		const hostname = '127.0.0.1';
		const port = process.env.PORT;

		// Create the HTTP server
		const server = http.createServer((req, res) => {
			// Set the response HTTP header with HTTP status and Content type
			res.statusCode = 200;
			res.setHeader('Content-Type', 'text/plain');
			// Send the response body "Hello, World!"
			res.end('Hello, World!\n');
		});

		// Make the server listen on the specified port and hostname
		server.listen(port, hostname);
	`), 0664))

	client := integrations.Filesys()
	defer integrations.Processes().KillAll()

	reqURL := &url.URL{}
	fileName := path.Join(s.tmpdir, "index.js")

	result, err := s.invokeWithRetry(client, integrations.InvokeArgs{
		URL:          reqURL,
		ARN:          fmt.Sprintf("local:%s:my_handler", fileName),
		Method:       shttp.MethodGet,
		Command:      fmt.Sprintf("node %s", fileName),
		DeploymentID: 1,
		CaptureLogs:  true,
	})

	s.NoError(err)
	s.NotEmpty(result)
	s.Equal("Hello, World!\n", string(result.Body))
}

func TestFilesys(t *testing.T) {
	suite.Run(t, &FilesysSuite{})
}

func BenchmarkInvokeWithServerCommand(b *testing.B) {
	s := new(FilesysSuite)
	s.SetT(&testing.T{})
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		s.BeforeTest("Test_Invoke_WithServerCmd", "")
		b.StartTimer()
		s.Test_Invoke_WithServerCmd()
		b.StopTimer()
		s.AfterTest("Test_Invoke_WithServerCmd", "")
	}
}
