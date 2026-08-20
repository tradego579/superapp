<template>
  <div class="login-page">
    <section class="brand-panel">
      <div class="brand-lockup">
        <img :src="brandLogo" alt="" />
        <div>
          <strong>superApp</strong>
          <span>ADMIN CENTER</span>
        </div>
      </div>

      <div class="brand-message">
        <span class="eyebrow">MULTI-APP CONSOLE</span>
        <h1>一套后台<br /><em>管好每一个 App</em></h1>
        <p>证件照、上柱香、健康记录仪、大转盘、胡言乱语、星座运势，运营数据按应用隔离，登录后即可切换。</p>
      </div>

      <div class="app-cards">
        <article class="app-card">
          <span class="app-icon photo"><icon-camera /></span>
          <div>
            <strong>最美电子证件照</strong>
            <small>规格 · 会员 · 制作任务</small>
          </div>
        </article>
        <article class="app-card">
          <span class="app-icon incense"><icon-fire /></span>
          <div>
            <strong>上柱香许愿助手</strong>
            <small>祈愿 · 香火 · 上香会话</small>
          </div>
        </article>
        <article class="app-card">
          <span class="app-icon health"><icon-heart /></span>
          <div>
            <strong>健康记录仪</strong>
            <small>心率 · 血压 · 扫脸评估</small>
          </div>
        </article>
        <article class="app-card">
          <span class="app-icon spin"><icon-gift /></span>
          <div>
            <strong>大转盘小决定</strong>
            <small>转盘 · 骰子 · 随机工具</small>
          </div>
        </article>
        <article class="app-card">
          <span class="app-icon gibberish"><icon-message /></span>
          <div>
            <strong>胡言乱语生成器</strong>
            <small>废话文学 · 绝绝子 · 表情包</small>
          </div>
        </article>
        <article class="app-card">
          <span class="app-icon zodiac"><icon-moon /></span>
          <div>
            <strong>星座运势大全</strong>
            <small>运势 · 配对 · 心理测试</small>
          </div>
        </article>
      </div>
    </section>

    <section class="login-side">
      <div class="login-box">
        <div class="mobile-brand">
          <img :src="brandLogo" alt="" />
          <span>superApp</span>
        </div>
        <div class="login-header">
          <span class="welcome">欢迎回来</span>
          <h2>登录运营中心</h2>
          <p>使用管理员账号继续访问</p>
        </div>
        <a-form ref="formRef" :model="form" :rules="rules" layout="vertical" @keyup.enter="handleLogin">
          <a-form-item field="username" label="用户名">
            <a-input v-model="form.username" size="large" placeholder="请输入用户名" allow-clear>
              <template #prefix><icon-user /></template>
            </a-input>
          </a-form-item>
          <a-form-item field="password" label="密码">
            <a-input-password v-model="form.password" size="large" placeholder="请输入密码" allow-clear>
              <template #prefix><icon-lock /></template>
            </a-input-password>
          </a-form-item>
          <div class="form-meta">
            <a-checkbox v-model="remember">记住账号</a-checkbox>
            <span v-if="isDev">本地开发环境</span>
          </div>
          <a-button type="primary" size="large" long class="login-btn" :loading="loading" @click="handleLogin">
            <span>进入管理后台</span>
            <icon-arrow-right />
          </a-button>
        </a-form>
        <div v-if="isDev" class="login-tips">
          <icon-info-circle />
          <span>演示账号 admin　密码 123456</span>
        </div>
        <div class="copyright">© 2026 superApp · 统一运营中心</div>
      </div>
    </section>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { useUserStore } from '@/store/user'
import brandLogo from '@/assets/brand-logo-transparent.svg'

const router = useRouter()
const userStore = useUserStore()
const formRef = ref()
const loading = ref(false)
const remember = ref(true)
const isDev = import.meta.env.DEV
const form = reactive({
  username: isDev ? 'admin' : '',
  password: isDev ? '123456' : '',
})
const rules = {
  username: [{ required: true, message: '请输入用户名' }],
  password: [{ required: true, message: '请输入密码' }],
}

const handleLogin = async () => {
  try {
    const errors = await formRef.value.validate()
    if (errors) return
    loading.value = true
    await userStore.login(form)
    Message.success('登录成功')
    router.push('/')
  } catch (error) {
    console.error(error)
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  min-height: 100dvh;
  display: grid;
  grid-template-columns: minmax(480px, 1.08fr) minmax(440px, 0.92fr);
  background: #f4f5fb;
  color: #151b2e;
}

.brand-panel {
  position: relative;
  display: flex;
  flex-direction: column;
  padding: 48px 56px 40px;
  color: #fff;
  overflow: hidden;
  background:
    radial-gradient(900px 520px at 12% -10%, rgba(125, 211, 252, 0.22), transparent 55%),
    radial-gradient(640px 420px at 100% 110%, rgba(244, 114, 182, 0.16), transparent 50%),
    linear-gradient(160deg, #1e1b4b 0%, #3730a3 46%, #4f46e5 100%);
}

.brand-panel::before {
  content: '';
  position: absolute;
  inset: 0;
  opacity: 0.14;
  background-image:
    linear-gradient(rgba(255, 255, 255, 0.45) 1px, transparent 1px),
    linear-gradient(90deg, rgba(255, 255, 255, 0.45) 1px, transparent 1px);
  background-size: 48px 48px;
  mask-image: linear-gradient(to bottom, transparent, #000 18%, #000 82%, transparent);
  pointer-events: none;
}

.brand-lockup,
.brand-message,
.app-cards {
  position: relative;
  z-index: 1;
}

.brand-lockup {
  display: flex;
  align-items: center;
  gap: 12px;
}

.brand-lockup img {
  width: 42px;
  height: 42px;
  padding: 7px;
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.12);
  filter: brightness(0) invert(1);
}

.brand-lockup strong {
  font-size: 18px;
  letter-spacing: 0.4px;
}

.brand-lockup span {
  display: block;
  margin-top: 2px;
  color: rgba(255, 255, 255, 0.55);
  font-size: 9px;
  letter-spacing: 2.2px;
}

.brand-message {
  max-width: 560px;
  margin: auto 0;
}

.eyebrow {
  display: inline-block;
  margin-bottom: 18px;
  padding: 7px 12px;
  border: 1px solid rgba(255, 255, 255, 0.18);
  border-radius: 999px;
  color: #ddd6fe;
  background: rgba(255, 255, 255, 0.08);
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 1.8px;
}

.brand-message h1 {
  font-size: clamp(36px, 4.2vw, 58px);
  line-height: 1.18;
  letter-spacing: -1.4px;
  font-weight: 750;
}

.brand-message h1 em {
  color: #bae6fd;
  font-style: normal;
}

.brand-message p {
  max-width: 460px;
  margin-top: 18px;
  color: rgba(255, 255, 255, 0.68);
  font-size: 15px;
  line-height: 1.75;
}

.app-cards {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.app-card {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px 16px;
  border: 1px solid rgba(255, 255, 255, 0.14);
  border-radius: 16px;
  background: rgba(255, 255, 255, 0.08);
  backdrop-filter: blur(12px);
}

.app-card strong {
  display: block;
  font-size: 13px;
}

.app-card small {
  display: block;
  margin-top: 3px;
  color: rgba(255, 255, 255, 0.58);
  font-size: 11px;
}

.app-icon {
  width: 36px;
  height: 36px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 11px;
  font-size: 18px;
  flex: none;
}

.app-icon.photo { background: rgba(59, 130, 246, 0.28); }
.app-icon.incense { background: rgba(251, 146, 60, 0.28); }
.app-icon.health { background: rgba(45, 212, 191, 0.28); }
.app-icon.spin { background: rgba(251, 191, 36, 0.28); }
.app-icon.gibberish { background: rgba(244, 114, 182, 0.28); }
.app-icon.zodiac { background: rgba(167, 139, 250, 0.32); }

.login-side {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px 32px;
}

.login-box {
  width: min(400px, 100%);
  padding: 36px 32px 28px;
  border: 1px solid #eceef5;
  border-radius: 24px;
  background: #fff;
  box-shadow: 0 24px 60px rgba(49, 46, 129, 0.08);
}

.mobile-brand { display: none; }

.login-header { margin-bottom: 28px; }

.welcome {
  display: block;
  margin-bottom: 8px;
  color: #4f46e5;
  font-size: 13px;
  font-weight: 750;
}

.login-header h2 {
  font-size: 28px;
  letter-spacing: -0.4px;
}

.login-header p {
  margin-top: 8px;
  color: #8a93a7;
  font-size: 13px;
}

:deep(.arco-form-item-label) {
  color: #414a62;
  font-weight: 650;
}

:deep(.arco-input-wrapper),
:deep(.arco-input-password) {
  height: 48px;
  padding: 0 14px;
  border-radius: 12px;
  background: #f7f8fc;
}

.form-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: -4px 0 22px;
  color: #98a1b4;
  font-size: 12px;
}

.login-btn {
  height: 50px;
  border: 0;
  border-radius: 13px;
  font-size: 15px;
  background: linear-gradient(135deg, #6366f1, #4f46e5);
  box-shadow: 0 10px 22px rgba(79, 70, 229, 0.28);
}

.login-btn span { margin-right: 8px; }

.login-tips {
  margin-top: 20px;
  padding: 11px 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  border-radius: 12px;
  color: #6b728e;
  background: #f3f2ff;
  font-size: 12px;
}

.login-tips svg { color: #4f46e5; }

.copyright {
  margin-top: 22px;
  text-align: center;
  color: #b1b7c5;
  font-size: 11px;
}

@media (max-width: 960px) {
  .login-page {
    display: block;
    background: linear-gradient(165deg, #1e1b4b 0%, #4f46e5 38%, #f4f5fb 38%);
  }
  .brand-panel { display: none; }
  .login-side {
    min-height: 100vh;
    min-height: 100dvh;
    padding: calc(28px + env(safe-area-inset-top)) 18px calc(24px + env(safe-area-inset-bottom));
  }
  .login-box {
    box-shadow: 0 26px 70px rgba(34, 28, 112, 0.24);
  }
  .mobile-brand {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 22px;
    font-weight: 750;
  }
  .mobile-brand img { width: 36px; height: 36px; }
}

@media (max-width: 380px) {
  .login-box { padding: 24px 18px; }
  .login-header h2 { font-size: 24px; }
}

@media (prefers-reduced-motion: reduce) {
  .login-box { animation: none; }
}
</style>
