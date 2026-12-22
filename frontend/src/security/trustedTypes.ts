import DOMPurify from 'dompurify';

interface TrustedHTMLValue {
  readonly __brand?: 'TrustedHTML';
  toString(): string;
}

interface TrustedTypePolicyLike {
  createHTML(input: string): TrustedHTMLValue;
}

interface TrustedTypesFactoryLike {
  createPolicy(
    policyName: string,
    rules: {
      createHTML: (input: string) => string;
    },
  ): TrustedTypePolicyLike;
}

let defaultPolicy: TrustedTypePolicyLike | null = null;

function getTrustedTypesFactory(): TrustedTypesFactoryLike | undefined {
  const globalObj = globalThis as unknown as { trustedTypes?: TrustedTypesFactoryLike };
  return globalObj.trustedTypes;
}

/**
 * Registers the 'app-default' Trusted Types policy (paired with React 19.3.1+
 * and CSP 'require-trusted-types-for script; trusted-types app-default').
 */
export function initTrustedTypes(): void {
  if (defaultPolicy !== null) {
    return;
  }
  const factory = getTrustedTypesFactory();
  if (!factory) {
    return;
  }
  try {
    defaultPolicy = factory.createPolicy('app-default', {
      createHTML: (input: string) => DOMPurify.sanitize(input, { RETURN_TRUSTED_TYPE: false }),
    });
  } catch {
    // Policy may already exist during HMR; fail safe without breaking startup.
  }
}

/**
 * Sanitizes exceptional rich HTML strictly through DOMPurify + Trusted Types.
 */
export function sanitizeHTML(rawHtml: string): string {
  if (defaultPolicy !== null) {
    return defaultPolicy.createHTML(rawHtml).toString();
  }
  return DOMPurify.sanitize(rawHtml, { RETURN_TRUSTED_TYPE: false });
}
