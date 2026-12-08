package gitlab

import (
	"github.com/stormkit-io/stormkit-io/src/ce/api/oauth"
)

// UserProfile returns information on the user.
func (g *Gitlab) UserProfile() (*oauth.User, error) {
	usr, _, err := g.Users.CurrentUser()

	if err != nil {
		return nil, err
	}

	g.user.AvatarURI = usr.AvatarURL
	g.user.DisplayName = usr.Username
	g.user.FullName = usr.Name

	// TODO: list all emails
	// GitLab can let a user sign in before confirming their email, so the
	// address counts as verified only once it has been confirmed.
	g.user.Emails = []oauth.Email{
		{Address: usr.Email, IsPrimary: true, IsVerified: usr.ConfirmedAt != nil},
	}

	return g.user, err
}
