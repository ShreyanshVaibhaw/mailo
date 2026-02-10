let sessionToken = '';

export function setToken(token) {
  sessionToken = token;
}

export function getToken() {
  return sessionToken;
}

// Generic fetch wrapper
async function request(method, path, body = null) {
  const headers = {
    'Content-Type': 'application/json',
  };

  if (sessionToken) {
    headers['X-Session-Token'] = sessionToken;
  }

  const opts = { method, headers };
  if (body) {
    opts.body = JSON.stringify(body);
  }

  const res = await fetch(path, opts);
  const data = await res.json();

  if (!res.ok) {
    throw new Error(data.error || `HTTP ${res.status}`);
  }

  return data;
}

// Auth API
export function checkAuthStatus() {
  return request('GET', '/api/auth/status');
}

export function setupVault(password) {
  return request('POST', '/api/auth/setup', { password });
}

export function unlockVault(password) {
  return request('POST', '/api/auth/unlock', { password });
}

export function lockVault() {
  return request('POST', '/api/auth/lock');
}
