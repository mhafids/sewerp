export interface ProblemDetails {
  type?: string | undefined;
  title: string;
  status: number;
  detail?: string | undefined;
  code?: string | undefined;
  invalid_params?: Array<{ name: string; reason: string }> | undefined;
}

export interface PaginationMeta {
  page: number;
  per_page: number;
  total: number;
  total_pages: number;
  max_deliverable?: number;
  truncated?: boolean;
}

export interface ApiResponse<T> {
  data: T;
  meta?: PaginationMeta;
}

export class ProblemDetailsException extends Error {
  readonly problem: ProblemDetails;

  constructor(problem: ProblemDetails) {
    super(problem.detail || problem.title);
    this.name = 'ProblemDetailsException';
    this.problem = problem;
  }
}

export function problemMessage(err: unknown, fallback: string): string {
  const problem = err instanceof ProblemDetailsException ? err.problem : undefined;
  if (problem?.detail) return problem.detail;
  if (problem?.title) return problem.title;
  if (err instanceof Error && err.message) return err.message;
  return fallback;
}
