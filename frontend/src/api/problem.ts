export interface ProblemFieldError {
  readonly field: string;
  readonly message: string;
}

export interface ProblemDetail {
  readonly type: string;
  readonly title: string;
  readonly status: number;
  readonly detail?: string;
  readonly instance?: string;
  readonly request_id?: string;
  readonly errors?: readonly ProblemFieldError[];
}

export class ApiProblemError extends Error {
  public readonly problem: ProblemDetail;

  constructor(problem: ProblemDetail) {
    super(problem.detail ?? problem.title);
    this.name = 'ApiProblemError';
    this.problem = problem;
  }
}

export async function parseProblemResponse(res: Response): Promise<ProblemDetail> {
  const ct = res.headers.get('content-type') ?? '';
  if (ct.includes('application/problem+json') || ct.includes('application/json')) {
    try {
      const data: unknown = await res.json();
      if (typeof data === 'object' && data !== null) {
        const rec = data as Record<string, unknown>;
        return {
          type: typeof rec.type === 'string' ? rec.type : 'about:blank',
          title: typeof rec.title === 'string' ? rec.title : res.statusText || 'Request failed',
          status: typeof rec.status === 'number' ? rec.status : res.status,
          detail: typeof rec.detail === 'string' ? rec.detail : undefined,
          instance: typeof rec.instance === 'string' ? rec.instance : undefined,
          request_id: typeof rec.request_id === 'string' ? rec.request_id : undefined,
          errors: Array.isArray(rec.errors) ? (rec.errors as ProblemFieldError[]) : undefined,
        };
      }
    } catch {
      // Fall through to generic RFC 9457 error without exposing raw payload.
    }
  }
  return {
    type: 'about:blank',
    title: res.statusText || 'Request failed',
    status: res.status,
    detail: 'Unexpected error returned by the server.',
  };
}
