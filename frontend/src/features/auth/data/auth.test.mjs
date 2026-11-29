import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import ts from 'typescript';
import * as appPaths from '../../../lib/app-path.ts';
import * as redirects from '../../../lib/auth-redirect.ts';

const code = ts
  .transpileModule(readFileSync(new URL('./auth.ts', import.meta.url), 'utf8'), {
    compilerOptions: { module: ts.ModuleKind.ESNext, target: ts.ScriptTarget.ES2023 },
  })
  .outputText.replace(/^import .*;\n/gm, '');
let moduleIndex = 0;

async function setup(t, options = {}) {
  const { basePath = '', fetchImpl } = options;
  const previousWindow = globalThis.window;
  const previousDocument = globalThis.document;
  const previousFetch = globalThis.fetch;
  const values = new Map();
  const assigned = [];
  globalThis.document = {
    querySelector: (selector) => (selector === 'meta[name="axonhub-base-path"]' && basePath ? { content: basePath } : null),
  };
  globalThis.window = {
    location: {
      origin: 'https://axonhub.example',
      href: 'https://axonhub.example/sign-in',
      assign: (href) => assigned.push(href),
    },
    sessionStorage: {
      getItem: (key) => values.get(key) ?? null,
      setItem: (key, value) => values.set(key, value),
      removeItem: (key) => values.delete(key),
    },
  };
  const requests = [];
  globalThis.fetch = async (input, init) => {
    requests.push({ input, init });
    if (fetchImpl) return fetchImpl(input, init);
    return { ok: true, json: async () => ({ loginUrl: 'https://provider.example/login' }) };
  };
  const pushed = [];
  const navigated = [];
  const auth = { setUser() {}, setAccessToken() {} };
  globalThis.authRedirectTest = {
    ...appPaths,
    ...redirects,
    useMutation: (mutation) => mutation,
    useAuthStore: (select) => select({ auth }),
    useRouter: () => ({ history: { push: (path) => pushed.push(path) }, navigate: (navigateOptions) => navigated.push(navigateOptions) }),
    setTokenToStorage() {},
    toast: { success() {}, error() {} },
    i18n: { language: 'en', t: (key) => key },
    getHiddenNavItems: () => [],
    pickFallbackNavUrl: (path) => path,
  };
  t.after(() => {
    globalThis.window = previousWindow;
    globalThis.document = previousDocument;
    globalThis.fetch = previousFetch;
    delete globalThis.authRedirectTest;
  });
  const bindings = `const { ${Object.keys(globalThis.authRedirectTest).join(', ')} } = globalThis.authRedirectTest;\n`;
  const module = await import(`data:text/javascript;base64,${Buffer.from(bindings + code).toString('base64')}#${moduleIndex++}`);
  return { ...module, pushed, navigated, requests, assigned };
}

const data = { token: 'test-token', user: { isOwner: false, preferLanguage: 'en' } };

test('password login rejects a cross-origin redirect and uses the default destination', async (t) => {
  const auth = await setup(t);
  auth.useSignIn('/\\evil.example').onSuccess(data);
  assert.deepEqual(auth.pushed, []);
  assert.deepEqual(auth.navigated, [{ to: '/project/playground' }]);
});

test('OIDC authorization and exchange preserve the full original destination', async (t) => {
  const auth = await setup(t);
  const redirect = '/project/requests?status=error#details';
  auth.useOIDCAuthorize(redirect).onSuccess({ data: { url: 'https://idp.example/authorize' } });
  assert.equal(window.location.href, 'https://idp.example/authorize');
  auth.useOIDCExchange().onSuccess({ data });
  assert.deepEqual(auth.pushed, [redirect]);
  assert.deepEqual(auth.navigated, []);
  assert.equal(redirects.consumeOIDCRedirect(), undefined);
});

test('OIDC without a return path uses the default destination', async (t) => {
  const auth = await setup(t);
  auth.useOIDCAuthorize().onSuccess({ data: { url: 'https://idp.example/authorize' } });
  auth.useOIDCExchange().onSuccess({ data });
  assert.deepEqual(auth.pushed, []);
  assert.deepEqual(auth.navigated, [{ to: '/project/playground' }]);
});

test('failed OIDC exchange preserves the safe destination for another login attempt', async (t) => {
  const auth = await setup(t);
  redirects.storeOIDCRedirect('/project/requests');
  auth.useOIDCExchange().onError(new Error('exchange failed'));
  assert.deepEqual(auth.navigated, [{ to: '/sign-in', search: { redirect: '/project/requests' } }]);
  assert.equal(redirects.consumeOIDCRedirect(), undefined);
});

test('external auth start sends a bare route on a base-path deployment', async (t) => {
  const auth = await setup(t, { basePath: '/tools' });
  const mutation = auth.useExternalAuthStart('/tools/project/requests?status=error#details');
  await mutation.mutationFn('partner');

  assert.equal(auth.requests.length, 1);
  assert.equal(auth.requests[0].input, '/tools/oauth/external/start');
  assert.deepEqual(JSON.parse(auth.requests[0].init.body), {
    provider: 'partner',
    returnPath: '/project/requests',
  });
  mutation.onSuccess('https://provider.example/login');
  assert.deepEqual(auth.assigned, ['https://provider.example/login']);
});

test('external auth start omits destinations outside the server allowlist', async (t) => {
  const auth = await setup(t, { basePath: '/tools' });
  const mutation = auth.useExternalAuthStart('/tools/sign-in?redirect=%2Fproject%2Frequests');
  await mutation.mutationFn('partner');

  assert.deepEqual(JSON.parse(auth.requests[0].init.body), { provider: 'partner' });
});

test('external auth start rejects cross-origin and unapproved return paths', async (t) => {
  for (const redirect of ['//evil.example/project/requests', '/project/settings']) {
    const auth = await setup(t);
    await auth.useExternalAuthStart(redirect).mutationFn('partner');
    assert.deepEqual(JSON.parse(auth.requests[0].init.body), { provider: 'partner' });
  }
});

test('external auth start fails closed on transport and URL errors', async (t) => {
  const rejected = await setup(t, {
    fetchImpl: async () => ({ ok: false, json: async () => ({}) }),
  });
  await assert.rejects(rejected.useExternalAuthStart('/project/requests').mutationFn('partner'));

  const insecure = await setup(t, {
    fetchImpl: async () => ({ ok: true, json: async () => ({ loginUrl: 'http://provider.example/login' }) }),
  });
  await assert.rejects(insecure.useExternalAuthStart('/project/requests').mutationFn('partner'));
});
