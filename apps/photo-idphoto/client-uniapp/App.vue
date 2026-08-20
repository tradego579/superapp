<script setup>
  import { onLaunch, onShow, onError } from '@dcloudio/uni-app';

  onLaunch(() => {
    const seen = uni.getStorageSync('zjz_splash_seen');
    if (!seen) {
      // 首次从启动页进入；pages.json 已将 splash 设为首页
    }
  });

  onError((err) => {
    console.log('AppOnError:', err);
  });

  onShow(() => {});
</script>

<style lang="scss">
  @import '@/static/zjz/fonts/remixicon.css';

  /* H5：固定视口高度，避免手机端 flex + scroll-view 塌成白屏 */
  /* #ifdef H5 */
  html,
  body,
  #app {
    width: 100%;
    height: 100%;
    margin: 0;
    padding: 0;
    background: #f7f8fc;
  }
  uni-page-body,
  uni-page-wrapper {
    display: block !important;
    min-height: 100%;
    height: 100%;
  }
  /* #endif */

  page {
    background-color: #f7f8fc;
    font-family: -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Helvetica Neue',
      'Microsoft YaHei', sans-serif;
    color: #151a2d;
    font-size: 28rpx;
    box-sizing: border-box;
    /* #ifdef H5 */
    height: 100%;
    /* #endif */
  }

  view,
  text,
  image,
  button,
  input,
  textarea {
    box-sizing: border-box;
  }

  button::after {
    border: none;
  }

  button,
  input,
  textarea {
    font: inherit;
  }

  image {
    display: block;
  }
</style>
