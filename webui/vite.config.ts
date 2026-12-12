import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import AutoImport from "unplugin-auto-import/vite";
import Components from "unplugin-vue-components/vite";
import { ElementPlusResolver } from "unplugin-vue-components/resolvers";
import VueSetupExtend from "vite-plugin-vue-setup-extend";
import { createSvgIconsPlugin } from "vite-plugin-svg-icons";
import path from "path";
import { viteCommonjs } from "@originjs/vite-plugin-commonjs";

export default defineConfig({
  base: "/adm/",
  build: {
    minify: "terser",
    terserOptions: {
      compress: {
        drop_console: true,
        drop_debugger: true,
      },
    },
  },
  resolve: {
    dedupe: ["ringo/engine"],
    alias: {
      "~/": `${path.resolve(__dirname, "src")}/`,
      "@": path.resolve(__dirname, "src"),
    },
  },
  css: {
    preprocessorOptions: {
      scss: {
        additionalData: `@use "~/styles/element/index.scss" as *;`,
        api: "modern-compiler",
        silenceDeprecations: ["legacy-js-api"],
      },
    },
  },
  plugins: [
    vue(),
    AutoImport({
      resolvers: [ElementPlusResolver({ importStyle: "sass" })],
      imports: ["vue", "vue-router"],
      dirs: ["./src/components/f-toast/index.ts", "./src/utils/osd.ts"],
      dts: false,
    }),
    Components({
      dts: false,
      resolvers: [
        ElementPlusResolver({
          importStyle: "sass",
        }),
      ],
    }),
    VueSetupExtend(),
    createSvgIconsPlugin({
      iconDirs: [path.resolve(process.cwd(), "src/assets/svg")],
      symbolId: "icon-[dir]-[name]",
    }),
    viteCommonjs(),
  ],
  server: {
    hmr: true,
    host: "127.0.0.1",
    port: 5050,
    proxy: {
      "/api": {
        target: "http://localhost:9191",
        rewrite: (path) => path.replace(/^\/api/, ""),
        changeOrigin: true,
        ws: true,
      },
    },
  },
});
