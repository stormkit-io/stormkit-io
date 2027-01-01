import { useEffect, useState } from "react";
import api from "~/utils/api/Api";

interface FetchEnvironmentsProps {
  app?: App;
  refreshToken?: number;
}

interface FetchEnvironmentsReturnValue {
  environments: Array<Environment>;
  loading: boolean;
  error: string | null;
}

interface FetchEnvironmentsAPIResponse {
  environments: Array<Environment>;
}

export const useFetchEnvironments = ({
  app,
  refreshToken,
}: FetchEnvironmentsProps): FetchEnvironmentsReturnValue => {
  const [environments, setEnvironments] = useState<Array<Environment>>([]);
  const [error, setError] = useState(null);
  // Defaults to true: whenever there is an app, an environments fetch is
  // imminent, so the first render must already read as loading rather than
  // briefly as "no environments".
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let unmounted = false;

    if (!app?.id) {
      return;
    }

    setLoading(true);
    setError(null);

    api
      .fetch<FetchEnvironmentsAPIResponse>(`/v1/envs?appId=${app.id}`)
      .then(res => {
        if (unmounted !== true) {
          setEnvironments(
            res.environments.map(e => ({
              ...e,
              name: e.env,
            })),
          );
        }
      })
      .finally(() => {
        if (unmounted !== true) {
          setLoading(false);
        }
      });

    return () => {
      unmounted = true;
    };
  }, [app?.id, app?.displayName, refreshToken]);

  return { environments, error, loading };
};

interface FetchStatusProps {
  app: App;
  environment: Environment;
}

export interface EnvStatus {
  kind: "none" | "static" | "server";
  healthy: boolean;
  status?: number;
}

interface FetchStatusReturnValue {
  result?: EnvStatus;
  loading: boolean;
}

// statusLabel returns the text shown on the environment status badge.
export const statusLabel = (result?: EnvStatus): string => {
  if (!result || result.kind === "none") {
    return "";
  }

  if (result.healthy) {
    return "Live";
  }

  if (result.kind === "static") {
    return "Build failed";
  }

  return result.status ? `Server error ${result.status}` : "Not responding";
};

export const isEmpty = (val?: boolean | Array<unknown>): boolean => {
  if (typeof val === "boolean") {
    return !val;
  }

  if (Array.isArray(val)) {
    return val.length === 0;
  }

  return !val;
};

export const useFetchStatus = ({
  app,
  environment,
}: FetchStatusProps): FetchStatusReturnValue => {
  const [result, setResult] = useState<EnvStatus>();
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    let unmounted = false;

    if (isEmpty(environment.published)) {
      return;
    }

    setLoading(true);

    api
      .post<EnvStatus>("/app/proxy", {
        appId: app.id,
        envId: environment.id,
      })
      .then(res => {
        if (!unmounted) {
          setResult(res);
        }
      })
      .catch(() => {
        // do nothing
      })
      .finally(() => {
        if (!unmounted) {
          setLoading(false);
        }
      });

    return () => {
      unmounted = true;
    };
  }, [environment.id, app.id, environment.published]);

  return { result, loading };
};
