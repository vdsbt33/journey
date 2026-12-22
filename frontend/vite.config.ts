import { readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig, type Plugin } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import tailwindcss from "@tailwindcss/vite";
import wails from "@wailsio/runtime/plugins/vite";

const __dirname = path.dirname(fileURLToPath(import.meta.url));

const DICTIONARY_FILES: Record<string, string> = {
  "en.trie.gz": path.resolve(__dirname, "node_modules/@cspell/dict-en_us/en_US.trie.gz"),
  "pt-BR.trie.gz": path.resolve(__dirname, "node_modules/@cspell/dict-pt-br/pt_BR.trie.gz"),
};

function journeyDictionariesPlugin(): Plugin {
  return {
    name: "journey-dictionaries",
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        const urlPath = (req.url || "").split("?")[0];
        if (!urlPath.startsWith("/dictionaries/")) {
          next();
          return;
        }
        const name = urlPath.slice("/dictionaries/".length);
        const filePath = DICTIONARY_FILES[name];
        if (!filePath) {
          next();
          return;
        }
        res.setHeader("Content-Type", "application/gzip");
        res.end(readFileSync(filePath));
      });
    },
    generateBundle() {
      for (const [name, filePath] of Object.entries(DICTIONARY_FILES)) {
        this.emitFile({
          type: "asset",
          fileName: `dictionaries/${name}`,
          source: readFileSync(filePath),
        });
      }
    },
  };
}

export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  worker: {
    format: "es",
  },
  plugins: [tailwindcss(), svelte(), wails("./bindings"), journeyDictionariesPlugin()],
});
