// Simple pub/sub state management using ES modules

const state = {
  initialized: false,
  locked: true,
  theme: 'dark',
};

const listeners = new Map();

export function getState() {
  return { ...state };
}

export function setState(updates) {
  Object.assign(state, updates);
  notify();
}

export function subscribe(key, fn) {
  if (!listeners.has(key)) {
    listeners.set(key, new Set());
  }
  listeners.get(key).add(fn);
  return () => listeners.get(key).delete(fn);
}

function notify() {
  for (const [, fns] of listeners) {
    for (const fn of fns) {
      fn(state);
    }
  }
}
