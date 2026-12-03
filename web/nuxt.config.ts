import tailwind from '@tailwindcss/vite'

export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',

  runtimeConfig: {
    apiBase: process.env.API_BASE_URL || 'http://localhost:8080',
  },

  modules: ['@pinia/nuxt'],

  css: ['~/assets/css/main.css'],

  vite: {
    plugins: [tailwind()],
  },
})
