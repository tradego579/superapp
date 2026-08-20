import uni from '@dcloudio/vite-plugin-uni'

export default {
  plugins: [uni()],
  server: {
    host: '127.0.0.1',
    port: 3030,
    strictPort: true,
  },
}
