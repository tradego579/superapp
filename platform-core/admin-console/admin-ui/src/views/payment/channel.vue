<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">渠道配置</h2>
        <p class="admin-page-subtitle">管理支付渠道与费率配置</p>
      </div>
      <el-button type="primary" :icon="Plus" @click="openDialog()">新增渠道</el-button>
    </div>

    <el-card>
      <app-search-form :model="query" @search="handleSearch" @reset="handleReset">
        <el-form-item label="关键词">
          <el-input v-model="query.keyword" placeholder="名称/编码" clearable />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="query.status" placeholder="全部" clearable>
            <el-option label="启用" :value="1" />
            <el-option label="禁用" :value="0" />
          </el-select>
        </el-form-item>
      </app-search-form>

      <el-table :data="tableData" v-loading="loading" border>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="渠道名称" />
        <el-table-column prop="code" label="渠道编码" />
        <el-table-column prop="channelType" label="类型" />
        <el-table-column prop="feeRate" label="费率">
          <template #default="{ row }">
            {{ (row.feeRate * 100).toFixed(2) }}%
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-switch
              v-model="row.status"
              :active-value="1"
              :inactive-value="0"
              @change="(val) => handleStatusChange(row, val)"
            />
          </template>
        </el-table-column>
        <el-table-column prop="sort" label="排序" width="80" />
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link :icon="Edit" @click="openDialog(row)">编辑</el-button>
            <el-popconfirm title="确认删除？" @confirm="handleDelete(row.id)">
              <template #reference>
                <el-button type="danger" link :icon="Delete">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <app-pagination
        v-model:page="query.page"
        v-model:page-size="query.pageSize"
        :total="total"
        @change="loadData"
      />
    </el-card>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑渠道' : '新增渠道'" width="560px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="110px">
        <el-form-item label="渠道名称" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="渠道编码" prop="code">
          <el-input v-model="form.code" :disabled="isEdit" placeholder="如 baofu" />
        </el-form-item>
        <el-form-item label="渠道类型">
          <el-select v-model="form.channelType" placeholder="请选择" style="width: 100%" @change="onTypeChange">
            <el-option label="微信支付" value="wechat" />
            <el-option label="支付宝官方H5" value="alipay" />
            <el-option label="银联" value="unionpay" />
            <el-option label="宝付协议支付" value="bank_protocol" />
          </el-select>
        </el-form-item>
        <template v-if="isAlipay">
          <el-form-item label="商户名称">
            <el-input v-model="alipayForm.merchantName" placeholder="如 南京朗之捷科技有限公司" />
          </el-form-item>
          <el-form-item label="APPID">
            <el-input v-model="alipayForm.appId" placeholder="开放平台 APPID" />
          </el-form-item>
          <el-form-item label="应用私钥">
            <el-input v-model="alipayForm.privateKey" type="textarea" :rows="3" placeholder="PKCS8 RSA2" />
          </el-form-item>
          <el-form-item label="应用公钥">
            <el-input v-model="alipayForm.appPublicKey" type="textarea" :rows="2" placeholder="可选，开放平台应用公钥" />
          </el-form-item>
          <el-form-item label="支付宝公钥">
            <el-input v-model="alipayForm.alipayPublicKey" type="textarea" :rows="3" />
          </el-form-item>
          <el-form-item label="异步通知">
            <el-input v-model="alipayForm.notifyURL" />
          </el-form-item>
          <el-form-item label="同步跳转">
            <el-input v-model="alipayForm.returnURL" />
          </el-form-item>
          <el-form-item label="沙箱">
            <el-switch v-model="alipayForm.sandbox" />
          </el-form-item>
          <el-form-item>
            <el-text type="info" size="small">完整表单也可在「支付管理 → 支付宝配置」维护（code=alipay）</el-text>
          </el-form-item>
        </template>
        <template v-if="form.channelType === 'bank_protocol' || form.code === 'baofu'">
          <el-form-item label="商户号">
            <el-input v-model="baofuForm.memberId" placeholder="MemberId" />
          </el-form-item>
          <el-form-item label="终端号">
            <el-input v-model="baofuForm.terminalId" placeholder="TerminalId" />
          </el-form-item>
          <el-form-item label="通知 URL">
            <el-input v-model="baofuForm.notifyURL" />
          </el-form-item>
          <el-form-item label="沙箱">
            <el-switch v-model="baofuForm.sandbox" />
          </el-form-item>
          <el-form-item>
            <el-text type="info" size="small">完整表单也可在「支付管理 → 宝付配置」维护</el-text>
          </el-form-item>
        </template>
        <el-form-item label="费率">
          <el-input-number v-model="form.feeRate" :min="0" :max="1" :step="0.001" :precision="4" style="width: 100%" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" style="width: 100%" />
        </el-form-item>
        <el-form-item label="配置 JSON" v-if="!isAlipay && form.channelType !== 'bank_protocol' && form.code !== 'baofu'">
          <el-input v-model="form.config" type="textarea" :rows="4" placeholder='{"appId":"xxx"}' />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Edit, Delete } from '@element-plus/icons-vue'
import { channelApi } from '@/api/payment'
import AppSearchForm from '@/components/AppSearchForm.vue'
import AppPagination from '@/components/AppPagination.vue'

const loading = ref(false)
const submitting = ref(false)
const tableData = ref([])
const total = ref(0)

const query = reactive({
  page: 1,
  pageSize: 10,
  keyword: '',
  status: undefined,
})

const dialogVisible = ref(false)
const isEdit = ref(false)
const formRef = ref()
const form = reactive({
  id: undefined,
  name: '',
  code: '',
  channelType: '',
  feeRate: 0,
  sort: 0,
  config: '{}',
})

const baofuForm = reactive({
  memberId: '',
  terminalId: '',
  notifyURL: '',
  sandbox: true,
  product: 'protocol_pay',
  billing: 'monthly',
})

const alipayForm = reactive({
  merchantName: '',
  appId: '',
  pid: '',
  privateKey: '',
  appPublicKey: '',
  alipayPublicKey: '',
  signType: 'RSA2',
  gateway: '',
  productCode: 'QUICK_WAP_WAY',
  notifyURL: 'https://www.dogxfast.com/api/v1/pay/notify/alipay',
  returnURL: 'https://www.dogxfast.com/a/photo/pay/return',
  quitURL: 'https://www.dogxfast.com/a/photo/',
  sandbox: true,
})

const isAlipay = computed(() => form.channelType === 'alipay' || form.code === 'alipay' || form.code === 'langzhijie')

const rules = {
  name: [{ required: true, message: '请输入渠道名称', trigger: 'blur' }],
  code: [{ required: true, message: '请输入渠道编码', trigger: 'blur' }],
}

function parseConfig(raw) {
  try {
    return typeof raw === 'string' ? JSON.parse(raw || '{}') : raw || {}
  } catch {
    return {}
  }
}

function syncBaofuToConfig() {
  if (form.channelType !== 'bank_protocol' && form.code !== 'baofu') return
  form.config = JSON.stringify({
    product: baofuForm.product || 'protocol_pay',
    billing: baofuForm.billing || 'monthly',
    memberId: baofuForm.memberId,
    terminalId: baofuForm.terminalId,
    notifyURL: baofuForm.notifyURL,
    sandbox: baofuForm.sandbox,
  })
}

function syncAlipayToConfig() {
  if (!isAlipay.value) return
  form.config = JSON.stringify({
    product: 'wap_pay',
    productCode: alipayForm.productCode || 'QUICK_WAP_WAY',
    signType: alipayForm.signType || 'RSA2',
    sandbox: alipayForm.sandbox,
    merchantName: alipayForm.merchantName,
    appId: alipayForm.appId,
    pid: alipayForm.pid,
    privateKey: alipayForm.privateKey,
    appPublicKey: alipayForm.appPublicKey,
    alipayPublicKey: alipayForm.alipayPublicKey,
    gateway: alipayForm.gateway || (alipayForm.sandbox
      ? 'https://openapi-sandbox.dl.alipaydev.com/gateway.do'
      : 'https://openapi.alipay.com/gateway.do'),
    notifyURL: alipayForm.notifyURL,
    returnURL: alipayForm.returnURL,
    quitURL: alipayForm.quitURL,
  })
}

function onTypeChange(val) {
  if (val === 'alipay') {
    if (!form.code) form.code = 'alipay'
    if (!form.name) form.name = '支付宝官方H5'
  }
  if (val === 'bank_protocol') {
    if (!form.code) form.code = 'baofu'
    if (!form.name) form.name = '宝付协议支付'
  }
}

function handleSearch() {
  query.page = 1
  loadData()
}

function handleReset() {
  query.keyword = ''
  query.status = undefined
  query.page = 1
  loadData()
}

async function loadData() {
  loading.value = true
  try {
    const params = {
      page: query.page,
      page_size: query.pageSize,
      keyword: query.keyword,
    }
    if (query.status !== undefined && query.status !== '') {
      params.status = query.status
    }
    const res = await channelApi.list(params)
    tableData.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

function openDialog(row) {
  isEdit.value = !!row
  form.id = row?.id
  form.name = row?.name || ''
  form.code = row?.code || ''
  form.channelType = row?.channelType || ''
  form.feeRate = row?.feeRate ?? 0
  form.sort = row?.sort ?? 0
  form.config = row?.config || '{}'
  const cfg = parseConfig(form.config)
  baofuForm.memberId = cfg.memberId || ''
  baofuForm.terminalId = cfg.terminalId || ''
  baofuForm.notifyURL = cfg.notifyURL || ''
  baofuForm.sandbox = cfg.sandbox !== false
  baofuForm.product = cfg.product || 'protocol_pay'
  baofuForm.billing = cfg.billing || 'monthly'
  alipayForm.merchantName = cfg.merchantName || ''
  alipayForm.appId = cfg.appId || ''
  alipayForm.pid = cfg.pid || ''
  alipayForm.privateKey = cfg.privateKey || ''
  alipayForm.appPublicKey = cfg.appPublicKey || ''
  alipayForm.alipayPublicKey = cfg.alipayPublicKey || ''
  alipayForm.signType = cfg.signType || 'RSA2'
  alipayForm.gateway = cfg.gateway || ''
  alipayForm.productCode = cfg.productCode || 'QUICK_WAP_WAY'
  alipayForm.notifyURL = cfg.notifyURL || 'https://www.dogxfast.com/api/v1/pay/notify/alipay'
  alipayForm.returnURL = cfg.returnURL || 'https://www.dogxfast.com/a/photo/pay/return'
  alipayForm.quitURL = cfg.quitURL || 'https://www.dogxfast.com/a/photo/'
  alipayForm.sandbox = cfg.sandbox !== false
  dialogVisible.value = true
}

async function handleSubmit() {
  try {
    await formRef.value.validate()
    submitting.value = true
    syncBaofuToConfig()
    syncAlipayToConfig()
    const data = {
      name: form.name,
      code: form.code,
      channelType: form.channelType,
      feeRate: form.feeRate,
      sort: form.sort,
      config: form.config,
      status: 1,
    }
    if (isEdit.value) {
      await channelApi.update(form.id, data)
      ElMessage.success('更新成功')
    } else {
      await channelApi.create(data)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    loadData()
  } catch (error) {
    console.error(error)
  } finally {
    submitting.value = false
  }
}

async function handleStatusChange(row, status) {
  try {
    await channelApi.updateStatus(row.id, status)
    ElMessage.success('状态更新成功')
  } catch {
    row.status = status === 1 ? 0 : 1
  }
}

async function handleDelete(id) {
  await channelApi.delete(id)
  ElMessage.success('删除成功')
  loadData()
}

onMounted(loadData)
</script>

<style scoped>
.admin-page {
  padding: 0;
}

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
</style>
