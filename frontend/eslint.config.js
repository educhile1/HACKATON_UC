import js from '@eslint/js';
import globals from 'globals';
import reactHooks from 'eslint-plugin-react-hooks';
import tseslint from 'typescript-eslint';

export default tseslint.config(
  {
    ignores: ['dist/**', 'node_modules/**', 'src/api/schema.d.ts'],
  },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  {
    files: ['src/**/*.{ts,tsx}', 'vite.config.ts'],
    languageOptions: {
      ecmaVersion: 2023,
      globals: {
        ...globals.browser,
      },
    },
    plugins: {
      'react-hooks': reactHooks,
    },
    rules: {
      ...reactHooks.configs.recommended.rules,
      // Anti-XSS & Anti-code-injection guardrails
      'no-eval': 'error',
      'no-implied-eval': 'error',
      'no-new-func': 'error',
      'no-script-url': 'error',
      // Forbid Web Storage / IndexedDB (BFF session cookies only, RFC 9700 / RFC 10017)
      'no-restricted-globals': [
        'error',
        { name: 'localStorage', message: 'Do not store tokens or sensitive data in localStorage. Use HttpOnly BFF cookies.' },
        { name: 'sessionStorage', message: 'Do not store tokens or sensitive data in sessionStorage. Use HttpOnly BFF cookies.' },
        { name: 'indexedDB', message: 'Do not store tokens or sensitive data in indexedDB. Use HttpOnly BFF cookies.' },
      ],
      'no-restricted-properties': [
        'error',
        { object: 'window', property: 'localStorage', message: 'Use HttpOnly BFF cookies.' },
        { object: 'window', property: 'sessionStorage', message: 'Use HttpOnly BFF cookies.' },
        { object: 'window', property: 'indexedDB', message: 'Use HttpOnly BFF cookies.' },
        { object: 'globalThis', property: 'localStorage', message: 'Use HttpOnly BFF cookies.' },
        { object: 'globalThis', property: 'sessionStorage', message: 'Use HttpOnly BFF cookies.' },
        { object: 'document', property: 'write', message: 'document.write is forbidden (XSS risk).' },
        { object: 'document', property: 'writeln', message: 'document.writeln is forbidden (XSS risk).' },
      ],
      'no-restricted-syntax': [
        'error',
        {
          selector: "JSXAttribute[name.name='dangerouslySetInnerHTML']",
          message: 'dangerouslySetInnerHTML is forbidden; sanitize with DOMPurify inside a Trusted Types policy if strictly required.',
        },
        {
          selector: "MemberExpression[property.name='innerHTML']",
          message: 'Direct innerHTML assignment is forbidden (XSS risk).',
        },
        {
          selector: "MemberExpression[property.name='outerHTML']",
          message: 'Direct outerHTML assignment is forbidden (XSS risk).',
        },
      ],
      // Forbid cloud provider SDKs in browser bundle (keep multi-cloud portable)
      'no-restricted-imports': [
        'error',
        {
          patterns: [
            { group: ['@aws-sdk/*', 'aws-sdk', 'aws-sdk/*'], message: 'AWS SDKs are forbidden in the frontend bundle.' },
            { group: ['@google-cloud/*', 'firebase', 'firebase/*'], message: 'GCP/Firebase SDKs are forbidden in the frontend bundle.' },
            { group: ['oci-*', '@oracle/*'], message: 'OCI SDKs are forbidden in the frontend bundle.' },
            { group: ['@azure/*'], message: 'Azure SDKs are forbidden in the frontend bundle.' },
          ],
        },
      ],
    },
  },
);
