import nock from "nock";
import { expect } from "vitest";

const endpoint = process.env.API_DOMAIN || "";

// Used for POST /app/env (insert).
const toRequestObject = (environment: Environment) => {
  return JSON.parse(
    JSON.stringify({
      id: environment.id,
      appId: environment.appId,
      env: environment.env,
      branch: environment.branch,
      autoPublish: environment.autoPublish,
      autoDeploy: environment.autoDeploy,
      autoDeployBranches: environment.autoDeployBranches,
      build: {
        statusChecks: environment.build.statusChecks,
        previewLinks: environment.build.previewLinks,
        apiFolder: environment.build.apiFolder,
        headers: environment.build.headers || "",
        headersFile: environment.build.headersFile,
        errorFile: environment.build.errorFile,
        redirectsFile: environment.build.redirectsFile,
        redirects: environment.build.redirects,
        distFolder: environment.build.distFolder,
        workDir: environment.build.workDir || "",
        installCmd: environment.build.installCmd || "",
        buildCmd: environment.build.buildCmd || "",
        serverCmd: environment.build.serverCmd || "",
        vars: environment.build.vars,
        priorityPattern: environment.build.priorityPattern || "",
      },
    }),
  );
};

interface FetchStatusProps {
  appId: string;
  envId: string;
  status?: number;
  response?: { kind: string; healthy: boolean; status?: number };
}

export const mockFetchStatus = ({
  appId,
  envId,
  status = 200,
  response = { kind: "static", healthy: true },
}: FetchStatusProps) =>
  nock(endpoint).post(`/app/proxy`, { appId, envId }).reply(status, response);

interface FetchEnvironmentsProps {
  app: App;
  status?: number;
  response?: object;
}

export const mockFetchEnvironments = ({
  app,
  status,
  response,
}: FetchEnvironmentsProps) =>
  nock(endpoint).get(`/v1/envs?appId=${app.id}`).reply(status, response);

interface InsertEnvironmentProps {
  environment: Environment;
  status?: number;
  response?: { envId?: string; error?: string };
}

export const mockInsertEnvironment = ({
  environment,
  status = 200,
  response = { envId: environment.id },
}: InsertEnvironmentProps) => {
  const data = toRequestObject(environment);
  delete data.id;

  return nock(endpoint)
    .post(`/app/env`, (body: any) => {
      expect(body).toEqual(data);
      return true;
    })
    .reply(status, response);
};

interface UpdateEnvironmentProps {
  // payload is the exact partial body the section is expected to send. Saves
  // are incremental, so the request must contain envId plus precisely these
  // keys — nothing else (in particular, no other section's fields).
  payload: Record<string, unknown>;
  status?: number;
  response?: { ok: true };
}

export const mockUpdateEnvironment = ({
  payload,
  status = 200,
  response = { ok: true },
}: UpdateEnvironmentProps) => {
  return nock(endpoint)
    .put(`/v1/env`, (body: any) => {
      const { envId, ...rest } = body;

      expect(envId).toBeTruthy();
      expect(rest).toEqual(payload);

      return true;
    })
    .reply(status, response);
};

interface RevealEnvVarsProps {
  envId: string;
  response: Record<string, string>;
  status?: number;
}

export const mockRevealEnvVars = ({
  envId,
  response,
  status = 200,
}: RevealEnvVarsProps) =>
  nock(endpoint).get(`/v1/env/pull?envId=${envId}`).reply(status, response);

interface DeleteEnvironmentProps {
  appId: string;
  env: string;
  status?: number;
  response?: { ok: boolean };
}

export const mockDeleteEnvironment = ({
  appId,
  env,
  status = 200,
  response = { ok: true },
}: DeleteEnvironmentProps) =>
  nock(endpoint)
    .delete(`/app/env`, {
      appId,
      env,
    })
    .reply(status, response);
