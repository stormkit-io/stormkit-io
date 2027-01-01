import { useEffect, useMemo, useState } from "react";
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import Drawer from "@mui/material/Drawer";
import TextField from "@mui/material/TextField";
import MenuItem from "@mui/material/MenuItem";
import Button from "@mui/material/Button";
import Alert from "@mui/material/Alert";
import MuiLink from "@mui/material/Link";
import { Switch } from "~/components/Form";
import Card from "~/components/Card";
import CardHeader from "~/components/CardHeader";
import CardFooter from "~/components/CardFooter";
import CopyBox from "~/components/CopyBox";
import Api from "~/utils/api/Api";
import { useFetchDomains } from "~/shared/domains/actions";
import { useFetchMailerConfig } from "../mailer/actions";
import type { AuthProvider } from "./actions";

interface MissingMailerAlertProps {
  environment: Environment;
}

// MissingMailerAlert warns that without a mailer, email addresses registered
// with a password are never confirmed.
function MissingMailerAlert({ environment }: MissingMailerAlertProps) {
  const { config, defaultAvailable, loading, error } = useFetchMailerConfig({
    appId: environment.appId,
    envId: environment.id!,
  });

  // Mirrors the server: an environment set to use the instance's default
  // mailer only has one when the instance configured it.
  const hasMailer = !!config && (!config.useDefault || defaultAvailable);

  if (loading || error || hasMailer) {
    return null;
  }

  return (
    <Alert severity="warning" sx={{ mb: 2 }}>
      This environment has no mailer, so email addresses are not confirmed:
      anyone can register any address and is signed in right away. If you also
      enable another sign-in provider, configure a{" "}
      <MuiLink
        href={`/apps/${environment.appId}/environments/${environment.id}/mailer`}
      >
        mailer
      </MuiLink>{" "}
      so a password can't be registered for an address its owner later signs in
      to through that provider.
    </Alert>
  );
}

interface Props {
  environment: Environment;
  isDrawerOpen: boolean;
  provider?: AuthProvider;
  onClose: () => void;
  setRefreshToken: (value: number) => void;
}

export default function ProviderSettings({
  isDrawerOpen,
  provider,
  environment,
  onClose,
  setRefreshToken,
}: Props) {
  const envId = environment.id!;
  const [isEnabled, setIsEnabled] = useState(!!provider?.enabled);
  const [error, setError] = useState<string>();
  const [loading, setLoading] = useState(false);

  const [selectedOrigin, setSelectedOrigin] = useState("");

  // Verified custom domains plus the default preview domain are the hosts the
  // app is actually served from. The OAuth callback URL must be registered with
  // the provider for whichever domain users sign in on, so we let the customer
  // pick the domain and copy the matching callback URL.
  const { domains } = useFetchDomains({
    appId: environment.appId,
    envId,
    search: "",
    verified: true,
    enabled: isDrawerOpen && !!provider?.hasRedirectUrl,
  });

  const callbackOrigins = useMemo(() => {
    // `preview` already carries a scheme; custom domains are bare hosts. Coerce
    // both to a normalized origin so the callback URL is always well-formed.
    const toOrigin = (host?: string): string => {
      const trimmed = host?.trim();

      if (!trimmed) {
        return "";
      }

      const withScheme = /^https?:\/\//.test(trimmed)
        ? trimmed
        : `https://${trimmed}`;

      try {
        return new URL(withScheme).origin;
      } catch {
        return "";
      }
    };

    const origins = [environment.preview, ...domains.map(d => d.domainName)]
      .map(toOrigin)
      .filter(Boolean);

    return Array.from(new Set(origins));
  }, [environment.preview, domains]);

  // The preview origin is always the first candidate; flag it so it can be
  // labelled in the dropdown and told apart from verified custom domains.
  const previewOrigin = callbackOrigins[0];

  // Default the dropdown to the first known domain, keeping the current choice
  // if it survives a domains refresh.
  useEffect(() => {
    setSelectedOrigin(prev =>
      callbackOrigins.includes(prev) ? prev : callbackOrigins[0] || "",
    );
  }, [callbackOrigins]);

  const callbackOrigin = selectedOrigin || "https://<your-host>";

  useEffect(() => {
    setIsEnabled(!!provider?.enabled);
  }, [provider]);

  return (
    <Drawer
      anchor="right"
      open={isDrawerOpen}
      onClose={onClose}
      sx={{ zIndex: 1600 }}
    >
      <Card
        component="form"
        error={error}
        sx={{
          minHeight: "100vh",
          minWidth: { xs: "100vw", md: "600px" },
          maxWidth: { xs: "100vw", md: "800px" },
        }}
        onSubmit={e => {
          e.preventDefault();
          const form = e.target as HTMLFormElement;
          const data = Object.fromEntries(
            new FormData(form).entries(),
          ) as Record<string, string>;

          setLoading(true);
          setError(undefined);

          // Wrapped in `body` because the payload has its own `body` field,
          // which Api.post would otherwise mistake for the request body.
          Api.post(`/skauth`, {
            body: {
              envId,
              providerName: provider?.id,
              clientId: data.clientId,
              clientSecret: data.clientSecret,
              fromAddress: data.fromAddress,
              subject: data.subject,
              body: data.body,
              status: isEnabled,
            },
          })
            .then(() => {
              setRefreshToken(Date.now());
              onClose();
            })
            .catch(async (res: Response) => {
              if (res.status === 400) {
                setError((await Api.errors(res)).join(" "));
              } else {
                setError(
                  "Something went wrong while saving provider settings.",
                );
              }
            })
            .finally(() => {
              setLoading(false);
            });
        }}
      >
        <CardHeader
          title={provider?.drawerTitle}
          subtitle={provider?.drawerDesc}
        />
        <Box>
          {isDrawerOpen && provider?.id === "email" && (
            <MissingMailerAlert environment={environment} />
          )}

          {provider?.fields?.map(field => (
            <TextField
              variant="filled"
              autoComplete="off"
              key={field.name}
              name={field.name}
              label={field.label}
              defaultValue={field.value}
              helperText={field.helperText}
              required={field.required}
              multiline={field.multiline}
              minRows={field.multiline ? 4 : undefined}
              fullWidth
              sx={{ mb: 2 }}
            />
          ))}

          <Switch
            checked={isEnabled}
            setChecked={setIsEnabled}
            name="status"
            label="Enable provider"
            description="Allow or disallow sign-in with this provider. Disabling will not delete existing users."
          />
        </Box>

        {provider?.hasRedirectUrl && (
          <Box
            sx={{
              mt: 2,
              border: "1px solid",
              p: 2,
              borderRadius: 1,
              bgcolor: "container.paper",
              borderColor: "container.border",
            }}
          >
            {callbackOrigins.length > 1 && (
              <TextField
                select
                fullWidth
                label="Domain"
                variant="filled"
                value={selectedOrigin}
                onChange={e => setSelectedOrigin(e.target.value)}
                helperText="Pick a domain to get its callback URL. Register the callback URL with your provider for every domain you use."
                sx={{ mb: 2 }}
                slotProps={{
                  // The Drawer is raised to zIndex 1600; without this the Select
                  // menu renders behind it (default modal zIndex 1300) and
                  // clicking appears to do nothing.
                  select: { MenuProps: { sx: { zIndex: 1700 } } },
                }}
              >
                {callbackOrigins.map(origin => (
                  <MenuItem key={origin} value={origin}>
                    {origin}
                    {origin === previewOrigin ? " (preview)" : ""}
                  </MenuItem>
                ))}
              </TextField>
            )}

            <CopyBox
              fullWidth
              label="Callback URL"
              variant="filled"
              value={`${callbackOrigin}${provider.redirectUrl}`}
              helperText="Set this as the Redirect URL in your OAuth provider settings."
            />
          </Box>
        )}

        <Box
          component="ul"
          sx={{
            my: 2,
            border: "1px solid",
            p: 2,
            borderRadius: 1,
            borderColor: "container.border",
          }}
        >
          {provider?.steps?.map((step, index) => (
            <Typography
              component="li"
              key={index}
              sx={{ mb: 1, "&:last-child": { mb: 0 } }}
            >
              {index + 1}. {step}
            </Typography>
          ))}
        </Box>

        {provider?.hasAuthUrl && (
          <Box
            sx={{
              my: 2,
              border: "1px solid",
              p: 2,
              borderRadius: 1,
              bgcolor: "container.paper",
              borderColor: "container.border",
            }}
          >
            <CopyBox
              fullWidth
              label="Authorization URL"
              variant="filled"
              value={`${provider.authUrl}/${provider.id}`}
              helperText="Path on your app's own domain — redirect users here to start sign-in (e.g. https://app.example.com/_stormkit/auth/google). Optionally append ?redirect=<origin> to control where users return afterwards; otherwise the Origin/Referer is used."
            />
          </Box>
        )}
        <CardFooter>
          <Button onClick={onClose} sx={{ mr: 2 }} variant="outlined">
            Cancel
          </Button>
          <Button
            variant="contained"
            color="secondary"
            type="submit"
            loading={loading}
          >
            Save
          </Button>
        </CardFooter>
      </Card>
    </Drawer>
  );
}
