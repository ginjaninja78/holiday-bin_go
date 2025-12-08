// Simple API client for Go backend
const API_BASE = 'http://localhost:8080/api';

export const api = {
  gallery: {
    getImages: async () => {
      const res = await fetch(`${API_BASE}/gallery/images`);
      return res.json();
    },
    refresh: async () => {
      const res = await fetch(`${API_BASE}/gallery/refresh`, { method: 'POST' });
      return res.json();
    },
  },
  game: {
    start: async () => {
      const res = await fetch(`${API_BASE}/game/start`, { method: 'POST' });
      return res.json();
    },
    next: async () => {
      const res = await fetch(`${API_BASE}/game/next`, { method: 'POST' });
      return res.json();
    },
    getState: async () => {
      const res = await fetch(`${API_BASE}/game/state`);
      return res.json();
    },
    pause: async () => {
      const res = await fetch(`${API_BASE}/game/pause`, { method: 'POST' });
      return res.json();
    },
    resume: async () => {
      const res = await fetch(`${API_BASE}/game/resume`, { method: 'POST' });
      return res.json();
    },
  },
  cards: {
    generate: async (count: number) => {
      const res = await fetch(`${API_BASE}/cards/generate`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ count }),
      });
      return res.json();
    },
  },
  settings: {
    get: async () => {
      const res = await fetch(`${API_BASE}/settings/get`);
      return res.json();
    },
    update: async (settings: any) => {
      const res = await fetch(`${API_BASE}/settings/update`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(settings),
      });
      return res.json();
    },
  },
};
