import { expect, test } from "@playwright/test";

test.use({ timezoneId: "Asia/Ho_Chi_Minh" });

test("new lab requires an explicit deadline and sends an absolute instant", async ({
  page,
}) => {
  await page.route("**/api/me", (route) =>
    route.fulfill({ json: { id: "ta-a", role: "ta" } }),
  );
  await page.route("**/api/classes", (route) =>
    route.fulfill({ json: [{ id: "class-a", name: "Sorting A" }] }),
  );
  await page.route("**/api/labs", (route) => route.fulfill({ json: [] }));
  let requestBody: Record<string, unknown> | undefined;
  await page.route("**/api/classes/class-a/labs", async (route) => {
    requestBody = route.request().postDataJSON() as Record<string, unknown>;
    await route.fulfill({ status: 201, json: { id: "lab-a" } });
  });

  await page.goto("/labs/new");
  await page.getByLabel("Class", { exact: true }).selectOption("class-a");
  await page.getByLabel("Title", { exact: true }).fill("Merge sort");
  await page.getByLabel("Statement", { exact: true }).fill("Sort ascending.");
  await page.getByLabel("Input", { exact: true }).fill("3 1");
  await page.getByLabel("Expected output", { exact: true }).fill("1 3");
  await page.getByLabel("Rule", { exact: true }).fill("Use merge sort");

  const deadline = page.getByLabel("Deadline", { exact: true });
  await expect(deadline).toHaveAttribute("required", "");
  await expect(
    page.getByRole("button", { name: "Create lab", exact: true }),
  ).toBeDisabled();
  await deadline.fill("2030-06-01T19:00");
  await page.getByRole("button", { name: "Create lab", exact: true }).click();
  await expect(page).toHaveURL(/\/labs\/lab-a$/);
  expect(requestBody?.deadline).toBe("2030-06-01T12:00:00.000Z");
});

test("TA can recover a missing deadline and sees the server Publish gate", async ({
  page,
}) => {
  await page.route("**/api/me", (route) =>
    route.fulfill({ json: { id: "ta-a", role: "ta" } }),
  );
  await page.route("**/api/labs", (route) =>
    route.fulfill({
      json: [
        {
          id: "lab-a",
          classId: "class-a",
          title: "Merge sort",
          statement: "Sort ascending.",
        },
      ],
    }),
  );
  let configured: unknown;
  await page.route("**/api/labs/lab-a/publication", (route) =>
    route.fulfill({
      json: {
        reviewRevision: 1,
        required: 2,
        reviewed: 1,
        pending: 1,
        incompleteSubmissions: 0,
        published: false,
        deadline: null,
        canSetDeadline: true,
        deadlineReached: false,
        canPublish: false,
      },
    }),
  );
  await page.route("**/api/labs/lab-a/deadline", async (route) => {
    configured = route.request().postDataJSON();
    await route.fulfill({
      json: {
        deadline: "2030-06-01T12:00:00Z",
        configuredBy: "ta-a",
        configuredAt: "2030-05-01T00:00:00Z",
      },
    });
  });
  await page.route("**/api/labs/lab-a/review-queue", (route) =>
    route.fulfill({ json: [] }),
  );
  await page.route("**/api/labs/lab-a/earlier-submissions", (route) =>
    route.fulfill({ json: [] }),
  );

  await page.goto("/labs/lab-a/review");
  await expect(
    page.getByRole("heading", { name: "Deadline & publication" }),
  ).toBeVisible();
  await expect(page.getByText("1 review pending")).toBeVisible();
  const deadline = page.getByLabel("Set deadline", { exact: true });
  await deadline.fill("2030-06-01T19:00");
  await page.getByRole("button", { name: "Set one-time deadline" }).click();
  await expect(page.getByText("Deadline configured")).toBeVisible();
  expect(configured).toEqual({ deadline: "2030-06-01T12:00:00.000Z" });
  await expect(
    page.getByRole("button", { name: "Publish marks" }),
  ).toBeDisabled();
});

test("TA sees why previously published labs cannot use deadline recovery", async ({
  page,
}) => {
  await page.route("**/api/me", (route) =>
    route.fulfill({ json: { id: "ta-a", role: "ta" } }),
  );
  await page.route("**/api/labs", (route) =>
    route.fulfill({
      json: [
        {
          id: "lab-a",
          classId: "class-a",
          title: "Merge sort",
          statement: "Sort.",
        },
      ],
    }),
  );
  await page.route("**/api/labs/lab-a/publication", (route) =>
    route.fulfill({
      json: {
        reviewRevision: 1,
        required: 0,
        reviewed: 0,
        pending: 0,
        incompleteSubmissions: 0,
        published: false,
        deadline: null,
        deadlineReached: false,
        canSetDeadline: false,
        canPublish: false,
        previouslyPublished: true,
      },
    }),
  );
  await page.route("**/api/labs/lab-a/review-queue", (route) =>
    route.fulfill({ json: [] }),
  );
  await page.route("**/api/labs/lab-a/earlier-submissions", (route) =>
    route.fulfill({ json: [] }),
  );

  await page.goto("/labs/lab-a/review");
  await expect(
    page.getByText(
      /previously published and cannot use one-time deadline recovery/i,
    ),
  ).toBeVisible();
});
