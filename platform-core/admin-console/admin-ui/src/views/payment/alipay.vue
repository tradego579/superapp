<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">支付宝配置</h2>
        <p class="admin-page-subtitle">官方手机网站支付 / H5（渠道编码 alipay，产品码 QUICK_WAP_WAY）</p>
      </div>
      <el-button type="primary" :loading="submitting" @click="handleSave">保存配置</el-button>
    </div>

    <el-alert
      type="info"
      :closable="false"
      show-icon
      style="margin-bottom: 16px"
      title="APPID、密钥与回调写入支付渠道表。应用私钥只放服务端，不要提交 Git。开放平台产品请开通「手机网站支付」。"
    />

    <el-card v-loading="loading">
      <el-form :model="form" label-width="150px" style="max-width: 780px">
        <el-form-item label="渠道状态">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" active-text="启用" inactive-text="禁用" />
        </el-form-item>
        <el-form-item label="沙箱模式">
          <el-switch v-model="form.sandbox" />
          <span class="hint">开启后走沙箱网关；密钥与生产不能混用</span>
        </el-form-item>
        <el-form-item label="APPID">
          <el-input v-model="form.appId" placeholder="开放平台应用 APPID" clearable />
        </el-form-item>
        <el-form-item label="卖家 PID">
          <el-input v-model="form.pid" placeholder="可选，商家 PID" clearable />
        </el-form-item>
        <el-form-item label="应用私钥">
          <el-input v-model="form.privateKey" type="textarea" :rows="5" placeholder="PKCS8 RSA2，可带或不带 PEM 头" />
        </el-form-item>
        <el-form-item label="支付宝公钥">
          <el-input v-model="form.alipayPublicKey" type="textarea" :rows="4" placeholder="开放平台「接口加签」生成的支付宝公钥" />
        </el-form-item>
        <el-form-item label="签名算法">
          <el-input v-model="form.signType" placeholder="RSA2" />
        </el-form-item>
        <el-form-item label="网关地址">
          <el-input v-model="form.gateway" :placeholder="form.sandbox ? sandboxGateway : prodGateway" />
        </el-form-item>
        <el-form-item label="产品码">
          <el-input v-model="form.productCode" placeholder="QUICK_WAP_WAY" />
        </el-form-item>
        <el-form-item label="异步通知 URL">
          <el-input v-model="form.notifyURL" placeholder="https://www.dogxfast.com/api/v1/pay/notify/alipay" />
        </el-form-item>
        <el-form-item label="同步跳转 URL">
          <el-input v-model="form.returnURL" placeholder="https://www.dogxfast.com/a/photo/pay/return" />
        </el-form-item>
        <el-form-item label="取消支付 URL">
          <el-input v-model="form.quitURL" placeholder="https://www.dogxfast.com/a/photo/" />
        </el-form-item>
        <el-form-item label="费率">
          <el-input-number v-model="form.feeRate" :min="0" :max="1" :step="0.001" :precision="4" />
          <span class="hint">小数口径，0.006 = 0.6%</span>
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
        <el-form-item label="渠道 ID" v-if="channelId">
          <el-text type="info">{{ channelId }}（code=alipay）</el-text>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { channelApi } from '@/api/payment'

const prodGateway = 'https://openapi.alipay.com/gateway.do'
const sandboxGateway = 'https://openapi-sandbox.dl.alipaydev.com/gateway.do'

const loading = ref(false)
const submitting = ref(false)
const channelId = ref(null)

const form = reactive({
  status: 1,
  sandbox: true,
  appId: '',
  pid: '',
  privateKey: '',
  alipayPublicKey: '',
  signType: 'RSA2',
  gateway: '',
  productCode: 'QUICK_WAP_WAY',
  notifyURL: 'https://www.dogxfast.com/api/v1/pay/notify/alipay',
  returnURL: 'https://www.dogxfast.com/a/photo/pay/return',
  quitURL: 'https://www.dogxfast.com/a/photo/',
  feeRate: 0,
  sort: 20,
})

function parseConfig(raw) {
  try {
    return typeof raw === 'string' ? JSON.parse(raw || '{}') : raw || {}
  } catch {
    return {}
  }
}

function applyConfig(cfg) {
  form.sandbox = cfg.sandbox !== false
  form.appId = cfg.appId || cfg.app_id || ''
  form.pid = cfg.pid || ''
  form.privateKey = cfg.privateKey || cfg.private_key || ''
  form.alipayPublicKey = cfg.alipayPublicKey || cfg.alipay_public_key || ''
  form.signType = cfg.signType || 'RSA2'
  form.gateway = cfg.gateway || cfg.gatewayURL || ''
  form.productCode = cfg.productCode || 'QUICK_WAP_WAY'
  form.notifyURL = cfg.notifyURL || form.notifyURL
  form.returnURL = cfg.returnURL || form.returnURL
  form.quitURL = cfg.quitURL || form.quitURL
}

function buildConfig() {
  return JSON.stringify({
    product: 'wap_pay',
    productCode: form.productCode || 'QUICK_WAP_WAY',
    signType: form.signType || 'RSA2',
    sandbox: form.sandbox,
    appId: form.appId,
    pid: form.pid,
    privateKey: form.privateKey,
    alipayPublicKey: form.alipayPublicKey,
    gateway: form.gateway || (form.sandbox ? sandboxGateway : prodGateway),
    notifyURL: form.notifyURL,
    returnURL: form.returnURL,
    quitURL: form.quitURL,
  })
}

async function load() {
  loading.value = true
  try {
    const res = await channelApi.list({ page: 1, page_size: 50, keyword: 'alipay' })
    const list = res.list || []
    const ch = list.find((i) => i.code === 'alipay')
    if (ch) {
      channelId.value = ch.id
      form.status = ch.status
      form.feeRate = ch.feeRate ?? 0
      form.sort = ch.sort ?? 20
      applyConfig(parseConfig(ch.config))
    }
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  submitting.value = true
  try {
    const payload = {
      name: '支付宝官方H5',
      code: 'alipay',
      channelType: 'alipay',
      feeRate: form.feeRate,
      sort: form.sort,
      status: form.status,
      config: buildConfig(),
    }
    if (channelId.value) {
      await channelApi.update(channelId.value, payload)
      await channelApi.updateStatus(channelId.value, form.status)
      ElMessage.success('支付宝配置已更新')
    } else {
      const created = await channelApi.create(payload)
      channelId.value = created?.id
      ElMessage.success('已创建支付宝渠道并保存配置')
    }
    await load()
  } catch (e) {
    console.error(e)
  } finally {
    submitting.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.admin-page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}
.admin-page-title {
  font-size: 24px;
  color: #1e293b;
  margin-bottom: 8px;
}
.admin-page-subtitle {
  color: #64748b;
  font-size: 14px;
}
.hint {
  margin-left: 12px;
  color: #94a3b8;
  font-size: 13px;
}
</style>
