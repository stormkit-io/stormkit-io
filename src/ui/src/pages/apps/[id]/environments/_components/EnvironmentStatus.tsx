import Typography from "@mui/material/Typography";
import { green, red } from "@mui/material/colors";
import { statusLabel, useFetchStatus } from "../actions";

interface Props {
  env: Environment;
  app: App;
}

export default function EnvironmentStatus({ env, app }: Props) {
  const { result } = useFetchStatus({
    environment: env,
    app,
  });

  if (!env.published) {
    return;
  }

  return (
    <Typography
      component="span"
      sx={{ color: result?.healthy ? green[500] : red[500] }}
    >
      {statusLabel(result)}
    </Typography>
  );
}
