import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// /transaction -> System 1 (8081), /api -> System 2 (8082)
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/transaction': 'http://localhost:8081',
      '/api': 'http://localhost:8082',
    },
  },
})
