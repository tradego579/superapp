<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">媒体统计</h2>
        <p class="admin-page-subtitle">按媒体公司生成投放链接，复制落地页带 code 参数</p>
      </div>
      <el-button type="primary" @click="openAdd()">添加链接</el-button>
    </div>
    <el-card>
      <div class="toolbar">
        <el-select v-model="filterCompanyId" clearable placeholder="全部媒体" style="width: 240px" @change="reload">
          <el-option
            v-for="c in companies"
            :key="c.id"
            :label="`${mediaLabel(c.mediaName)} · ${c.companyName}`"
            :value="c.id"
          />
        </el-select>
      </div>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column label="媒体名称" min-width="150">
          <template #default="{ row }">
            <div class="cell-strong">{{ mediaLabel(row.company?.mediaName) }}</div>
            <div class="cell-muted">{{ row.company?.companyName }}</div>
          </template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" width="110" show-overflow-tooltip>
          <template #default="{ row }">{{ row.remark || '—' }}</template>
        </el-table-column>
        <el-table-column label="媒体链接" min-width="220">
          <template #default="{ row }">
            <div class="link-row">
              <a :href="fullLink(row)" target="_blank" rel="noopener noreferrer" :title="fullLink(row)">{{ fullLink(row) }}</a>
              <el-button link type="primary" @click="copy(fullLink(row))">复制</el-button>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="模版" width="120" show-overflow-tooltip>
          <template #default="{ row }">{{ row.template?.templateName || '—' }}</template>
        </el-table-column>
        <el-table-column label="价格" width="120">
          <template #default="{ row }">
            <div>落地页: ¥{{ row.price }}</div>
            <div class="cell-muted">优惠券: ¥{{ row.couponPrice }}</div>
          </template>
        </el-table-column>
        <el-table-column label="点击" width="90">
          <template #default="{ row }">{{ row.clickCount || 0 }}</template>
        </el-table-column>
        <el-table-column label="扣量" width="100">
          <template #default="{ row }">
            <div>{{ row.deductionRatio }}%</div>
            <div class="cell-muted">实 {{ formatRatio(row.stats?.actualDeductionRatio) }}%</div>
          </template>
        </el-table-column>
        <el-table-column label="回传" width="110">
          <template #default="{ row }">
            <div>总 {{ row.stats?.totalCallbacks || 0 }}</div>
            <div class="cell-muted">扣 {{ row.stats?.deductedCount || 0 }}</div>
          </template>
        </el-table-column>
        <el-table-column label="轮次" width="100">
          <template #default="{ row }">
            <span v-if="row.stats?.currentRound">R{{ row.stats.currentRound }} · {{ row.stats.currentStep }}/20</span>
            <span v-else class="cell-muted">—</span>
          </template>
        </el-table-column>
        <el-table-column label="支付" width="90">
          <template #default="{ row }">{{ payLabel(row.paymentProvider) }}</template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-switch v-model="row.status" :active-value="1" :inactive-value="0" @change="(v) => quick(row, 'status', v)" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-popconfirm title="确定删除？" @confirm="remove(row.id)">
              <template #reference><el-button link type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
      <el-pagination
        class="pager"
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="total"
        layout="total, sizes, prev, pager, next"
        @current-change="load"
        @size-change="load"
      />
    </el-card>
    <el-dialog v-model="visible" :title="form.id ? '编辑投放链接' : '添加投放链接'" width="560px">
      <el-form :model="form" label-width="110px">
        <el-form-item label="媒体公司" required>
          <el-select v-model="form.companyId" placeholder="请选择" style="width: 100%">
            <el-option
              v-for="c in companies"
              :key="c.id"
              :label="`${mediaLabel(c.mediaName)} · ${c.companyName}`"
              :value="c.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="落地页模版" required>
          <el-select v-model="form.templateId" placeholder="请选择" style="width: 100%">
            <el-option v-for="t in templates" :key="t.id" :label="t.templateName" :value="t.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.remark" placeholder="可选" />
        </el-form-item>
        <el-form-item label="落地页价格">
          <el-input-number v-model="form.price" :min="0" :precision="2" />
        </el-form-item>
        <el-form-item label="优惠券价格">
          <el-input-number v-model="form.couponPrice" :min="0" :precision="2" />
        </el-form-item>
        <el-form-item label="扣量比例">
          <el-input-number v-model="form.deductionRatio" :min="0" :max="100" :step="5" />
        </el-form-item>
        <el-form-item label="支付渠道">
          <el-select v-model="form.paymentProvider" style="width: 100%">
            <el-option v-for="o in PAY_OPTIONS" :key="o.value" :label="o.label" :value="o.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="优惠券">
          <el-switch v-model="form.couponEnabled" />
        </el-form-item>
        <el-form-item label="跳过前十单">
          <el-switch v-model="form.skipFirstTen" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="visible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { PAY_OPTIONS, mediaLabel, mediaCompanyApi, mediaTemplateApi, mediaLinkApi } from '@/api/media'
import { onAppChange } from '@/composables/onAppChange'

const rows = ref([])
const companies = ref([])
const templates = ref([])
const loading = ref(false)
const saving = ref(false)
const visible = ref(false)
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const filterCompanyId = ref()
const form = reactive(blank())

function blank() {
  return {
    id: null,
    companyId: null,
    templateId: null,
    remark: '',
    price: 0,
    couponPrice: 0,
    deductionRatio: 0,
    couponEnabled: true,
    paymentProvider: 'alipay',
    skipFirstTen: false,
  }
}
function payLabel(v) {
  return PAY_OPTIONS.find((i) => i.value === v)?.label || v
}
function formatRatio(v) {
  const n = Number(v)
  if (!Number.isFinite(n)) return '0.00'
  return n.toFixed(2)
}
function fullLink(row) {
  const base = (row.template?.templateUrl || '').replace(/[?&]$/, '')
  if (!base) return ''
  const sep = base.includes('?') ? '&' : '?'
  return `${base}${sep}code=${row.shortLink}`
}
async function copy(text) {
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success('链接已复制')
  } catch {
    ElMessage.error('复制失败')
  }
}
async function loadOptions() {
  const [c, t] = await Promise.all([
    mediaCompanyApi.list({ status: 1, all: true }),
    mediaTemplateApi.list({ status: 1, all: true }),
  ])
  companies.value = c?.list || []
  templates.value = t?.list || []
}
async function load() {
  loading.value = true
  try {
    const data = await mediaLinkApi.list({
      page: page.value,
      pageSize: pageSize.value,
      companyId: filterCompanyId.value || undefined,
    })
    rows.value = data?.list || []
    total.value = data?.total || 0
  } finally {
    loading.value = false
  }
}
function reload() {
  page.value = 1
  load()
}
function openAdd() {
  Object.assign(form, blank())
  visible.value = true
}
function openEdit(row) {
  Object.assign(form, {
    id: row.id,
    companyId: row.companyId,
    templateId: row.templateId,
    remark: row.remark,
    price: row.price,
    couponPrice: row.couponPrice,
    deductionRatio: row.deductionRatio,
    couponEnabled: row.couponEnabled,
    paymentProvider: row.paymentProvider,
    skipFirstTen: row.skipFirstTen,
  })
  visible.value = true
}
async function save() {
  if (!form.companyId || !form.templateId) {
    ElMessage.warning('请选择媒体公司和落地页模版')
    return
  }
  saving.value = true
  try {
    if (form.id) await mediaLinkApi.update(form.id, form)
    else await mediaLinkApi.create(form)
    visible.value = false
    ElMessage.success('已保存')
    await load()
  } finally {
    saving.value = false
  }
}
async function quick(row, field, value) {
  await mediaLinkApi.quick(row.id, field, value)
  ElMessage.success('已更新')
}
async function remove(id) {
  await mediaLinkApi.remove(id)
  ElMessage.success('已删除')
  await load()
}
onMounted(async () => {
  await loadOptions()
  await load()
})
onAppChange(load)
</script>

<style scoped>
.admin-page-header { margin-bottom: 16px; display: flex; justify-content: space-between; align-items: center; }
.admin-page-title { font-size: 22px; margin: 0 0 6px; color: #1e293b; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 13px; }
.toolbar { margin-bottom: 12px; }
.pager { margin-top: 16px; justify-content: flex-end; }
.cell-strong { font-weight: 600; }
.cell-muted { color: #64748b; font-size: 12px; }
.link-row { display: flex; align-items: center; gap: 4px; min-width: 0; }
.link-row a { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: #4f46e5; }
</style>
