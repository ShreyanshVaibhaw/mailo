import { request } from '../api.js';

const THEMES = [
  { id: 'light',           name: 'Light',           colors: ['#FFFFFF', '#F8F9FA', '#4361EE'] },
  { id: 'dark',            name: 'Dark',            colors: ['#1A1A2E', '#16213E', '#4CC9F0'] },
  { id: 'grey-cappuccino', name: 'Grey Cappuccino', colors: ['#F5F0EB', '#EDE5DB', '#A0785D'] },
  { id: 'midnight-blue',   name: 'Midnight Blue',   colors: ['#0D1B2A', '#1B2838', '#48BFE3'] },
  { id: 'forest-green',    name: 'Forest Green',    colors: ['#F4F9F4', '#E8F3E8', '#2D6A4F'] },
  { id: 'rose-gold',       name: 'Rose Gold',       colors: ['#FFF8F5', '#FCEEE8', '#C4716C'] },
];

export function getThemes() { return THEMES; }

export function loadTheme() {
  const saved = localStorage.getItem('mailo-theme') || 'light';
  applyTheme(saved);
  return saved;
}

export function applyTheme(id) {
  document.documentElement.setAttribute('data-theme', id);
  localStorage.setItem('mailo-theme', id);
}

export async function saveTheme(id) {
  applyTheme(id);
  try { await request('PUT', '/api/config/theme', { theme: id }); } catch {}
}
