<script setup>
import { onLaunch } from '@dcloudio/uni-app'
onLaunch(() => {})
</script>
<style lang="scss">
page { background-color: #ffffff; color: #333333; font-family: Arial, "PingFang SC", sans-serif; }
@media (min-width: 600px) {
  uni-page-body { max-width: 480px; min-height: 100vh; margin: 0 auto; box-shadow: 0 0 48px rgba(70, 60, 20, .08); }
  uni-tabbar .uni-tabbar { width: 480px; max-width: 480px; left: calc(50% - 240px) !important; right: auto !important; }
}
</style>
