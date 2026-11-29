// Owns the fragment until it has been removed from the address bar and posted once.
(async () => {
  const { hash, pathname, protocol, search } = location;
  const basePath = pathname.slice(0, -'/oauth/external/callback'.length);
  const chinese = /^zh\b/i.test(navigator.language);
  const status = document.getElementById('status');
  const signIn = document.getElementById('sign-in');
  if (chinese) {
    document.documentElement.lang = 'zh';
    status.textContent = '正在完成登录…';
    signIn.textContent = '返回登录页';
  }

  try {
    history.replaceState(null, '', pathname);
    if (document.documentElement.dataset.enabled !== 'true' || protocol !== 'https:' || search || hash.length > 512) throw new Error();

    const fragment = hash.slice(1);
    const names = ['token', 'state', 'request_id'];
    const parts = fragment.split('&');
    if (parts.length !== names.length || !parts.every((part) => names.includes(part.split('=', 1)[0]))) {
      throw new Error();
    }
    const fields = new URLSearchParams(fragment);
    const opaque = /^[A-Za-z0-9_-]{42}[AEIMQUYcgkosw048]$/;
    if (Array.from(fields.keys()).length !== names.length ||
        !names.every((key) => fields.getAll(key).length === 1 && opaque.test(fields.get(key)))) {
      throw new Error();
    }
    const response = await fetch(pathname, {
      method: 'POST',
      credentials: 'same-origin',
      redirect: 'error',
      cache: 'no-store',
      referrerPolicy: 'no-referrer',
      headers: { 'Content-Type': 'application/json', 'X-AxonHub-External-Auth': '1' },
      body: JSON.stringify(Object.fromEntries(fields)),
    });
    if (!response.ok) throw new Error();
    const { token, returnPath } = await response.json();
    if (typeof token !== 'string' || !token ||
        !['/', '/project/playground', '/project/requests'].some((path) => returnPath === basePath + path)) {
      throw new Error();
    }
    // Only the native dashboard session is persisted, as in password sign-in.
    localStorage.removeItem('axonhub_user_info');
    localStorage.setItem('axonhub_access_token', token);
    location.replace(returnPath);
  } catch {
    status.textContent = chinese ? '登录失败，请返回登录页重新开始。' : 'Sign-in failed. Return to sign-in and start again.';
    signIn.href = basePath + '/sign-in';
    signIn.hidden = false;
  }
})();
