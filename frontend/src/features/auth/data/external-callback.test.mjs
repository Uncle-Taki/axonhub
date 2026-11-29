import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { runInNewContext } from 'node:vm';

const script = readFileSync(new URL('../../../../../internal/server/api/external_auth_callback.js', import.meta.url), 'utf8');
const pathname = '/tools/oauth/external/callback';
const fields = Object.fromEntries(['token', 'state', 'request_id'].map((name, i) => [name, Buffer.alloc(32, i).toString('base64url')]));
const fragment = '#' + new URLSearchParams(fields);
const nextPath = '/tools/project/playground';

async function callback(
  hash,
  { search = '', protocol = 'https:', enabled = 'true', response = { token: 'native-session', returnPath: nextPath } } = {}
) {
  const events = [];
  const status = { textContent: '' };
  const link = { hidden: true };
  await runInNewContext(script, {
    location: { hash, pathname, protocol, search, replace: (path) => events.push(['navigate', path]) },
    history: { replaceState: (_, _title, path) => events.push(['clear', path]) },
    navigator: { language: 'en' },
    document: { documentElement: { dataset: { enabled } }, getElementById: (id) => (id === 'status' ? status : link) },
    URLSearchParams,
    fetch: async (path, options) => {
      events.push(['post', path, options]);
      return { ok: true, json: async () => response };
    },
    localStorage: {
      removeItem: (key) => events.push(['remove', key]),
      setItem: (key, value) => events.push(['store', key, value]),
    },
  });
  return { events, status, link };
}

test('external callback clears the fragment before POST and stores only its native session', async () => {
  const { events, link } = await callback(fragment);
  assert.deepEqual(events[0], ['clear', pathname]);
  const [, path, { body, credentials, redirect, cache, referrerPolicy, headers }] = events[1];
  assert.equal(path, pathname);
  assert.deepEqual(JSON.parse(body), fields);
  assert.equal(credentials, 'same-origin');
  assert.equal(redirect, 'error');
  assert.equal(cache, 'no-store');
  assert.equal(referrerPolicy, 'no-referrer');
  assert.equal(headers['X-AxonHub-External-Auth'], '1');
  assert.deepEqual(events.slice(2), [
    ['remove', 'axonhub_user_info'],
    ['store', 'axonhub_access_token', 'native-session'],
    ['navigate', nextPath],
  ]);
  assert.equal(link.hidden, true);
});

test('external callback rejects duplicates, extra input, bad syntax, and insecure context', async () => {
  const invalid = [
    [fragment + '&token=' + fields.token, {}],
    [fragment + '&tenant=external', {}],
    [fragment + '&', {}],
    [fragment.replace('token=', 'tok%65n='), {}],
    [fragment.replace(fields.token, 'B'.repeat(43)), {}],
    ['#' + new URLSearchParams({ token: fields.token, state: fields.state }), {}],
    [fragment, { search: '?from=elsewhere' }],
    [fragment, { protocol: 'http:' }],
    [fragment, { enabled: 'false' }],
  ];
  for (const [hash, options] of invalid) {
    const { events, status, link } = await callback(hash, options);
    assert.deepEqual(events, [['clear', pathname]]);
    assert.match(status.textContent, /Sign-in failed/);
    assert.equal(link.href, '/tools/sign-in');
    assert.equal(link.hidden, false);
  }
});

test('external callback refuses a cross-origin or unapproved continuation', async () => {
  for (const returnPath of ['//elsewhere.example', '/tools/admin/unapproved']) {
    const { events, link } = await callback(fragment, { response: { token: 'native-session', returnPath } });
    assert.deepEqual(
      events.map(([kind]) => kind),
      ['clear', 'post']
    );
    assert.equal(link.hidden, false);
  }
});
