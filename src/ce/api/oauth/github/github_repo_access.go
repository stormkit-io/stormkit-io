package github

import (
	"context"
	"errors"
	"net/http"
	"regexp"

	"github.com/google/go-github/v71/github"
	"github.com/stormkit-io/stormkit-io/src/ce/api/oauth"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
)

var (
	ownerPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	namePattern  = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
)

// ErrRepoNoAccess is returned when a user tries to connect a GitHub repository
// that their own GitHub account cannot read.
var ErrRepoNoAccess = errors.New("The repository does not exist, or your GitHub account has no access to it. Make sure your GitHub account is connected and can read the repository.")

// CanReadRepo reports whether the user can read the given repository with
// their own GitHub account. Public repositories are readable by everyone,
// including users who have not connected a GitHub account.
//
// Builds clone with the instance's GitHub App, which can read every repository
// it is installed on. This check is what ties a repository to the people who
// are allowed to see it. The repo is in "github/owner/name" format.
func CanReadRepo(ctx context.Context, userID types.ID, repo string) (bool, error) {
	owner, name := oauth.ParseRepo(repo)

	// The name ends up in API and clone URLs, so anything other than a plain
	// owner/name pair could make the two point at different repositories.
	if !ownerPattern.MatchString(owner) || !namePattern.MatchString(name) || name == "." || name == ".." {
		return false, nil
	}

	client, err := NewClient(userID)

	if errors.Is(err, oauth.ErrProviderNotConnected) {
		client, err = anonymousClient(), nil
	}

	if err != nil {
		return false, err
	}

	ghRepo, res, err := client.GetRepo(ctx, owner, name)

	// Being rate limited says nothing about access, and answering "no access"
	// would send the user looking for a permission problem that is not there.
	var rateLimitErr *github.RateLimitError
	var abuseErr *github.AbuseRateLimitError

	if errors.As(err, &rateLimitErr) || errors.As(err, &abuseErr) {
		return false, err
	}

	if res != nil {
		switch res.StatusCode {
		case http.StatusNotFound, http.StatusUnauthorized, http.StatusForbidden:
			return false, nil
		}
	}

	if err != nil {
		return false, err
	}

	if ghRepo == nil {
		return false, nil
	}

	return !ghRepo.GetPrivate() || ghRepo.GetPermissions()["pull"], nil
}

// anonymousClient returns a client without credentials. It can read public
// repositories only.
func anonymousClient() GithubClient {
	if DefaultGithubClient != nil {
		return DefaultGithubClient
	}

	return &githubClient{
		Client: github.NewClient(nil),
		user:   &oauth.User{ProviderName: ProviderName},
	}
}
