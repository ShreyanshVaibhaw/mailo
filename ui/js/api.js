let sessionToken = '';

export function setToken(token) { sessionToken = token; }
export function getToken() { return sessionToken; }

export async function request(method, path, body = null) {
  const headers = { 'Content-Type': 'application/json' };
  if (sessionToken) headers['X-Session-Token'] = sessionToken;

  const opts = { method, headers };
  if (body) opts.body = JSON.stringify(body);

  const res = await fetch(path, opts);
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
  return data;
}

// Auth
export const checkAuthStatus = () => request('GET', '/api/auth/status');
export const setupVault = (password) => request('POST', '/api/auth/setup', { password });
export const unlockVault = (password) => request('POST', '/api/auth/unlock', { password });
export const lockVault = () => request('POST', '/api/auth/lock');

// Accounts
export const detectProvider = (email) => request('GET', `/api/accounts/detect?email=${encodeURIComponent(email)}`);
export const createAccount = (data) => request('POST', '/api/accounts', data);
export const listAccounts = () => request('GET', '/api/accounts');
export const getAccount = (id) => request('GET', `/api/accounts/${id}`);
export const updateAccount = (id, data) => request('PUT', `/api/accounts/${id}`, data);
export const deleteAccount = (id) => request('DELETE', `/api/accounts/${id}`);

// Sync
export const syncAll = () => request('POST', '/api/sync');
export const syncAccount = (id) => request('POST', `/api/sync/${id}`);

// Messages
export const listMessages = (params) => {
  const q = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== null && v !== '') q.set(k, v);
  }
  return request('GET', `/api/mail?${q}`);
};
export const getMessage = (id) => request('GET', `/api/mail/${id}`);
export const markRead = (id, read) => request('PUT', `/api/mail/${id}/read`, { read });
export const markStar = (id, starred) => request('PUT', `/api/mail/${id}/star`, { starred });
export const deleteMessage = (id) => request('DELETE', `/api/mail/${id}`);
export const bulkDelete = (ids) => request('POST', '/api/mail/bulk-delete', { ids });
export const sendMessage = (msg) => request('POST', '/api/mail/send', msg);

// Attachments
export const listAttachments = (msgId) => request('GET', `/api/mail/${msgId}/attachments`);
export const getAttachmentURL = (id) => `/api/attachments/${id}`;

// Labels
export const listLabels = () => request('GET', '/api/labels');
export const createLabel = (data) => request('POST', '/api/labels', data);
export const deleteLabel = (id) => request('DELETE', `/api/labels/${id}`);
