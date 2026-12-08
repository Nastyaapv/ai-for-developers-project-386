import '@testing-library/jest-dom/vitest';
import { client } from '../client/client.gen';

// jsdom не умеет запросы по относительному URL, поэтому в тестах задаём абсолютный.
client.setConfig({ baseUrl: 'http://localhost:8080' });

// jsdom не реализует API браузера, на которые опирается Mantine.
Object.defineProperty(window, 'matchMedia', {
  writable: true,
  value: (query: string) => ({
    matches: false,
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  }),
});

globalThis.ResizeObserver = class {
  observe() {}
  unobserve() {}
  disconnect() {}
};
