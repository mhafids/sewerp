import { defineConfig } from 'vite';
import solidPlugin from 'vite-plugin-solid';
import path from 'path';

export default defineConfig({
  base: '/',
  plugins: [solidPlugin()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  server: {
    port: 3000,
    host: '0.0.0.0',
    proxy: {
      '/api/v1': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
    },
  },
  // `vite preview` does not inherit server.proxy, so mirror it here to keep
  // `bun run serve` (production build) able to reach the API.
  preview: {
    port: 3000,
    host: '0.0.0.0',
    proxy: {
      '/api/v1': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
    },
  },
  build: {
    target: 'esnext',
    rollupOptions: {
      // zod v4 ships JSDoc comments carrying @__PURE__ annotations in positions
      // Rollup cannot interpret. Rollup strips those comments itself, so the
      // warning is dependency noise we cannot fix from our side.
      onwarn(warning, warn) {
        const fromZod = warning.id?.includes('/node_modules/zod/') || warning.message.includes('node_modules/zod');
        if (warning.code === 'INVALID_ANNOTATION' && fromZod) return;
        warn(warning);
      },
      output: {
        // Keep stable vendor code in its own long-cacheable chunks instead of
        // letting it ride along with the app shell.
        manualChunks: {
          'vendor-solid': ['solid-js', 'solid-js/web', '@solidjs/router'],
          'vendor-query': ['@tanstack/solid-query'],
          'vendor-zod': ['zod'],
          'vendor-qrcode': ['qrcode'],
          'vendor-lucide': ['lucide-solid'],
        },
      },
    },
  },
  test: {
    globals: true,
    environment: 'jsdom',
    testTimeout: 20000,
    hookTimeout: 20000,
    setupFiles: ['./src/test-setup.ts'],
    include: ['tests/unit/**/*.{test,spec}.{ts,tsx}'],
    exclude: ['tests/e2e/**', 'node_modules/**', 'dist/**'],
    coverage: {
      provider: 'v8',
      reporter: ['text', 'lcov'],
      include: ['src/**/*.{ts,tsx}'],
      exclude: ['src/**/*.d.ts', 'src/test-setup.ts', 'src/index.tsx', 'src/shared/components/__showcase__/**'],
      thresholds: {
        lines: 30,
        functions: 30,
        branches: 25,
        statements: 30,
      },
    },
    deps: {
      optimizer: {
        web: {
          include: ['solid-js'],
        },
      },
    },
  },
});
