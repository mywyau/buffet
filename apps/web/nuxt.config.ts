export default defineNuxtConfig({
  compatibilityDate: "2025-07-15",
  ssr: false,
  modules: ["@nuxt/ui"],
  ui: { fonts: false },
  colorMode: { preference: "dark", classSuffix: "" },
  css: ["~/assets/main.css"],
  runtimeConfig: { apiOrigin: "http://127.0.0.1:8080" },
  devtools: { enabled: false },
  app: {
    head: {
      title: "Hypnoshroom Capital · Company Research",
      meta: [
        { name: "viewport", content: "width=device-width, initial-scale=1" },
      ],
    },
  },
});
