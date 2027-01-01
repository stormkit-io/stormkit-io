import type { RenderResult } from "@testing-library/react";
import { render } from "@testing-library/react";
import type { EnvStatus } from "../../actions";
import DomainStatus from "./DomainStatus";

interface WrapperProps {
  result?: EnvStatus;
}

describe("~/pages/apps/[id]/environments/[env-id]/_components/DomainStatus.tsx", () => {
  let wrapper: RenderResult;

  const createWrapper = ({ result }: WrapperProps) => {
    wrapper = render(<DomainStatus result={result} />);
  };

  test("should display only the offline icon when there is no result", () => {
    createWrapper({});
    expect(wrapper.container.innerHTML).toContain("PublicOffIcon");
    expect(wrapper.container.textContent).toBe("");
  });

  test("should display live for a healthy environment", () => {
    createWrapper({ result: { kind: "server", healthy: true, status: 404 } });
    expect(wrapper.container.innerHTML).toContain("PublicIcon");
    expect(wrapper.container.textContent).toBe("Live");
  });

  test("should display a failed build for a static environment", () => {
    createWrapper({ result: { kind: "static", healthy: false } });
    expect(wrapper.container.textContent).toBe("Build failed");
  });

  test("should display the server error status", () => {
    createWrapper({ result: { kind: "server", healthy: false, status: 503 } });
    expect(wrapper.container.textContent).toBe("Server error 503");
  });

  test("should display not responding when the server does not answer", () => {
    createWrapper({ result: { kind: "server", healthy: false } });
    expect(wrapper.container.textContent).toBe("Not responding");
  });
});
