<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">宝付配置</h2>
        <p class="admin-page-subtitle">银行卡协议支付 / 按月代扣商户参数（渠道编码 baofu）</p>
      </div>
      <el-button type="primary" :loading="submitting" @click="handleSave">保存配置</el-button>
    </div>

    <el-alert
      type="info"
      :closable="false"
      show-icon
      style="margin-bottom: 16px"
      title="商户号、终端号、网关与回调可在此维护并写入支付渠道表；商户私钥 / 宝付公钥路径请在服务器 admin-api.yaml 的 Payment.Baofu 中配置，勿把私钥写入后台。"
    />

    <el-card v-loading="loading">
      <el-form :model="form" label-width="140px" style="max-width: 720px">
        <el-form-item label="渠道状态">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" active-text="启用" inactive-text="禁用" />
        </el-form-item>
        <el-form-item label="沙箱模式">
          <el-switch v-model="form.sandbox" />
          <span class="hint">开启后走宝付测试网关逻辑（与 yaml Sandbox 一致建议）</span>
        </el-form-item>
        <el-form-item label="商户号 MemberId">
          <el-input v-model="form.memberId" placeholder="宝付分配的商户号" clearable />
        </el-form-item>
        <el-form-item label="终端号 TerminalId">
          <el-input v-model="form.terminalId" placeholder="协议支付终端号" clearable />
        </el-form-item>
        <el-form-item label="接口版本">
          <el-input v-model="form.version" placeholder="4.0.0.0" />
        </el-form-item>
        <el-form-item label="网关地址">
          <el-input v-model="form.gatewayURL" placeholder="https://vgw.baofoo.com/..." />
        </el-form-item>
        <el-form-item label="异步通知 URL">
          <el-input v-model="form.notifyURL" placeholder="https://your.domain/api/v1/pay/baofu/notify" />
        </el-form-item>
        <el-form-item label="计费方式">
          <el-select v-model="form.billing" style="width: 100%">
            <el-option label="按月代扣 monthly" value="monthly" />
            <el-option label="单次扣款 once" value="once" />
          </el-select>
        </el-form-item>
        <el-form-item label="支持银行码">
          <el-select
            v-model="form.supportedBanks"
            multiple
            filterable
            allow-create
            default-first-option
            placeholder="如 ICBC、ABC、CCB（可输入后回车）"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="费率">
          <el-input-number v-model="form.feeRate" :min="0" :max="1" :step="0.001" :precision="4" />
          <span class="hint">小数口径，0.006 = 0.6%</span>
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
        <el-form-item label="渠道 ID" v-if="channelId">
          <el-text type="info">{{ channelId }}（code=baofu）</el-text>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { channelApi } from '@/api/payment'

const loading = ref(false)
const submitting = ref(false)
const channelId = ref(null)

const form = reactive({
  status: 1,
  sandbox: true,
  memberId: '',
  terminalId: '',
  version: '4.0.0.0',
  gatewayURL: 'https://vgw.baofoo.com/cutpayment/protocol/backTransRequest',
  notifyURL: '',
  billing: 'monthly',
  supportedBanks: [],
  feeRate: 0,
  sort: 10,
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
  form.memberId = cfg.memberId || cfg.MemberId || ''
  form.terminalId = cfg.terminalId || cfg.TerminalId || ''
  form.version = cfg.version || cfg.Version || '4.0.0.0'
  form.gatewayURL = cfg.gatewayURL || cfg.GatewayURL || form.gatewayURL
  form.notifyURL = cfg.notifyURL || cfg.NotifyURL || ''
  form.billing = cfg.billing || 'monthly'
  form.supportedBanks = Array.isArray(cfg.supportedBanks) ? [...cfg.supportedBanks] : []
}

function buildConfig() {
  return JSON.stringify({
    product: 'protocol_pay',
    billing: form.billing,
    sandbox: form.sandbox,
    memberId: form.memberId,
    terminalId: form.terminalId,
    version: form.version,
    gatewayURL: form.gatewayURL,
    notifyURL: form.notifyURL,
    supportedBanks: form.supportedBanks,
  })
}

async function load() {
  loading.value = true
  try {
    const res = await channelApi.list({ page: 1, page_size: 50, keyword: 'baofu' })
    const list = res.list || []
    const ch = list.find((i) => i.code === 'baofu')
    if (ch) {
      channelId.value = ch.id
      form.status = ch.status
      form.feeRate = ch.feeRate ?? 0
      form.sort = ch.sort ?? 10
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
      name: '宝付协议支付',
      code: 'baofu',
      channelType: 'bank_protocol',
      feeRate: form.feeRate,
      sort: form.sort,
      status: form.status,
      config: buildConfig(),
    }
    if (channelId.value) {
      await channelApi.update(channelId.value, payload)
      await channelApi.updateStatus(channelId.value, form.status)
      ElMessage.success('宝付配置已更新')
    } else {
      const created = await channelApi.create(payload)
      channelId.value = created?.id
      ElMessage.success('已创建宝付渠道并保存配置')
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
