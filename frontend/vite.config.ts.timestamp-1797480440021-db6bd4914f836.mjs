// vite.config.ts
import { defineConfig } from "file:///home/hikuga/sewerp/frontend/node_modules/vite/dist/node/index.js";
import solidPlugin from "file:///home/hikuga/sewerp/frontend/node_modules/vite-plugin-solid/dist/esm/index.mjs";
import path from "path";
var __vite_injected_original_dirname = "/home/hikuga/sewerp/frontend";
var vite_config_default = defineConfig({
  base: "/",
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
    port: 3e3,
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
      // Rollup cannot interpret. Rollup strips those comments itself, so the
      // warning is dependency noise we cannot fix from our side.
      onwarn(warning, warn) {
        const fromZod = warning.id?.includes("/node_modules/zod/") || warning.message.includes("node_modules/zod");
        if (warning.code === "INVALID_ANNOTATION" && fromZod) return;
        warn(warning);
      },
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
//# sourceMappingURL=data:application/json;base64,ewogICJ2ZXJzaW9uIjogMywKICAic291cmNlcyI6IFsidml0ZS5jb25maWcudHMiXSwKICAic291cmNlc0NvbnRlbnQiOiBbImNvbnN0IF9fdml0ZV9pbmplY3RlZF9vcmlnaW5hbF9kaXJuYW1lID0gXCIvaG9tZS9oaWt1Z2Evc2V3ZXJwL2Zyb250ZW5kXCI7Y29uc3QgX192aXRlX2luamVjdGVkX29yaWdpbmFsX2ZpbGVuYW1lID0gXCIvaG9tZS9oaWt1Z2Evc2V3ZXJwL2Zyb250ZW5kL3ZpdGUuY29uZmlnLnRzXCI7Y29uc3QgX192aXRlX2luamVjdGVkX29yaWdpbmFsX2ltcG9ydF9tZXRhX3VybCA9IFwiZmlsZTovLy9ob21lL2hpa3VnYS9zZXdlcnAvZnJvbnRlbmQvdml0ZS5jb25maWcudHNcIjtpbXBvcnQgeyBkZWZpbmVDb25maWcgfSBmcm9tIFwidml0ZVwiO1xuaW1wb3J0IHNvbGlkUGx1Z2luIGZyb20gXCJ2aXRlLXBsdWdpbi1zb2xpZFwiO1xuaW1wb3J0IHBhdGggZnJvbSBcInBhdGhcIjtcblxuZXhwb3J0IGRlZmF1bHQgZGVmaW5lQ29uZmlnKHtcbiAgYmFzZTogXCIvXCIsXG4gIHBsdWdpbnM6IFtzb2xpZFBsdWdpbigpXSxcbiAgcmVzb2x2ZToge1xuICAgIGFsaWFzOiB7XG4gICAgICBcIkBcIjogcGF0aC5yZXNvbHZlKF9fZGlybmFtZSwgXCIuL3NyY1wiKSxcbiAgICB9LFxuICB9LFxuICBzZXJ2ZXI6IHtcbiAgICBwb3J0OiAzMDAwLFxuICAgIGhvc3Q6IFwiMC4wLjAuMFwiLFxuICAgIHByb3h5OiB7XG4gICAgICBcIi9hcGkvdjFcIjoge1xuICAgICAgICB0YXJnZXQ6IFwiaHR0cDovLzEyNy4wLjAuMTo4MDgwXCIsXG4gICAgICAgIGNoYW5nZU9yaWdpbjogdHJ1ZSxcbiAgICAgIH0sXG4gICAgfSxcbiAgfSxcbiAgLy8gYHZpdGUgcHJldmlld2AgZG9lcyBub3QgaW5oZXJpdCBzZXJ2ZXIucHJveHksIHNvIG1pcnJvciBpdCBoZXJlIHRvIGtlZXBcbiAgLy8gYGJ1biBydW4gc2VydmVgIChwcm9kdWN0aW9uIGJ1aWxkKSBhYmxlIHRvIHJlYWNoIHRoZSBBUEkuXG4gIHByZXZpZXc6IHtcbiAgICBwb3J0OiAzMDAwLFxuICAgIGhvc3Q6IFwiMC4wLjAuMFwiLFxuICAgIHByb3h5OiB7XG4gICAgICBcIi9hcGkvdjFcIjoge1xuICAgICAgICB0YXJnZXQ6IFwiaHR0cDovLzEyNy4wLjAuMTo4MDgwXCIsXG4gICAgICAgIGNoYW5nZU9yaWdpbjogdHJ1ZSxcbiAgICAgIH0sXG4gICAgfSxcbiAgfSxcbiAgYnVpbGQ6IHtcbiAgICB0YXJnZXQ6IFwiZXNuZXh0XCIsXG4gICAgcm9sbHVwT3B0aW9uczoge1xuICAgICAgLy8gem9kIHY0IHNoaXBzIEpTRG9jIGNvbW1lbnRzIGNhcnJ5aW5nIEBfX1BVUkVfXyBhbm5vdGF0aW9ucyBpbiBwb3NpdGlvbnNcbiAgICAgIC8vIFJvbGx1cCBjYW5ub3QgaW50ZXJwcmV0LiBSb2xsdXAgc3RyaXBzIHRob3NlIGNvbW1lbnRzIGl0c2VsZiwgc28gdGhlXG4gICAgICAvLyB3YXJuaW5nIGlzIGRlcGVuZGVuY3kgbm9pc2Ugd2UgY2Fubm90IGZpeCBmcm9tIG91ciBzaWRlLlxuICAgICAgb253YXJuKHdhcm5pbmcsIHdhcm4pIHtcbiAgICAgICAgY29uc3QgZnJvbVpvZCA9IHdhcm5pbmcuaWQ/LmluY2x1ZGVzKFwiL25vZGVfbW9kdWxlcy96b2QvXCIpIHx8IHdhcm5pbmcubWVzc2FnZS5pbmNsdWRlcyhcIm5vZGVfbW9kdWxlcy96b2RcIik7XG4gICAgICAgIGlmICh3YXJuaW5nLmNvZGUgPT09IFwiSU5WQUxJRF9BTk5PVEFUSU9OXCIgJiYgZnJvbVpvZCkgcmV0dXJuO1xuICAgICAgICB3YXJuKHdhcm5pbmcpO1xuICAgICAgfSxcbiAgICAgIG91dHB1dDoge1xuICAgICAgICAvLyBLZWVwIHN0YWJsZSB2ZW5kb3IgY29kZSBpbiBpdHMgb3duIGxvbmctY2FjaGVhYmxlIGNodW5rcyBpbnN0ZWFkIG9mXG4gICAgICAgIC8vIGxldHRpbmcgaXQgcmlkZSBhbG9uZyB3aXRoIHRoZSBhcHAgc2hlbGwuXG4gICAgICAgIG1hbnVhbENodW5rczoge1xuICAgICAgICAgIFwidmVuZG9yLXNvbGlkXCI6IFtcInNvbGlkLWpzXCIsIFwic29saWQtanMvd2ViXCIsIFwiQHNvbGlkanMvcm91dGVyXCJdLFxuICAgICAgICAgIFwidmVuZG9yLXF1ZXJ5XCI6IFtcIkB0YW5zdGFjay9zb2xpZC1xdWVyeVwiXSxcbiAgICAgICAgICBcInZlbmRvci16b2RcIjogW1wiem9kXCJdLFxuICAgICAgICAgIFwidmVuZG9yLXFyY29kZVwiOiBbXCJxcmNvZGVcIl0sXG4gICAgICAgICAgXCJ2ZW5kb3ItbHVjaWRlXCI6IFtcImx1Y2lkZS1zb2xpZFwiXSxcbiAgICAgICAgfSxcbiAgICAgIH0sXG4gICAgfSxcbiAgfSxcbiAgdGVzdDoge1xuICAgIGdsb2JhbHM6IHRydWUsXG4gICAgZW52aXJvbm1lbnQ6IFwianNkb21cIixcbiAgICBzZXR1cEZpbGVzOiBbXCIuL3NyYy90ZXN0LXNldHVwLnRzXCJdLFxuICAgIGluY2x1ZGU6IFtcInRlc3RzL3VuaXQvKiovKi57dGVzdCxzcGVjfS57dHMsdHN4fVwiXSxcbiAgICBkZXBzOiB7XG4gICAgICBvcHRpbWl6ZXI6IHtcbiAgICAgICAgd2ViOiB7XG4gICAgICAgICAgaW5jbHVkZTogW1wic29saWQtanNcIl0sXG4gICAgICAgIH0sXG4gICAgICB9LFxuICAgIH0sXG4gIH0sXG59KTtcbiJdLAogICJtYXBwaW5ncyI6ICI7QUFBc1EsU0FBUyxvQkFBb0I7QUFDblMsT0FBTyxpQkFBaUI7QUFDeEIsT0FBTyxVQUFVO0FBRmpCLElBQU0sbUNBQW1DO0FBSXpDLElBQU8sc0JBQVEsYUFBYTtBQUFBLEVBQzFCLE1BQU07QUFBQSxFQUNOLFNBQVMsQ0FBQyxZQUFZLENBQUM7QUFBQSxFQUN2QixTQUFTO0FBQUEsSUFDUCxPQUFPO0FBQUEsTUFDTCxLQUFLLEtBQUssUUFBUSxrQ0FBVyxPQUFPO0FBQUEsSUFDdEM7QUFBQSxFQUNGO0FBQUEsRUFDQSxRQUFRO0FBQUEsSUFDTixNQUFNO0FBQUEsSUFDTixNQUFNO0FBQUEsSUFDTixPQUFPO0FBQUEsTUFDTCxXQUFXO0FBQUEsUUFDVCxRQUFRO0FBQUEsUUFDUixjQUFjO0FBQUEsTUFDaEI7QUFBQSxJQUNGO0FBQUEsRUFDRjtBQUFBO0FBQUE7QUFBQSxFQUdBLFNBQVM7QUFBQSxJQUNQLE1BQU07QUFBQSxJQUNOLE1BQU07QUFBQSxJQUNOLE9BQU87QUFBQSxNQUNMLFdBQVc7QUFBQSxRQUNULFFBQVE7QUFBQSxRQUNSLGNBQWM7QUFBQSxNQUNoQjtBQUFBLElBQ0Y7QUFBQSxFQUNGO0FBQUEsRUFDQSxPQUFPO0FBQUEsSUFDTCxRQUFRO0FBQUEsSUFDUixlQUFlO0FBQUE7QUFBQTtBQUFBLE1BSWIsT0FBTyxTQUFTLE1BQU07QUFDcEIsY0FBTSxVQUFVLFFBQVEsSUFBSSxTQUFTLG9CQUFvQixLQUFLLFFBQVEsUUFBUSxTQUFTLGtCQUFrQjtBQUN6RyxZQUFJLFFBQVEsU0FBUyx3QkFBd0IsUUFBUztBQUN0RCxhQUFLLE9BQU87QUFBQSxNQUNkO0FBQUEsTUFDQSxRQUFRO0FBQUE7QUFBQTtBQUFBLFFBR04sY0FBYztBQUFBLFVBQ1osZ0JBQWdCLENBQUMsWUFBWSxnQkFBZ0IsaUJBQWlCO0FBQUEsVUFDOUQsZ0JBQWdCLENBQUMsdUJBQXVCO0FBQUEsVUFDeEMsY0FBYyxDQUFDLEtBQUs7QUFBQSxVQUNwQixpQkFBaUIsQ0FBQyxRQUFRO0FBQUEsVUFDMUIsaUJBQWlCLENBQUMsY0FBYztBQUFBLFFBQ2xDO0FBQUEsTUFDRjtBQUFBLElBQ0Y7QUFBQSxFQUNGO0FBQUEsRUFDQSxNQUFNO0FBQUEsSUFDSixTQUFTO0FBQUEsSUFDVCxhQUFhO0FBQUEsSUFDYixZQUFZLENBQUMscUJBQXFCO0FBQUEsSUFDbEMsU0FBUyxDQUFDLHNDQUFzQztBQUFBLElBQ2hELE1BQU07QUFBQSxNQUNKLFdBQVc7QUFBQSxRQUNULEtBQUs7QUFBQSxVQUNILFNBQVMsQ0FBQyxVQUFVO0FBQUEsUUFDdEI7QUFBQSxNQUNGO0FBQUEsSUFDRjtBQUFBLEVBQ0Y7QUFDRixDQUFDOyIsCiAgIm5hbWVzIjogW10KfQo=
