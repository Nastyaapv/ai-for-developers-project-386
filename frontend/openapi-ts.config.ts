import { defineConfig } from '@hey-api/openapi-ts';

export default defineConfig({
  input: '../openapi/openapi.yaml',
  output: { path: 'src/client' },
  plugins: ['@hey-api/client-fetch'],
  postProcess: ['prettier'],
});
