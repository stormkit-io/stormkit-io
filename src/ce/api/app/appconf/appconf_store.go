package appconf

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"mime"
	"path"
	"strings"
	"text/template"

	"context"

	"github.com/dlclark/regexp2"
	"github.com/stormkit-io/stormkit-io/src/ce/api/admin"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/authwall"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/buildconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/deploy"
	"github.com/stormkit-io/stormkit-io/src/lib/config"

	"github.com/stormkit-io/stormkit-io/src/lib/database"
	"github.com/stormkit-io/stormkit-io/src/lib/slog"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
)

type statement struct {
	selectDisplayNameByEnvID string
	selectOwnsDomain         string
	selectResetCacheArgs     string
	selectConfigs            string
}

var stmt = &statement{
	selectOwnsDomain: `
		SELECT
			COUNT(*)
		FROM
			domains
		WHERE
			env_id = $1 AND
			domain_verified IS TRUE AND
			LOWER(domain_name) = LOWER($2);
	`,

	selectDisplayNameByEnvID: `
		SELECT
			a.display_name,
			e.env_name
		FROM
			apps a
		INNER JOIN
			apps_build_conf e ON a.app_id = e.app_id
		WHERE
			e.env_id = $1;
	`,

	selectResetCacheArgs: `
		SELECT
			COALESCE(d.domain_name, ''), a.display_name
		FROM apps_build_conf e
			LEFT JOIN domains d ON e.env_id = d.env_id AND d.domain_verified IS TRUE
			LEFT JOIN apps a ON a.app_id = e.app_id
		WHERE
			e.env_id = $1 AND
			a.display_name IS NOT NULL;
	`,

	selectConfigs: `
		WITH deployment AS (
			SELECT
				d.deployment_id,
				d.env_id,
				d.app_id,
				coalesce(d.upload_result->>'serverLocation', '')   	 as fn_loc,
				coalesce(d.upload_result->>'clientLocation', '')     as st_loc,
				coalesce(d.upload_result->>'serverlessLocation', '') as api_loc,
				coalesce(d.api_path_prefix, '/api')    	 			 as api_path_prefix,
				d.build_manifest 						 			 as manifest,
				d.config_snapshot							 		 as build_conf_snapshot,
				e.env_name,
				e.updated_at							 			 as env_updated,
				e.build_conf							 			 as build_conf,
				e.auth_wall_conf						 			 as auth_wall_conf,
				e.auth_conf											 as auth_conf,
				(dp.deployment_id IS NOT NULL)			 			 as is_published,
				a.display_name,
				coalesce(u.metadata->>'package', 'free') 			 as subscription_tier,
				u.user_id							 	 			 as billing_user_id,
				{{ if cloud }}
				coalesce(cm.machine_address, '')					 as compute_address,
				coalesce(cm.machine_secret, '')						 as compute_secret,
				{{ else }}
				'' as compute_address, '' as compute_secret,
				{{ end }}
				{{ or .columns "'' as cert_value, '' as cert_key, 0 as domain_id, false as analytics_excluded" }}
			FROM
				deployments d
			INNER JOIN
				apps_build_conf e ON d.env_id = e.env_id
			INNER JOIN
				apps a ON a.app_id = d.app_id
			INNER JOIN
				teams t ON t.team_id = a.team_id
			INNER JOIN
				users u ON u.user_id = t.user_id
			{{ if cloud }}
			LEFT JOIN
				app_compute ac ON ac.app_id = a.app_id
			LEFT JOIN
				compute_machines cm ON cm.machine_id = ac.machine_id AND cm.user_id = t.user_id
			{{ end }}
			LEFT JOIN
				deployments_published dp ON d.deployment_id = dp.deployment_id
			{{ .join }}
			WHERE
				d.deleted_at IS NULL AND
				e.deleted_at IS NULL AND
				a.deleted_at IS NULL AND
				{{ .where }}
		),
		snippets AS (
			SELECT
				json_agg(
					distinct jsonb_build_object(
						'content', s.snippet_content,
						'location', s.snippet_location,
						'prepend', s.should_prepend,
						'rules', s.snippet_rules,
						'interpolate', s.snippet_interpolate
					)
				) as json_data
			FROM snippets s
			WHERE
				s.snippet_id IS NOT NULL AND
				s.is_enabled IS TRUE AND
				s.env_id = (SELECT env_id FROM deployment LIMIT 1) AND
				(
					s.snippet_rules IS NULL OR 
					s.snippet_rules->'hosts' = '[]' OR
					s.snippet_rules->'hosts' IS NULL OR
					s.snippet_rules->'hosts' ? $1
				)
		)
		SELECT
			d.app_id, d.deployment_id, d.env_id,
			d.fn_loc, d.st_loc, d.api_loc, d.api_path_prefix,
			d.manifest, d.build_conf_snapshot, d.env_updated, d.build_conf, d.is_published,
			coalesce(d.cert_value, '') as cert_value,
			coalesce(d.cert_key, '') as cert_key,
			d.domain_id, d.analytics_excluded, d.auth_wall_conf, d.auth_conf,
			(SELECT json_data FROM snippets) as snippets,
			d.display_name, d.env_name, d.subscription_tier, d.billing_user_id,
			d.compute_address, d.compute_secret
		FROM deployment d
	`,
}

// Store is the store to handle appconf logic
type Store struct {
	*database.Store
	selectConfigs *template.Template
}

// NewStore returns a store instance.
func NewStore() *Store {
	return &Store{
		Store: database.NewStore(),
		selectConfigs: template.Must(template.New("query").Funcs(template.FuncMap{
			// Compute machines exist only on Stormkit Cloud.
			"cloud": config.IsStormkitCloud,
		}).Parse(stmt.selectConfigs)),
	}
}

type ConfigFilters struct {
	EnvName      string
	HostName     string
	DisplayName  string
	DeploymentID types.ID
}

func (s *Store) queryWithDeploymentID(filters ConfigFilters) (string, []any, error) {
	var wr bytes.Buffer

	err := s.selectConfigs.Execute(&wr, map[string]any{
		"where": "d.deployment_id = $2 AND a.display_name = $3",
		"join":  "",
	})

	return wr.String(), []any{"*.dev", filters.DeploymentID, filters.DisplayName}, err
}

func (s *Store) queryWithDomainName(filters ConfigFilters) (string, []any, error) {
	var wr bytes.Buffer

	err := s.selectConfigs.Execute(&wr, map[string]any{
		"join":    "INNER JOIN domains dm ON dm.env_id = dp.env_id",
		"where":   "dm.domain_name = $1 AND dm.domain_verified IS TRUE AND dp.deployment_id IS NOT NULL",
		"columns": "dm.custom_cert_value as cert_value, dm.custom_cert_key as cert_key, dm.domain_id, dm.analytics_excluded",
	})

	return wr.String(), []any{strings.ToLower(filters.HostName)}, err
}

func (s *Store) queryWithEnvNameAndDisplayName(filters ConfigFilters) (string, []any, error) {
	var wr bytes.Buffer

	err := s.selectConfigs.Execute(&wr, map[string]any{
		"join": "",
		// Custom domains are resolved by the domain query before this one runs,
		// so this only has to cover managed subdomains.
		"where": "dp.deployment_id IS NOT NULL AND e.env_name = $2 AND LOWER(a.display_name) = LOWER($3)",
	})

	return wr.String(), []any{"*.dev", filters.EnvName, filters.DisplayName}, err
}

// BelongsToEnv checks if the given parsed host belongs to the environment.
func (s *Store) BelongsToEnv(ctx context.Context, envID types.ID, host *RequestContext) (bool, error) {
	if host.DisplayName != "" {
		var displayName, envName string

		row, err := s.QueryRow(ctx, stmt.selectDisplayNameByEnvID, envID)

		if err != nil {
			return false, err
		}

		err = row.Scan(&displayName, &envName)

		if err != nil {
			return false, err
		}

		if host.EnvName != "" && !strings.EqualFold(envName, host.EnvName) {
			return false, nil
		}

		return strings.EqualFold(displayName, host.DisplayName), nil
	}

	if host.DomainName != "" {
		var count int

		row, err := s.QueryRow(ctx, stmt.selectOwnsDomain, envID, host.DomainName)

		if err != nil {
			return false, err
		}

		err = row.Scan(&count)

		if err != nil {
			return false, err
		}

		return count > 0, nil
	}

	return false, nil
}

// Configs returns the hosting configurations for the given filters.
//
// An environment serves exactly one deployment, so a domain resolves to a
// single configuration. The slice remains because a lookup can legitimately
// find none.
func (s *Store) Configs(ctx context.Context, filters ConfigFilters) ([]*Config, error) {
	// The error is the one from rendering the query template; the error from
	// running the query is handled by rowsToConfigs.
	fetch := func(query string, params []any, err error) ([]*Config, error) {
		if err != nil {
			slog.Errorf("error while creating query template: %v", err)
			return nil, err
		}

		return rowsToConfigs(s.Query(ctx, query, params...))
	}

	if filters.DeploymentID != 0 {
		return fetch(s.queryWithDeploymentID(filters))
	}

	// A verified custom domain is an exact match, so it is always tried first.
	// The host name alone cannot tell a custom domain from a managed subdomain
	// when the domain sits under the dev domain — www.example.org while the dev
	// domain is example.org — and only this query returns the domain row the
	// caller needs for analytics, certificates and indexability.
	if filters.HostName != "" {
		confs, err := fetch(s.queryWithDomainName(filters))

		if err != nil {
			return nil, err
		}

		// No verified domain for this host: it is a managed subdomain, so fall
		// through to the display name lookup.
		if len(confs) > 0 {
			return confs, nil
		}
	}

	if filters.DisplayName == "" {
		return nil, nil
	}

	if filters.EnvName == "" {
		filters.EnvName = config.AppDefaultEnvironmentName
	}

	return fetch(s.queryWithEnvNameAndDisplayName(filters))
}

type Snippets []struct {
	Content     string                 `json:"content"`
	Location    string                 `json:"location"`
	Prepend     bool                   `json:"prepend"`
	Rules       *buildconf.SnippetRule `json:"rules"`
	Interpolate bool                   `json:"interpolate"`
}

func (s *Snippets) Scan(value any) error {
	if value != nil {
		return json.Unmarshal(value.([]byte), &s)
	}

	return nil
}

func rowsToConfigs(rows *sql.Rows, err error) ([]*Config, error) {
	if rows == nil || err != nil {
		return nil, err
	}

	cnfs := []*Config{}

	defer rows.Close()

	for rows.Next() {
		var authConf []byte
		var buildConf []byte         // The up-to-date build config
		var buildConfSnapshot []byte // The build config when the deployment was created
		var buildManifest *deploy.BuildManifest
		var certKey string
		var certVal string
		var displayName string
		var envName string
		var tier string
		var computeSecret string
		authwall := authwall.Config{}
		cnf := &Config{}
		err := rows.Scan(
			&cnf.AppID, &cnf.DeploymentID, &cnf.EnvID,
			&cnf.FunctionLocation, &cnf.StorageLocation,
			&cnf.APILocation, &cnf.APIPathPrefix,
			&buildManifest, &buildConfSnapshot, &cnf.UpdatedAt, &buildConf,
			&cnf.IsPublished, &certVal, &certKey, &cnf.DomainID, &cnf.AnalyticsExcluded,
			&authwall, &authConf, &cnf.Snippets, &displayName, &envName, &tier,
			&cnf.BillingUserID, &cnf.ComputeAddress, &computeSecret,
		)

		if err != nil {
			return nil, err
		}

		if computeSecret != "" {
			cnf.ComputeSecret = utils.DecryptToString(computeSecret)
		}

		if certKey != "" && certVal != "" {
			cnf.CertValue = utils.DecryptToString(certVal)
			cnf.CertKey = utils.DecryptToString(certKey)
		}

		customHeaders := []deploy.CustomHeader{}
		confSnapshot := struct {
			Build buildconf.BuildConf `json:"build"`
		}{}

		if buildConfSnapshot != nil {
			if err := json.Unmarshal(buildConfSnapshot, &confSnapshot); err != nil {
				return nil, err
			}
		}

		if buildConf != nil {
			data := buildconf.BuildConf{}

			if err := json.Unmarshal(buildConf, &data); err != nil {
				return nil, err
			}

			if data.ErrorFile != "" {
				data.ErrorFile = "/" + strings.TrimLeft(data.ErrorFile, "/")
			}

			if data.Headers != "" {
				customHeaders, err = deploy.ParseHeaders(data.Headers)

				// At this point simply log the error if it exists
				if err != nil {
					slog.Errorf("error while parsing custom headers: %s", err.Error())
				}
			}

			cnf.CustomHeaders = customHeaders
			cnf.Redirects = data.Redirects
			cnf.ServerCmd = data.ServerCmd
			cnf.ErrorFile = data.ErrorFile
			cnf.Markdown = data.Markdown.ValueOrZero()
			cnf.MarkdownConvert = data.MarkdownConvert.ValueOrZero()
			cnf.EnvVariables = data.InterpolatedVars(
				buildconf.InterpolatedVarsOpts{
					DeploymentID: cnf.DeploymentID.String(),
					AppID:        cnf.AppID.String(),
					EnvID:        cnf.EnvID.String(),
					Env:          envName,
					DisplayName:  displayName,
					BinPaths:     true,
				},
			)

			// Merge environment variables from the build
			for k, v := range confSnapshot.Build.Vars {
				cnf.EnvVariables[k] = v
			}
		}

		if buildManifest != nil {
			cnf.StaticFiles = StaticFileConfig{}

			// Backwards compatibility
			for _, v := range buildManifest.CDNFiles {
				cnf.AddStaticFile("/"+strings.TrimPrefix(v.Name, "/"), &StaticFile{
					Headers:  NormalizeHeaders(v.Name, v.Headers),
					FileName: v.Name,
				})
			}

			for k, v := range buildManifest.StaticFiles {
				cnf.AddStaticFile(k, &StaticFile{
					Headers:  v,
					FileName: k,
				})
			}

			cnf.Redirects = append(cnf.Redirects, buildManifest.Redirects...)
		}

		if authwall.Status != "" {
			cnf.AuthWall = authwall.Status
		}

		if authConf != nil {
			cnf.SKAuth = &buildconf.SKAuthConf{}

			if err := utils.ByteaScan(authConf, cnf.SKAuth); err != nil {
				return nil, err
			}
		}

		for _, sn := range cnf.Snippets {
			if sn.Rules != nil && sn.Rules.Path != "" {
				re, err := regexp2.Compile(sn.Rules.Path, regexp2.None)

				if err != nil {
					slog.Errorf("error while compiling regexp for snippet rule: %s", err.Error())
					continue
				}

				sn.Rules.PathCompiled = re
			}
		}

		if config.IsSelfHosted() {
			cnf.IsEnterprise = admin.CurrentLicense().IsEnterprise()
		} else {
			cnf.IsEnterprise = tier == config.PackagePremium || tier == config.PackageUltimate
		}

		cnfs = append(cnfs, cnf)
	}

	if len(cnfs) == 0 {
		return nil, nil
	}

	return cnfs, nil
}

func NormalizeHeaders(fileName string, headers deploy.HeaderKeyValue) deploy.HeaderKeyValue {
	if headers == nil {
		return nil
	}

	normalized := make(map[string]string, len(headers))
	ext := path.Ext(fileName)

	for k, v := range headers {
		normalized[strings.ToLower(k)] = v
	}

	if normalized["content-type"] == "" {
		// Use built-in package to find the content-type
		if ext != "" {
			normalized["content-type"] = mime.TypeByExtension(ext)
		}

		// If it's not found, use the additional mime types
		if normalized["content-type"] == "" {
			normalized["content-type"] = deploy.AdditionalMimeTypesLower[ext]
		}

		// If it's still not found, default to `text/html`
		if normalized["content-type"] == "" {
			normalized["content-type"] = "text/html; charset=utf-8"
		}
	}

	return normalized
}
