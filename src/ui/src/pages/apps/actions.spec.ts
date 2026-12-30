import { describe, expect, it, vi } from "vitest";
import nock from "nock";
import mockApp from "~/testing/data/mock_app";
import mockEnv from "~/testing/data/mock_environment";
import { deploy } from "./actions";

const endpoint = process.env.API_DOMAIN || "localhost";

describe("pages/apps/actions.ts", () => {
  describe("deploy", () => {
    it("sends the last chunk only after every other chunk is uploaded", async () => {
      const app = mockApp();
      const environment = mockEnv({ app });
      const file = new File([new Uint8Array(9 * 1024 * 1024)], "site.zip");
      const done: string[] = [];
      const lastStartedAfter: string[][] = [];

      nock(endpoint)
        .post("/app/deploy")
        .times(3)
        .reply(function () {
          const index = this.req.headers["x-chunk-index"] as string;

          if (index === "2") {
            lastStartedAfter.push([...done]);
            return [200, { id: "1" }];
          }

          return new Promise(resolve =>
            setTimeout(() => {
              done.push(index);
              resolve([200, { message: `Chunk ${index} uploaded` }]);
            }, 50),
          );
        });

      const result = await deploy({
        app,
        environment,
        files: [file],
        config: { publish: false },
        setError: vi.fn(),
        setLoading: vi.fn(),
      });

      expect(result).toEqual({ id: "1" });
      expect(lastStartedAfter).toEqual([
        [expect.any(String), expect.any(String)],
      ]);
      expect([...lastStartedAfter[0]].sort()).toEqual(["0", "1"]);
    });
  });
});
