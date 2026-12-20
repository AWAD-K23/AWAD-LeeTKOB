export type User = { id: string; role: "admin" | "ta" | "student" };
export type Person = User & { email: string };
export type Classroom = { id: string; name: string; members?: Person[] };
export type Lab = {
  id: string;
  title: string;
  statement: string;
  classId?: string;
  requirements?: string[];
};
export type PublicationProgress = {
  reviewRevision: number;
  required: number;
  reviewed: number;
  pending: number;
  incompleteSubmissions: number;
  published: boolean;
  deadline: string | null;
  deadlineReached: boolean;
  canSetDeadline: boolean;
  canPublish: boolean;
  previouslyPublished: boolean;
};
export type Submission = {
  id: string;
  labId: string;
  title?: string;
  createdAt?: string;
  status: string;
  verdict: string;
  detail?: string;
  source?: string;
};
export type PublishedDeduction = {
  constraintId: string;
  constraint: string;
  amount: number;
  appealId?: string;
  appealStatus?: "pending" | "accepted" | "rejected";
  explanation?: string;
  decisionReason?: string;
  decidedBy?: string;
  decidedAt?: string;
  canAppeal: boolean;
};
export type MarkAdjustment = {
  type: "appeal" | "manual";
  appealId: string;
  actorId: string;
  reason: string;
  previousMark: number;
  newMark: number;
  createdAt: string;
};
export type PublishedResult = {
  submissionId: string;
  reviewRevision: number;
  deduction: number;
  originalDeduction: number;
  mark: number;
  originalMark: number;
  publishedAt: string;
  publishedBy: string;
  deductions: PublishedDeduction[];
  markHistory: MarkAdjustment[];
};
export type Appeal = {
  id: string;
  submissionId: string;
  studentId: string;
  constraintId: string;
  constraint: string;
  deduction: number;
  explanation: string;
  status: "pending" | "accepted" | "rejected";
  submittedAt: string;
  decidedBy: string;
  decisionReason: string;
  decidedAt: string;
};

export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
  ) {
    super(message);
  }
}

// Preserve useful errors even when a reverse proxy sends an HTML response.
export async function api<T>(
  path: string,
  body?: object,
  key?: string,
): Promise<T> {
  let response: Response;

  try {
    response = await fetch(`/api${path}`, {
      method: body ? "POST" : "GET",
      credentials: "same-origin",
      headers: {
        "Content-Type": "application/json",
        ...(key ? { "Idempotency-Key": key } : {}),
      },
      body: body ? JSON.stringify(body) : undefined,
    });
  } catch {
    throw new ApiError(
      "Cannot connect to the server. Check your connection and retry.",
      0,
    );
  }

  if (!response.ok) {
    const problem = response.headers.get("content-type")?.includes("json")
      ? await response.json().catch(() => null)
      : null;

    throw new ApiError(
      problem?.detail ||
        `The server could not complete this request (${response.status}).`,
      response.status,
    );
  }

  return response.status === 204 ? (undefined as T) : response.json();
}
