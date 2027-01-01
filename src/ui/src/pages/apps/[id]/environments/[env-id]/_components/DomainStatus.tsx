import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { green, red } from "@mui/material/colors";
import PublicIcon from "@mui/icons-material/Public";
import PublicOffIcon from "@mui/icons-material/PublicOff";
import Spinner from "~/components/Spinner";
import { statusLabel, type EnvStatus } from "../../actions";

interface StatusProps {
  result?: EnvStatus;
  loading?: boolean;
}

export default function DomainStatus({ result, loading }: StatusProps) {
  const isSuccess = result?.healthy === true;

  return (
    <Box sx={{ display: "flex", alignItems: "center" }}>
      {loading && <Spinner width={4} height={4} />}
      {!loading && (
        <Typography
          component="span"
          sx={{
            display: "flex",
            alignItems: "center",
            color: isSuccess ? green[500] : red[500],
          }}
        >
          {isSuccess && <PublicIcon sx={{ fontSize: 15, mr: 1 }} />}
          {!isSuccess && <PublicOffIcon sx={{ fontSize: 15, mr: 1 }} />}
          <Typography component="span" color={isSuccess ? "green" : "red"}>
            {statusLabel(result)}
          </Typography>
        </Typography>
      )}
    </Box>
  );
}
