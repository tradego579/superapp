import uni from '@dcloudio/vite-plugin-uni'

// 最小骨架：没有像 photo-idphoto/client-uniapp 那样接 uniReadPagesV3Plugin /
// mplive 插件，需要的话照着那边的 vite.config.js 抄
export default {
  plugins: [uni()],
  server: {
    host: '127.0.0.1',
    port: 3020,
    strictPort: true,
  },
}
