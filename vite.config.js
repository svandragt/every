import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";
export default defineConfig({
  plugins: [svelte()],
  build: {
    rolldownOptions: {
      output: { entryFileNames: "every.js", assetFileNames: "every.[ext]" },
    },
  },
});
