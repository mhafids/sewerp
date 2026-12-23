// vite.config.ts
import { defineConfig } from "file:///home/hikuga/sewerp/frontend/node_modules/vite/dist/node/index.js";
import solidPlugin from "file:///home/hikuga/sewerp/frontend/node_modules/vite-plugin-solid/dist/esm/index.mjs";
import path from "path";
var __vite_injected_original_dirname = "/home/hikuga/sewerp/frontend";
var vite_config_default = defineConfig({
  plugins: [solidPlugin()],
  resolve: {
    alias: {
      "@": path.resolve(__vite_injected_original_dirname, "./src")
    }
  },
  server: {
    port: 3e3,
    host: "0.0.0.0",
    proxy: {
      "/api/v1": {
        target: "http://127.0.0.1:8080",
        changeOrigin: true
      }
    }
  },
  // `vite preview` does not inherit server.proxy, so mirror it here to keep
  // `bun run serve` (production build) able to reach the API.
  preview: {
    port: 4173,
    host: "0.0.0.0",
    proxy: {
      "/api/v1": {
        target: "http://127.0.0.1:8080",
        changeOrigin: true
      }
    }
  },
  build: {
    target: "esnext",
    rollupOptions: {
      output: {
        // Keep stable vendor code in its own long-cacheable chunks instead of
        // letting it ride along with the app shell.
        manualChunks: {
          "vendor-solid": ["solid-js", "solid-js/web", "@solidjs/router"],
          "vendor-query": ["@tanstack/solid-query"],
          "vendor-zod": ["zod"],
          "vendor-qrcode": ["qrcode"],
          "vendor-lucide": ["lucide-solid"]
        }
      }
    }
  },
  test: {
    globals: true,
    environment: "jsdom",
    setupFiles: ["./src/test-setup.ts"],
    include: ["tests/unit/**/*.{test,spec}.{ts,tsx}"],
    deps: {
      optimizer: {
        web: {
          include: ["solid-js"]
        }
      }
    }
  }
});
export {
  vite_config_default as default
};
//# sourceMappingURL=data:application/json;base64,ewogICJ2ZXJzaW9uIjogMywKICAic291cmNlcyI6IFsidml0ZS5jb25maWcudHMiXSwKICAic291cmNlc0NvbnRlbnQiOiBbImNvbnN0IF9fdml0ZV9pbmplY3RlZF9vcmlnaW5hbF9kaXJuYW1lID0gXCIvaG9tZS9oaWt1Z2Evc2V3ZXJwL2Zyb250ZW5kXCI7Y29uc3QgX192aXRlX2luamVjdGVkX29yaWdpbmFsX2ZpbGVuYW1lID0gXCIvaG9tZS9oaWt1Z2Evc2V3ZXJwL2Zyb250ZW5kL3ZpdGUuY29uZmlnLnRzXCI7Y29uc3QgX192aXRlX2luamVjdGVkX29yaWdpbmFsX2ltcG9ydF9tZXRhX3VybCA9IFwiZmlsZTovLy9ob21lL2hpa3VnYS9zZXdlcnAvZnJvbnRlbmQvdml0ZS5jb25maWcudHNcIjtpbXBvcnQgeyBkZWZpbmVDb25maWcgfSBmcm9tICd2aXRlJztcbmltcG9ydCBzb2xpZFBsdWdpbiBmcm9tICd2aXRlLXBsdWdpbi1zb2xpZCc7XG5pbXBvcnQgcGF0aCBmcm9tICdwYXRoJztcblxuZXhwb3J0IGRlZmF1bHQgZGVmaW5lQ29uZmlnKHtcbiAgcGx1Z2luczogW3NvbGlkUGx1Z2luKCldLFxuICByZXNvbHZlOiB7XG4gICAgYWxpYXM6IHtcbiAgICAgICdAJzogcGF0aC5yZXNvbHZlKF9fZGlybmFtZSwgJy4vc3JjJyksXG4gICAgfSxcbiAgfSxcbiAgc2VydmVyOiB7XG4gICAgcG9ydDogMzAwMCxcbiAgICBob3N0OiAnMC4wLjAuMCcsXG4gICAgcHJveHk6IHtcbiAgICAgICcvYXBpL3YxJzoge1xuICAgICAgICB0YXJnZXQ6ICdodHRwOi8vMTI3LjAuMC4xOjgwODAnLFxuICAgICAgICBjaGFuZ2VPcmlnaW46IHRydWUsXG4gICAgICB9LFxuICAgIH0sXG4gIH0sXG4gIC8vIGB2aXRlIHByZXZpZXdgIGRvZXMgbm90IGluaGVyaXQgc2VydmVyLnByb3h5LCBzbyBtaXJyb3IgaXQgaGVyZSB0byBrZWVwXG4gIC8vIGBidW4gcnVuIHNlcnZlYCAocHJvZHVjdGlvbiBidWlsZCkgYWJsZSB0byByZWFjaCB0aGUgQVBJLlxuICBwcmV2aWV3OiB7XG4gICAgcG9ydDogNDE3MyxcbiAgICBob3N0OiAnMC4wLjAuMCcsXG4gICAgcHJveHk6IHtcbiAgICAgICcvYXBpL3YxJzoge1xuICAgICAgICB0YXJnZXQ6ICdodHRwOi8vMTI3LjAuMC4xOjgwODAnLFxuICAgICAgICBjaGFuZ2VPcmlnaW46IHRydWUsXG4gICAgICB9LFxuICAgIH0sXG4gIH0sXG4gIGJ1aWxkOiB7XG4gICAgdGFyZ2V0OiAnZXNuZXh0JyxcbiAgICByb2xsdXBPcHRpb25zOiB7XG4gICAgICBvdXRwdXQ6IHtcbiAgICAgICAgLy8gS2VlcCBzdGFibGUgdmVuZG9yIGNvZGUgaW4gaXRzIG93biBsb25nLWNhY2hlYWJsZSBjaHVua3MgaW5zdGVhZCBvZlxuICAgICAgICAvLyBsZXR0aW5nIGl0IHJpZGUgYWxvbmcgd2l0aCB0aGUgYXBwIHNoZWxsLlxuICAgICAgICBtYW51YWxDaHVua3M6IHtcbiAgICAgICAgICAndmVuZG9yLXNvbGlkJzogWydzb2xpZC1qcycsICdzb2xpZC1qcy93ZWInLCAnQHNvbGlkanMvcm91dGVyJ10sXG4gICAgICAgICAgJ3ZlbmRvci1xdWVyeSc6IFsnQHRhbnN0YWNrL3NvbGlkLXF1ZXJ5J10sXG4gICAgICAgICAgJ3ZlbmRvci16b2QnOiBbJ3pvZCddLFxuICAgICAgICAgICd2ZW5kb3ItcXJjb2RlJzogWydxcmNvZGUnXSxcbiAgICAgICAgICAndmVuZG9yLWx1Y2lkZSc6IFsnbHVjaWRlLXNvbGlkJ10sXG4gICAgICAgIH0sXG4gICAgICB9LFxuICAgIH0sXG4gIH0sXG4gIHRlc3Q6IHtcbiAgICBnbG9iYWxzOiB0cnVlLFxuICAgIGVudmlyb25tZW50OiAnanNkb20nLFxuICAgIHNldHVwRmlsZXM6IFsnLi9zcmMvdGVzdC1zZXR1cC50cyddLFxuICAgIGluY2x1ZGU6IFsndGVzdHMvdW5pdC8qKi8qLnt0ZXN0LHNwZWN9Lnt0cyx0c3h9J10sXG4gICAgZGVwczoge1xuICAgICAgb3B0aW1pemVyOiB7XG4gICAgICAgIHdlYjoge1xuICAgICAgICAgIGluY2x1ZGU6IFsnc29saWQtanMnXSxcbiAgICAgICAgfSxcbiAgICAgIH0sXG4gICAgfSxcbiAgfSxcbn0pO1xuIl0sCiAgIm1hcHBpbmdzIjogIjtBQUFzUSxTQUFTLG9CQUFvQjtBQUNuUyxPQUFPLGlCQUFpQjtBQUN4QixPQUFPLFVBQVU7QUFGakIsSUFBTSxtQ0FBbUM7QUFJekMsSUFBTyxzQkFBUSxhQUFhO0FBQUEsRUFDMUIsU0FBUyxDQUFDLFlBQVksQ0FBQztBQUFBLEVBQ3ZCLFNBQVM7QUFBQSxJQUNQLE9BQU87QUFBQSxNQUNMLEtBQUssS0FBSyxRQUFRLGtDQUFXLE9BQU87QUFBQSxJQUN0QztBQUFBLEVBQ0Y7QUFBQSxFQUNBLFFBQVE7QUFBQSxJQUNOLE1BQU07QUFBQSxJQUNOLE1BQU07QUFBQSxJQUNOLE9BQU87QUFBQSxNQUNMLFdBQVc7QUFBQSxRQUNULFFBQVE7QUFBQSxRQUNSLGNBQWM7QUFBQSxNQUNoQjtBQUFBLElBQ0Y7QUFBQSxFQUNGO0FBQUE7QUFBQTtBQUFBLEVBR0EsU0FBUztBQUFBLElBQ1AsTUFBTTtBQUFBLElBQ04sTUFBTTtBQUFBLElBQ04sT0FBTztBQUFBLE1BQ0wsV0FBVztBQUFBLFFBQ1QsUUFBUTtBQUFBLFFBQ1IsY0FBYztBQUFBLE1BQ2hCO0FBQUEsSUFDRjtBQUFBLEVBQ0Y7QUFBQSxFQUNBLE9BQU87QUFBQSxJQUNMLFFBQVE7QUFBQSxJQUNSLGVBQWU7QUFBQSxNQUNiLFFBQVE7QUFBQTtBQUFBO0FBQUEsUUFHTixjQUFjO0FBQUEsVUFDWixnQkFBZ0IsQ0FBQyxZQUFZLGdCQUFnQixpQkFBaUI7QUFBQSxVQUM5RCxnQkFBZ0IsQ0FBQyx1QkFBdUI7QUFBQSxVQUN4QyxjQUFjLENBQUMsS0FBSztBQUFBLFVBQ3BCLGlCQUFpQixDQUFDLFFBQVE7QUFBQSxVQUMxQixpQkFBaUIsQ0FBQyxjQUFjO0FBQUEsUUFDbEM7QUFBQSxNQUNGO0FBQUEsSUFDRjtBQUFBLEVBQ0Y7QUFBQSxFQUNBLE1BQU07QUFBQSxJQUNKLFNBQVM7QUFBQSxJQUNULGFBQWE7QUFBQSxJQUNiLFlBQVksQ0FBQyxxQkFBcUI7QUFBQSxJQUNsQyxTQUFTLENBQUMsc0NBQXNDO0FBQUEsSUFDaEQsTUFBTTtBQUFBLE1BQ0osV0FBVztBQUFBLFFBQ1QsS0FBSztBQUFBLFVBQ0gsU0FBUyxDQUFDLFVBQVU7QUFBQSxRQUN0QjtBQUFBLE1BQ0Y7QUFBQSxJQUNGO0FBQUEsRUFDRjtBQUNGLENBQUM7IiwKICAibmFtZXMiOiBbXQp9Cg==
